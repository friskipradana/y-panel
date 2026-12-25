package terminal

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/creack/pty"
	"github.com/friskipradana/panel-desktop-ui/internal/osuser"
	"github.com/friskipradana/panel-desktop-ui/internal/performance"
)

const (
	maxBufferedOutput = 256 * 1024
	ptyReadBufferSize = 16 * 1024
	defaultCols       = 120
	defaultRows       = 32

	// A session without an attached websocket is kept alive this long so the
	// browser can re-attach after a network drop, then it is reaped.
	detachedTTL  = 30 * time.Minute
	reapInterval = time.Minute
)

type Session struct {
	id     string
	cmd    *exec.Cmd
	pty    *os.File
	closed bool
	meta   SessionMeta
	owner  int64

	mu         sync.RWMutex
	onChunk    func(string) error
	onClose    func()
	onReplaced func()
	attachGen  uint64
	detachedAt time.Time
	closeOnce  sync.Once
	callbackMu sync.RWMutex
	outputMu   sync.RWMutex
	streamMu   sync.Mutex
	outputBuf  []byte
	historyBuf []byte
}

type SessionMeta struct {
	Mode       string
	Target     string
	Cwd        string
	OSUsername string
}

type StartRequest struct {
	// OwnerID is the panel account that may use the session
	OwnerID       int64
	PanelUsername string
	DisplayName   string
	Role          string
	Target        string
	Cwd           string
	// quota of the account: 0 = unlimited (the superadmin)
	CPULimitPct   int
	MemoryLimitMB int
	// ExtraEnv carries additional KEY=VALUE pairs (e.g. matched project env vars) for local shells.
	ExtraEnv []string
}

type StartResult struct {
	SessionID  string
	Mode       string
	Target     string
	Cwd        string
	OSUsername string
}

type SessionInfo struct {
	SessionID  string `json:"sessionId"`
	Target     string `json:"target"`
	Cwd        string `json:"cwd"`
	Mode       string `json:"mode"`
	OSUsername string `json:"osUsername"`
}

type Manager struct {
	mu       sync.RWMutex
	sessions map[string]*Session
	stopOnce sync.Once
	stopCh   chan struct{}
}

func NewManager() *Manager {
	m := &Manager{
		sessions: map[string]*Session{},
		stopCh:   make(chan struct{}),
	}
	go m.reapLoop()
	return m
}

// CloseAll terminates all active terminal sessions and stops the reaper loop.
func (m *Manager) CloseAll() {
	m.stopOnce.Do(func() {
		if m.stopCh != nil {
			close(m.stopCh)
		}
	})
	m.mu.RLock()
	var list []*Session
	for _, s := range m.sessions {
		list = append(list, s)
	}
	m.mu.RUnlock()
	for _, s := range list {
		m.closeSession(s)
	}
}

// reapLoop closes sessions that stayed detached longer than detachedTTL.
func (m *Manager) reapLoop() {
	ticker := time.NewTicker(reapInterval)
	defer ticker.Stop()
	for {
		select {
		case <-m.stopCh:
			return
		case <-ticker.C:
		}
		now := time.Now()
		var stale []*Session
		m.mu.RLock()
		for _, s := range m.sessions {
			s.callbackMu.RLock()
			attached := s.onChunk != nil
			detachedAt := s.detachedAt
			s.callbackMu.RUnlock()
			if !attached && !detachedAt.IsZero() && now.Sub(detachedAt) > detachedTTL {
				stale = append(stale, s)
			}
		}
		m.mu.RUnlock()
		for _, s := range stale {
			m.closeSession(s)
		}
	}
}

func (m *Manager) Start(req StartRequest) (*StartResult, error) {
	if req.OwnerID <= 0 {
		return nil, errors.New("terminal session needs an owner")
	}
	if err := m.checkCapacity(req.OwnerID); err != nil {
		return nil, err
	}
	id, err := randomID(12)
	if err != nil {
		return nil, err
	}

	target := strings.TrimSpace(req.Target)
	cwd := strings.TrimSpace(req.Cwd)
	mode := "local-user"
	osUsername := ""

	remote := target != "" && target != "local"
	if remote && !validSSHTarget(target) {
		return nil, invalidError("invalid ssh target: use user@host")
	}
	osUsername, err = osuser.EnsureUserForRole(req.PanelUsername, req.DisplayName, req.Role)
	if err != nil {
		return nil, err
	}
	if cwd, err = resolveCwd(osuser.ResolveHomeDir(req.PanelUsername), cwd, req.Role == "superadmin"); err != nil {
		return nil, err
	}

	var cmd *exec.Cmd
	if remote {
		mode = "remote-ssh"
		// -- ends the options, so the target can never be read as one
		cmd = exec.Command("ssh", "-t", "--", target)
	} else {
		cmd = exec.Command("/bin/bash", "-i")
	}
	// nothing is inherited from the agent: its environment holds the session secret and the database DSN
	cmd.Env = osuser.BaseEnv("TERM=xterm-256color", "COLORTERM=truecolor")
	if !remote && len(req.ExtraEnv) > 0 {
		cmd.Env = append(cmd.Env, filterExtraEnv(req.ExtraEnv)...)
	}
	cmd.Dir = cwd
	// the shell lives in a systemd slice that carries the account's CPU and memory quota
	if slice := osuser.SliceFor(osUsername, osuser.Limits{CPUPercent: req.CPULimitPct, MemoryMB: req.MemoryLimitMB}); slice != "" {
		cmd = osuser.InSlice(cmd, slice)
	}

	ptyFile, err := startPTY(cmd, osUsername, defaultCols, defaultRows)
	if err != nil {
		return nil, fmt.Errorf("start pty shell: %w", err)
	}

	session := &Session{
		id:         id,
		cmd:        cmd,
		owner:      req.OwnerID,
		pty:        ptyFile,
		detachedAt: time.Now(),
		meta: SessionMeta{
			Mode:       mode,
			Target:     target,
			Cwd:        cwd,
			OSUsername: osUsername,
		},
	}

	m.mu.Lock()
	m.sessions[id] = session
	m.mu.Unlock()
	performance.DefaultRegistry.TrackTerminalSession(1)

	go m.captureOutput(session, ptyFile)
	go m.waitForExit(session)

	return &StartResult{SessionID: id, Mode: mode, Target: target, Cwd: cwd, OSUsername: osUsername}, nil
}

func (m *Manager) Write(id, input string) error {
	session, err := m.get(id)
	if err != nil {
		return err
	}

	session.mu.RLock()
	closed := session.closed
	session.mu.RUnlock()
	if closed {
		return fmt.Errorf("terminal session closed")
	}

	if _, err := io.WriteString(session.pty, input); err != nil {
		return fmt.Errorf("write terminal input: %w", err)
	}
	return nil
}

// Attach binds a websocket to the session and returns an attach generation.
// If replay is true, recent terminal history is flushed to the connection.
// Output buffered while detached is flushed first. A previous attachment is
// told to go away through its onReplaced callback.
func (m *Manager) Attach(id string, replay bool, onChunk func(string) error, onClose func(), onReplaced func()) (uint64, error) {
	session, err := m.get(id)
	if err != nil {
		return 0, err
	}

	var buffered string
	session.streamMu.Lock()
	session.outputMu.Lock()
	if replay && len(session.historyBuf) > 0 {
		buffered = boundedTailString(session.historyBuf, maxBufferedOutput)
		session.outputBuf = session.outputBuf[:0]
	} else if len(session.outputBuf) > 0 {
		buffered = boundedTailString(session.outputBuf, maxBufferedOutput)
		session.outputBuf = session.outputBuf[:0]
	}
	session.outputMu.Unlock()
	session.callbackMu.Lock()
	previous := session.onReplaced
	session.attachGen++
	gen := session.attachGen
	session.onChunk = onChunk
	session.onClose = onClose
	session.onReplaced = onReplaced
	session.detachedAt = time.Time{}
	session.callbackMu.Unlock()
	session.streamMu.Unlock()

	if previous != nil {
		previous()
	}

	session.mu.RLock()
	closed := session.closed
	session.mu.RUnlock()

	if buffered != "" && onChunk != nil {
		if err := onChunk(buffered); err != nil {
			if !replay {
				session.appendOutput([]byte(buffered))
			}
			m.detachIfCurrent(session, gen)
		}
	}
	if closed && onClose != nil {
		onClose()
	}
	return gen, nil
}

// Detach releases the attachment only when gen still owns the session, so a
// stale connection can never wipe the callbacks of its replacement.
func (m *Manager) Detach(id string, gen uint64) error {
	session, err := m.get(id)
	if err != nil {
		return err
	}
	m.detachIfCurrent(session, gen)
	return nil
}

func (m *Manager) detachIfCurrent(session *Session, gen uint64) {
	session.callbackMu.Lock()
	defer session.callbackMu.Unlock()
	if session.attachGen != gen {
		return
	}
	session.onChunk = nil
	session.onClose = nil
	session.onReplaced = nil
	session.detachedAt = time.Now()
}

func (m *Manager) Close(id string) error {
	session, err := m.get(id)
	if err != nil {
		return err
	}
	m.closeSession(session)
	return nil
}

func (m *Manager) Resize(id string, cols, rows int) error {
	session, err := m.get(id)
	if err != nil {
		return err
	}

	cols, rows = clampSize(cols, rows)

	if err := pty.Setsize(session.pty, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)}); err != nil {
		return fmt.Errorf("resize terminal: %w", err)
	}
	return nil
}

func (m *Manager) captureOutput(session *Session, reader io.Reader) {
	buffer := make([]byte, ptyReadBufferSize)
	for {
		n, err := reader.Read(buffer)
		if n > 0 {
			performance.DefaultRegistry.RecordTerminalOutput(n)
			chunk := string(buffer[:n])
			session.appendHistory(buffer[:n])
			m.deliver(session, chunk, buffer[:n])
		}
		if err != nil {
			if err != io.EOF {
				errChunk := "\r\n[terminal error] " + err.Error() + "\r\n"
				session.appendHistory([]byte(errChunk))
				m.deliver(session, errChunk, []byte(errChunk))
			}
			m.closeSession(session)
			return
		}
	}
}

// deliver sends a chunk to the attached websocket, or buffers it when no
// websocket is attached or the write failed (so nothing is lost on reconnect).
func (m *Manager) deliver(session *Session, chunk string, raw []byte) {
	session.streamMu.Lock()
	defer session.streamMu.Unlock()

	session.callbackMu.RLock()
	cb := session.onChunk
	gen := session.attachGen
	session.callbackMu.RUnlock()

	if cb != nil {
		if err := cb(chunk); err == nil {
			return
		}
		m.detachIfCurrent(session, gen)
	}
	session.appendOutput(raw)
}

func (m *Manager) waitForExit(session *Session) {
	_ = session.cmd.Wait()
	m.closeSession(session)
}

func (m *Manager) closeSession(session *Session) {
	session.closeOnce.Do(func() {
		session.mu.Lock()
		session.closed = true
		session.mu.Unlock()

		if session.pty != nil {
			_ = session.pty.Close()
		}
		killTree(session.cmd)

		session.callbackMu.RLock()
		onClose := session.onClose
		session.callbackMu.RUnlock()
		if onClose != nil {
			onClose()
		}

		if m.remove(session.id) {
			performance.DefaultRegistry.TrackTerminalSession(-1)
		}
	})
}

func (m *Manager) get(id string) (*Session, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	session, ok := m.sessions[id]
	if !ok {
		return nil, errNotFound
	}
	return session, nil
}

// Authorize says whether the account owns the session. A foreign or unknown id gets the same
// answer, so ids cannot be probed.
func (m *Manager) Authorize(id string, ownerID int64) error {
	session, err := m.get(id)
	if err != nil || ownerID <= 0 || session.owner != ownerID {
		return errNotFound
	}
	return nil
}

// CloseOwned ends every session of an account (suspended, deleted, or no longer allowed a terminal).
func (m *Manager) CloseOwned(ownerID int64) int {
	m.mu.RLock()
	var owned []*Session
	for _, s := range m.sessions {
		if s.owner == ownerID {
			owned = append(owned, s)
		}
	}
	m.mu.RUnlock()
	for _, s := range owned {
		m.closeSession(s)
	}
	return len(owned)
}

func (m *Manager) checkCapacity(ownerID int64) error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	own := 0
	for _, s := range m.sessions {
		if s.owner == ownerID {
			own++
		}
	}
	if own >= maxSessionsPerOwner || len(m.sessions) >= maxSessionsTotal {
		return ErrTooManySessions
	}
	return nil
}

func (m *Manager) remove(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, exists := m.sessions[id]
	if exists {
		delete(m.sessions, id)
	}
	return exists
}

func (s *Session) appendOutput(chunk []byte) {
	s.outputMu.Lock()
	defer s.outputMu.Unlock()
	s.outputBuf = appendBounded(s.outputBuf, chunk, maxBufferedOutput)
}

func (s *Session) appendHistory(chunk []byte) {
	s.outputMu.Lock()
	defer s.outputMu.Unlock()
	s.historyBuf = appendBounded(s.historyBuf, chunk, maxBufferedOutput)
}

func appendBounded(buf, chunk []byte, maxBytes int) []byte {
	if len(chunk) >= maxBytes {
		if cap(buf) < maxBytes {
			buf = make([]byte, maxBytes)
		} else {
			buf = buf[:maxBytes]
		}
		copy(buf, chunk[len(chunk)-maxBytes:])
		return buf
	}
	buf = append(buf, chunk...)
	if len(buf) > maxBytes*2 {
		copy(buf[:maxBytes], buf[len(buf)-maxBytes:])
		buf = buf[:maxBytes]
	}
	return buf
}

func boundedTailString(buf []byte, maxBytes int) string {
	if len(buf) > maxBytes {
		buf = buf[len(buf)-maxBytes:]
	}
	return string(buf)
}

func (m *Manager) ListOwned(ownerID int64) []SessionInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []SessionInfo
	for _, s := range m.sessions {
		s.mu.RLock()
		closed := s.closed
		s.mu.RUnlock()
		if s.owner == ownerID && !closed {
			result = append(result, SessionInfo{
				SessionID:  s.id,
				Target:     s.meta.Target,
				Cwd:        s.meta.Cwd,
				Mode:       s.meta.Mode,
				OSUsername: s.meta.OSUsername,
			})
		}
	}
	return result
}

var blockedTerminalEnvKeys = map[string]bool{
	"PATH": true, "HOME": true, "USER": true, "LOGNAME": true, "SHELL": true, "PWD": true,
	"IFS": true, "BASH_ENV": true, "ENV": true, "TMPDIR": true,
}

func filterExtraEnv(entries []string) []string {
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		key, val, ok := strings.Cut(entry, "=")
		if !ok || key == "" {
			continue
		}
		if strings.ContainsRune(key, 0) || strings.ContainsRune(val, 0) {
			continue
		}
		if blockedTerminalEnvKeys[key] || strings.HasPrefix(key, "LD_") || strings.HasPrefix(key, "DYLD_") {
			continue
		}
		out = append(out, key+"="+val)
	}
	return out
}

func randomID(size int) (string, error) {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("random id: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

func (m *Manager) SessionMeta(id string) (SessionMeta, error) {
	session, err := m.get(id)
	if err != nil {
		return SessionMeta{}, err
	}
	return session.meta, nil
}
