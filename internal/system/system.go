package system

import (
	"bufio"
	"bytes"
	"fmt"
	"github.com/friskipradana/panel-desktop-ui/internal/runtimepath"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

type UsageStat struct {
	Total uint64 `json:"total"`
	Used  uint64 `json:"used"`
}

type NetworkIO struct {
	BytesRecv uint64  `json:"bytesRecv"`
	BytesSent uint64  `json:"bytesSent"`
	RxBps     float64 `json:"rxBps,omitempty"`
	TxBps     float64 `json:"txBps,omitempty"`
}

type Summary struct {
	Hostname        string    `json:"hostname"`
	OSName          string    `json:"osName"`
	Kernel          string    `json:"kernel"`
	UptimeSeconds   float64   `json:"uptimeSeconds"`
	CPUUsagePercent float64   `json:"cpuUsagePercent"`
	CPUTemp         float64   `json:"cpuTemp"`
	Memory          UsageStat `json:"memory"`
	Storage         UsageStat `json:"storage"`
	NetworkIO       NetworkIO `json:"networkIO"`
	DockerInstalled bool      `json:"dockerInstalled"`
	DockerReachable bool      `json:"dockerReachable"`
	DockerStatus    string    `json:"dockerStatus"`
	IPAddresses     []string  `json:"ipAddresses"`
}

type LogEntry struct {
	Line string `json:"line"`
}

var (
	defaultCollectorMu sync.Mutex
	defaultCollector   *Collector
)

// DefaultCollector returns the shared background telemetry collector for non-blocking Inspect calls.
func DefaultCollector(stateDir string) *Collector {
	defaultCollectorMu.Lock()
	if defaultCollector != nil {
		c := defaultCollector
		defaultCollectorMu.Unlock()
		return c
	}
	defaultCollectorMu.Unlock()

	candidate := NewCollector(stateDir, time.Second, 15*time.Second)

	defaultCollectorMu.Lock()
	if defaultCollector == nil {
		defaultCollector = candidate
		defaultCollector.Start()
	}
	c := defaultCollector
	defaultCollectorMu.Unlock()
	return c
}

// ShutdownCollector cleanly terminates the shared background telemetry collector.
func ShutdownCollector() {
	defaultCollectorMu.Lock()
	c := defaultCollector
	defaultCollector = nil
	defaultCollectorMu.Unlock()
	if c != nil {
		c.Close()
	}
}

func Inspect(stateDir string) Summary {
	return DefaultCollector(stateDir).GetSnapshot().Summary
}

func hasCommand(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func resolveDockerStatus(installed, reachable bool) string {
	switch {
	case !installed:
		return "Docker tidak terpasang"
	case !reachable:
		return "Docker terpasang tetapi daemon tidak dapat dijangkau"
	default:
		return "Docker aktif dan merespons"
	}
}

func readOSName() string {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return runtime.GOOS
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			return strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), `"`)
		}
	}
	return runtime.GOOS
}

func readKernel() string {
	if data, err := os.ReadFile("/proc/sys/kernel/osrelease"); err == nil {
		if k := strings.TrimSpace(string(data)); k != "" {
			return k
		}
	}
	out, err := exec.Command("uname", "-r").Output()
	if err != nil {
		return runtime.GOARCH
	}
	return strings.TrimSpace(string(out))
}

func readUptimeSeconds() float64 {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	parts := strings.Fields(string(data))
	if len(parts) == 0 {
		return 0
	}
	value, _ := strconv.ParseFloat(parts[0], 64)
	return value
}

const (
	cpuTempSensorRescanInterval = 5 * time.Minute
	cpuTempReadTTL              = 3 * time.Second
	cpuTempSlowReadThreshold    = 150 * time.Millisecond
)

var cpuTempCache struct {
	mu          sync.Mutex
	hwmons      []string
	zones       []string
	scanned     time.Time
	lastVal     float64
	lastReadAt  time.Time
	backoffTill time.Time
}

func cpuTempSensorPaths(forceRescan bool) (hwmons, zones []string) {
	cpuTempCache.mu.Lock()
	defer cpuTempCache.mu.Unlock()
	if !forceRescan && !cpuTempCache.scanned.IsZero() && time.Since(cpuTempCache.scanned) < cpuTempSensorRescanInterval {
		return cpuTempCache.hwmons, cpuTempCache.zones
	}
	if h, err := filepath.Glob("/sys/class/hwmon/hwmon*/temp*_input"); err == nil {
		hwmons = h
	}
	if z, err := filepath.Glob("/sys/class/thermal/thermal_zone*/temp"); err == nil {
		zones = z
	}
	cpuTempCache.hwmons = hwmons
	cpuTempCache.zones = zones
	cpuTempCache.scanned = time.Now()
	return hwmons, zones
}

func readValidCPUTempFile(path string) (float64, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, false, err
	}
	tempStr := strings.TrimSpace(string(data))
	tempInt, parseErr := strconv.ParseFloat(tempStr, 64)
	// Validasi: Suhu komputer biasanya antara 10C sampai 110C (10000-110000)
	if parseErr == nil && tempInt > 5000 && tempInt < 150000 {
		return tempInt / 1000.0, true, nil
	}
	return 0, false, nil
}

func readCPUTemp() float64 {
	now := time.Now()
	cpuTempCache.mu.Lock()
	if !cpuTempCache.backoffTill.IsZero() && now.Before(cpuTempCache.backoffTill) {
		val := cpuTempCache.lastVal
		cpuTempCache.mu.Unlock()
		return val
	}
	if !cpuTempCache.lastReadAt.IsZero() && now.Sub(cpuTempCache.lastReadAt) < cpuTempReadTTL {
		val := cpuTempCache.lastVal
		cpuTempCache.mu.Unlock()
		return val
	}
	cpuTempCache.mu.Unlock()

	started := time.Now()
	hwmons, zones := cpuTempSensorPaths(false)
	readFrom := func(paths []string) (float64, bool, bool) {
		var missing bool
		for _, path := range paths {
			val, ok, err := readValidCPUTempFile(path)
			if ok {
				return val, true, false
			}
			if os.IsNotExist(err) {
				missing = true
			}
		}
		return 0, false, missing
	}

	var result float64
	if v, ok, missing := readFrom(hwmons); ok {
		result = v
	} else if missing {
		hwmons, zones = cpuTempSensorPaths(true)
		if v, ok, _ := readFrom(hwmons); ok {
			result = v
		}
	}
	if result == 0 {
		if v, ok, missing := readFrom(zones); ok {
			result = v
		} else if missing {
			_, zones = cpuTempSensorPaths(true)
			if v, ok, _ := readFrom(zones); ok {
				result = v
			}
		}
	}

	elapsed := time.Since(started)
	cpuTempCache.mu.Lock()
	cpuTempCache.lastVal = result
	cpuTempCache.lastReadAt = time.Now()
	if elapsed > cpuTempSlowReadThreshold {
		cpuTempCache.backoffTill = cpuTempCache.lastReadAt.Add(cpuTempSensorRescanInterval)
	}
	cpuTempCache.mu.Unlock()
	return result
}

type cpuTimes struct {
	total uint64
	idle  uint64
}

func readCPUStat() (cpuTimes, error) {
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return cpuTimes{}, err
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "cpu ") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 5 {
			break
		}
		var total uint64
		for _, field := range fields[1:] {
			value, _ := strconv.ParseUint(field, 10, 64)
			total += value
		}
		idle, _ := strconv.ParseUint(fields[4], 10, 64)
		if len(fields) > 5 {
			iowait, _ := strconv.ParseUint(fields[5], 10, 64)
			idle += iowait
		}
		return cpuTimes{total: total, idle: idle}, nil
	}
	return cpuTimes{}, fmt.Errorf("cpu stat not found")
}

func readMemoryUsage() UsageStat {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return UsageStat{}
	}

	stats := make(map[string]uint64)
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		key := strings.TrimSuffix(parts[0], ":")
		val, _ := strconv.ParseUint(parts[1], 10, 64)
		stats[key] = val * 1024 // Convert KB to Bytes
	}

	total := stats["MemTotal"]
	// MemAvailable is what the kernel itself says can be given to a program without swapping; older kernels lack it
	used := uint64(0)
	if available, ok := stats["MemAvailable"]; ok && available <= total {
		used = total - available
	} else {
		reclaimable := stats["Buffers"] + stats["Cached"] + stats["SReclaimable"]
		if stats["MemFree"]+reclaimable <= total {
			used = total - stats["MemFree"] - reclaimable
		}
	}
	return UsageStat{Total: total, Used: used}
}

func readStorageUsage(target string) UsageStat {
	return readStorageUsagePlatform(target)
}

const ipAddressesCacheTTL = 5 * time.Second

var ipAddressesCache struct {
	mu       sync.Mutex
	ips      []string
	cachedAt time.Time
}

func readIPAddresses() []string {
	now := time.Now()
	ipAddressesCache.mu.Lock()
	if !ipAddressesCache.cachedAt.IsZero() && now.Sub(ipAddressesCache.cachedAt) < ipAddressesCacheTTL {
		out := append([]string(nil), ipAddressesCache.ips...)
		ipAddressesCache.mu.Unlock()
		return out
	}
	ipAddressesCache.mu.Unlock()

	ifaces, err := net.Interfaces()
	if err != nil {
		return []string{}
	}
	result := make([]string, 0, 4)
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() {
				continue
			}
			result = append(result, fmt.Sprintf("%s (%s)", ip.String(), iface.Name))
		}
	}
	ipAddressesCache.mu.Lock()
	ipAddressesCache.ips = append([]string(nil), result...)
	ipAddressesCache.cachedAt = time.Now()
	ipAddressesCache.mu.Unlock()
	return result
}

// ReadNetworkIO returns cumulative bytes received and transmitted across physical/primary host NICs.
func ReadNetworkIO() NetworkIO {
	data, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return NetworkIO{}
	}
	return parseNetDev(data)
}

func readNetworkIO() NetworkIO {
	return ReadNetworkIO()
}

// isVirtualInterface reports interfaces whose traffic is already counted on a
// physical NIC (container bridges, veth pairs, VM taps, VPN tunnels) or never leaves the host (lo).
func isVirtualInterface(name string) bool {
	if name == "lo" {
		return true
	}
	for _, prefix := range []string{
		"docker", "veth", "br-", "virbr", "cni", "flannel", "cali",
		"cilium", "kube-", "weave", "podman", "vnet", "tun", "tap",
		"wg", "tailscale", "zt", "lxdbr", "incusbr", "dummy", "sit",
		"gre", "ip6tnl", "macvtap",
	} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// parseNetDev sums rx/tx bytes of the physical interfaces in /proc/net/dev.
func parseNetDev(data []byte) NetworkIO {
	var totalRx, totalTx uint64
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := scanner.Text()
		colon := strings.Index(line, ":")
		if colon == -1 {
			continue // header lines
		}
		if isVirtualInterface(strings.TrimSpace(line[:colon])) {
			continue
		}
		fields := strings.Fields(line[colon+1:])
		if len(fields) < 9 {
			continue
		}
		rx, errRx := strconv.ParseUint(fields[0], 10, 64)
		tx, errTx := strconv.ParseUint(fields[8], 10, 64)
		if errRx != nil || errTx != nil {
			continue
		}
		totalRx += rx
		totalTx += tx
	}
	return NetworkIO{BytesRecv: totalRx, BytesSent: totalTx}
}

var serviceNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9@._-]{0,63}$`)

func ReadServiceLogs(service string, limit int) ([]LogEntry, error) {
	service = strings.TrimSpace(service)
	if service == "" {
		service = runtimepath.Name
	}
	// only plain unit names: the value goes to journalctl -u
	if !serviceNameRe.MatchString(service) {
		return nil, fmt.Errorf("nama service tidak valid")
	}
	// "reneo" and "ypanel" both mean the panel unit, whichever name is installed
	service = runtimepath.ResolveServiceAlias(service)
	if limit <= 0 {
		limit = 120
	}
	if limit > 400 {
		limit = 400
	}
	if !hasCommand("journalctl") {
		return nil, fmt.Errorf("journalctl tidak tersedia pada host")
	}

	cmd := exec.Command("journalctl", "-u", service, "-n", strconv.Itoa(limit), "--no-pager", "-o", "short-iso")
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			stderr := strings.TrimSpace(string(exitErr.Stderr))
			if stderr != "" {
				return nil, fmt.Errorf(stderr)
			}
		}
		return nil, fmt.Errorf("gagal membaca log service %s", service)
	}

	lines := strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n")
	entries := make([]LogEntry, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		entries = append(entries, LogEntry{Line: line})
	}
	if len(entries) == 0 {
		entries = append(entries, LogEntry{Line: "Belum ada log yang tersedia untuk service ini."})
	}
	return entries, nil
}
