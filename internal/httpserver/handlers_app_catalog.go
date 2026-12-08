package httpserver

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/friskipradana/panel-desktop-ui/internal/auth"
	"github.com/friskipradana/panel-desktop-ui/internal/crypto"
	"github.com/friskipradana/panel-desktop-ui/internal/database"
	"github.com/friskipradana/panel-desktop-ui/internal/docker"
	"github.com/friskipradana/panel-desktop-ui/internal/publicproxy"
	"github.com/friskipradana/panel-desktop-ui/internal/runtimepath"
	"github.com/friskipradana/panel-desktop-ui/internal/userdb"
)

const (
	appCatalogProxyPrefix = "/api/v1/app-catalog/proxy/"
	appCatalogPortMin     = 18000
	appCatalogPortMax     = 18999
)

type catalogVolumeSpec struct {
	HostSubdir    string `json:"hostSubdir"`
	ContainerPath string `json:"containerPath"`
	Label         string `json:"label"`
}

type catalogEnvSpec struct {
	Key          string `json:"key"`
	DefaultValue string `json:"defaultValue"`
	LabelID      string `json:"labelId"`
	LabelEN      string `json:"labelEn"`
	Required     bool   `json:"required"`
	Secret       bool   `json:"secret"`
	Placeholder  string `json:"placeholder"`
	Hidden       bool   `json:"hidden,omitempty"`
}

// CatalogApp describes a curated one-click self-hosted application in Reneo's App Catalog.
type CatalogApp struct {
	ID              string              `json:"id"`
	Name            string              `json:"name"`
	TaglineID       string              `json:"taglineId"`
	TaglineEN       string              `json:"taglineEn"`
	DescriptionID   string              `json:"descriptionId"`
	DescriptionEN   string              `json:"descriptionEn"`
	Category        string              `json:"category"`
	IconKey         string              `json:"iconKey"`
	IconColor       string              `json:"iconColor"`
	Image           string              `json:"image"`
	Versions        []string            `json:"versions,omitempty"`
	ContainerPort   int                 `json:"containerPort"`
	DefaultHostPort int                 `json:"defaultHostPort"`
	OpenPath        string              `json:"openPath"`
	KeepPrefix      bool                `json:"keepPrefix"`
	SuperadminOnly  bool                `json:"superadminOnly"`
	Official        bool                `json:"official,omitempty"`
	BuiltinWindow   string              `json:"builtinWindow,omitempty"`
	NotesID         string              `json:"notesId,omitempty"`
	NotesEN         string              `json:"notesEn,omitempty"`
	Volumes         []catalogVolumeSpec `json:"volumes"`
	Env             []catalogEnvSpec    `json:"env"`
	ProxyEnv        map[string]string   `json:"-"`
}

var builtinCatalogApps = []CatalogApp{
	{
		ID:              "uptime-kuma",
		Name:            "Uptime Kuma",
		TaglineID:       "Monitor uptime HTTP, TCP, DNS, dan status layanan real-time",
		TaglineEN:       "Self-hosted uptime monitoring for HTTP, TCP, DNS, and services",
		DescriptionID:   "Pantau ketersediaan website, API, port TCP, dan sertifikat SSL dengan halaman status publik dan notifikasi.",
		DescriptionEN:   "Monitor websites, APIs, TCP ports, and SSL certificates with public status pages and alerts.",
		Category:        "monitoring",
		IconKey:         "uptime-kuma",
		IconColor:       "emerald",
		Image:           "louislam/uptime-kuma:2",
		Versions:        []string{"2", "2-slim", "1", "1-slim"},
		ContainerPort:   3001,
		DefaultHostPort: 18001,
		OpenPath:        "/",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "data", ContainerPath: "/app/data", Label: "Data & database Uptime Kuma"},
		},
		Env: []catalogEnvSpec{
			{Key: "TZ", DefaultValue: "Asia/Jakarta", LabelID: "Zona Waktu", LabelEN: "Timezone", Placeholder: "Asia/Jakarta"},
		},
	},
	{
		ID:              "filebrowser",
		Name:            "FileBrowser",
		TaglineID:       "Manajer berkas web ringan dengan preview & tautan berbagi",
		TaglineEN:       "Lightweight web file manager with media preview and share links",
		DescriptionID:   "Jelajahi, unggah, sunting, dan bagikan berkas dari browser dalam antarmuka web modern yang cepat.",
		DescriptionEN:   "Browse, upload, edit, and share files directly from a clean, fast web interface.",
		Category:        "files",
		IconKey:         "filebrowser",
		IconColor:       "amber",
		Image:           "filebrowser/filebrowser:latest",
		Versions:        []string{"latest", "s6"},
		ContainerPort:   80,
		DefaultHostPort: 18002,
		OpenPath:        "/",
		KeepPrefix:      true,
		NotesID:         "Login awal bawaan FileBrowser: user admin / password admin (segera ganti setelah masuk).",
		NotesEN:         "Default initial login is admin / admin, change the password immediately after sign-in.",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "srv", ContainerPath: "/srv", Label: "Direktori berkas"},
			{HostSubdir: "database", ContainerPath: "/database", Label: "Database konfigurasi"},
			{HostSubdir: "config", ContainerPath: "/config", Label: "Konfigurasi FileBrowser"},
		},
		Env: []catalogEnvSpec{
			{Key: "FB_DATABASE", DefaultValue: "/database/filebrowser.db", LabelID: "Lokasi Database", LabelEN: "Database Path"},
			{Key: "FB_ROOT", DefaultValue: "/srv", LabelID: "Direktori Berkas", LabelEN: "Files Root Path"},
		},
		ProxyEnv: map[string]string{
			"FB_DATABASE": "/database/filebrowser.db",
			"FB_ROOT":     "/srv",
			"FB_PORT":     "80",
			"FB_ADDRESS":  "0.0.0.0",
			"FB_BASEURL":  "{{PROXY_PREFIX}}",
		},
	},
	{
		ID:              "it-tools",
		Name:            "IT-Tools",
		TaglineID:       "Kumpulan utilitas developer offline (hash, JSON, regex, JWT, UUID)",
		TaglineEN:       "Handy developer utilities: encoders, formatters, JWT, regex, generators",
		DescriptionID:   "Puluhan alat bantu harian untuk developer dan sysadmin tanpa mengirim data ke pihak ketiga.",
		DescriptionEN:   "Dozens of offline developer and sysadmin tools running directly inside your own server.",
		Category:        "dev",
		IconKey:         "it-tools",
		IconColor:       "teal",
		Image:           "corentinth/it-tools:latest",
		Versions:        []string{"latest"},
		ContainerPort:   80,
		DefaultHostPort: 18003,
		OpenPath:        "/",
	},
	{
		ID:              "n8n",
		Name:            "n8n",
		TaglineID:       "Otomatisasi workflow visual, webhook, cron, dan integrasi AI/API",
		TaglineEN:       "Visual workflow automation with webhooks, cron schedules, and API nodes",
		DescriptionID:   "Bangun alur otomasi antar layanan, webhook, database, dan Telegram/WhatsApp secara visual.",
		DescriptionEN:   "Build visual automation workflows connecting APIs, webhooks, databases, and messaging.",
		Category:        "automation",
		IconKey:         "n8n",
		IconColor:       "orange",
		Image:           "docker.n8n.io/n8nio/n8n:latest",
		Versions:        []string{"latest", "next"},
		ContainerPort:   5678,
		DefaultHostPort: 18004,
		OpenPath:        "/",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "data", ContainerPath: "/home/node/.n8n", Label: "Workflow & kredensial n8n"},
		},
		Env: []catalogEnvSpec{
			{Key: "GENERIC_TIMEZONE", DefaultValue: "Asia/Jakarta", LabelID: "Zona Waktu", LabelEN: "Timezone", Placeholder: "Asia/Jakarta"},
			{Key: "N8N_SECURE_COOKIE", DefaultValue: "false", LabelID: "Cookie HTTPS Ketat (false untuk akses LAN/HTTP)", LabelEN: "Strict HTTPS Cookie (false for HTTP/LAN proxy)"},
		},
		ProxyEnv: map[string]string{
			"N8N_LISTEN_ADDRESS": "0.0.0.0",
		},
	},
	{
		ID:              "vaultwarden",
		Name:            "Vaultwarden",
		TaglineID:       "Manajer kata sandi self-hosted yang kompatibel dengan klien Bitwarden",
		TaglineEN:       "Self-hosted password manager compatible with official Bitwarden clients",
		DescriptionID:   "Simpan kata sandi, 2FA TOTP, dan catatan aman di server pribadi Anda sendiri.",
		DescriptionEN:   "Store passwords, 2FA codes, and secure notes privately on your own server.",
		Category:        "security",
		IconKey:         "vaultwarden",
		IconColor:       "indigo",
		Image:           "vaultwarden/server:latest",
		Versions:        []string{"latest", "alpine"},
		ContainerPort:   80,
		DefaultHostPort: 18005,
		OpenPath:        "/",
		NotesID:         "Web vault memerlukan HTTPS (atau localhost) untuk WebCrypto API pada browser.",
		NotesEN:         "Bitwarden Web Vault requires HTTPS (or localhost) in the browser for WebCrypto.",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "data", ContainerPath: "/data", Label: "Vault & SQLite data"},
		},
		Env: []catalogEnvSpec{
			{Key: "SIGNUPS_ALLOWED", DefaultValue: "true", LabelID: "Izinkan Pendaftaran Akun", LabelEN: "Allow Account Signups"},
		},
	},
	{
		ID:              "grafana",
		Name:            "Grafana",
		TaglineID:       "Dashboard observabilitas, metrik Prometheus, dan analitik log",
		TaglineEN:       "Observability dashboards, Prometheus metrics, and time-series visualization",
		DescriptionID:   "Buat grafik performa server, database, dan aplikasi dengan dukungan berbagai sumber data.",
		DescriptionEN:   "Visualize server, database, and application metrics across multiple data sources.",
		Category:        "monitoring",
		IconKey:         "grafana",
		IconColor:       "orange",
		Image:           "grafana/grafana-oss:latest",
		Versions:        []string{"latest", "main"},
		ContainerPort:   3000,
		DefaultHostPort: 18006,
		OpenPath:        "/",
		KeepPrefix:      true,
		NotesID:         "Login bawaan Grafana: admin / admin.",
		NotesEN:         "Default Grafana login: admin / admin.",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "data", ContainerPath: "/var/lib/grafana", Label: "Dashboard & plugin Grafana"},
		},
		Env: []catalogEnvSpec{
			{Key: "GF_SECURITY_ADMIN_USER", DefaultValue: "admin", LabelID: "Username Admin", LabelEN: "Admin Username"},
			{Key: "GF_SECURITY_ADMIN_PASSWORD", DefaultValue: "admin", LabelID: "Password Admin", LabelEN: "Admin Password", Secret: true},
		},
		ProxyEnv: map[string]string{
			"GF_SERVER_SERVE_FROM_SUB_PATH": "true",
			"GF_SECURITY_ALLOW_EMBEDDING":   "true",
			"GF_SERVER_ROOT_URL":            "%(protocol)s://%(domain)s{{PROXY_PREFIX}}/",
		},
	},
	{
		ID:              "stirling-pdf",
		Name:            "Stirling-PDF",
		TaglineID:       "Editor & utilitas PDF lengkap (gabung, pisah, kompres, konversi)",
		TaglineEN:       "Full local PDF toolkit: merge, split, compress, sign, and convert",
		DescriptionID:   "Olah dokumen PDF langsung di server pribadi Anda tanpa mengunggah dokumen sensitif ke layanan luar.",
		DescriptionEN:   "Process PDF files privately on your own server without uploading documents externally.",
		Category:        "files",
		IconKey:         "stirling-pdf",
		IconColor:       "rose",
		Image:           "stirlingtools/stirling-pdf:latest",
		Versions:        []string{"latest", "latest-fat", "latest-ultra-lite"},
		ContainerPort:   8080,
		DefaultHostPort: 18007,
		OpenPath:        "/",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "configs", ContainerPath: "/configs", Label: "Konfigurasi Stirling-PDF"},
		},
		Env: []catalogEnvSpec{
			{Key: "DOCKER_ENABLE_SECURITY", DefaultValue: "false", LabelID: "Aktifkan Login Tambahan", LabelEN: "Enable Built-in Login"},
		},
	},
	{
		ID:              "excalidraw",
		Name:            "Excalidraw",
		TaglineID:       "Papan tulis diagram arsitektur dan sketsa cepat bergaya vektor",
		TaglineEN:       "Virtual whiteboard for architecture diagrams and technical sketches",
		DescriptionID:   "Gambar diagram sistem, alur kerja, dan wireframe langsung di desktop panel Anda.",
		DescriptionEN:   "Draw system diagrams, architecture flows, and wireframes directly in a desktop window.",
		Category:        "dev",
		IconKey:         "excalidraw",
		IconColor:       "violet",
		Image:           "excalidraw/excalidraw:latest",
		Versions:        []string{"latest"},
		ContainerPort:   80,
		DefaultHostPort: 18008,
		OpenPath:        "/",
	},
	{
		ID:              "gitea",
		Name:            "Gitea",
		TaglineID:       "Server Git ringan dengan pull request, issue tracker, dan package registry",
		TaglineEN:       "Lightweight self-hosted Git service with issues, PRs, and registries",
		DescriptionID:   "Hosting repositori kode sumber privat di server Anda dengan konsumsi RAM yang sangat ringan.",
		DescriptionEN:   "Host private Git repositories on your own server with low memory footprint.",
		Category:        "dev",
		IconKey:         "gitea",
		IconColor:       "emerald",
		Image:           "gitea/gitea:latest",
		Versions:        []string{"latest", "1.23", "1.22", "rootless"},
		ContainerPort:   3000,
		DefaultHostPort: 18009,
		OpenPath:        "/",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "data", ContainerPath: "/data", Label: "Repositori & konfigurasi Gitea"},
		},
		Env: []catalogEnvSpec{
			{Key: "USER_UID", DefaultValue: "1000", LabelID: "UID Proses", LabelEN: "Process UID"},
			{Key: "USER_GID", DefaultValue: "1000", LabelID: "GID Proses", LabelEN: "Process GID"},
		},
	},
	{
		ID:              "memos",
		Name:            "Memos",
		TaglineID:       "Catatan cepat berbasis Markdown & knowledge base pribadi",
		TaglineEN:       "Privacy-first lightweight Markdown note-taking & knowledge hub",
		DescriptionID:   "Simpan catatan teknis, snippet perintah, dan dokumentasi tim harian di server Anda.",
		DescriptionEN:   "Capture technical notes, snippets, and daily knowledge cleanly on your own server.",
		Category:        "files",
		IconKey:         "memos",
		IconColor:       "sky",
		Image:           "neosmemo/memos:stable",
		Versions:        []string{"stable", "latest"},
		ContainerPort:   5230,
		DefaultHostPort: 18010,
		OpenPath:        "/",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "data", ContainerPath: "/var/opt/memos", Label: "Database catatan Memos"},
		},
	},
	{
		ID:              "reneo-crm",
		Name:            "Reneo CRM Omnichannel",
		TaglineID:       "CRM Omnichannel: WhatsApp, Cloud API, IG, FB, Threads, Telegram & AI",
		TaglineEN:       "Omnichannel CRM: WhatsApp, Cloud API, IG, FB, Threads, Telegram & AI",
		DescriptionID:   "Kelola percakapan WhatsApp (WAHA & Business Cloud API), Instagram DM/Komentar, Facebook Messenger, Threads, dan Telegram dalam satu inbox. Dilengkapi Agent AI, siaran terjadwal anti-ban, bot ulang tahun, serta survei CSAT & SLA.",
		DescriptionEN:   "Manage WhatsApp (WAHA & Business Cloud API), Instagram DM/Comments, Facebook Messenger, Threads, and Telegram in one unified inbox with AI Agent, scheduled broadcasts, birthday bot, and CSAT/SLA tracking.",
		Category:        "automation",
		IconKey:         "reneo-crm",
		IconColor:       "emerald",
		SuperadminOnly:  true,
		Official:        true,
		Image:           "ghcr.io/aknalre/crm-services:latest",
		Versions:        []string{"1.6.39", "1.6.38", "1.6.37", "1.6.36", "1.6.35", "1.6.34", "1.6.33", "1.6.32", "1.6.31", "1.6.30", "1.6.29", "1.6.28", "1.6.27", "1.6.26", "1.6.25", "1.6.24", "1.6.23", "1.6.22", "1.6.21", "1.6.20", "1.6.19", "1.6.18", "1.6.17", "1.6.16", "1.6.15", "1.6.14", "1.6.13", "1.6.12", "1.6.11", "1.6.10", "1.6.9", "1.6.8", "1.6.7", "1.6.6", "1.6.5", "1.6.4", "1.6.3", "1.6.2", "1.6.1", "1.6.0", "1.5.6", "1.3.3", "1.3.2", "1.3.1", "1.3.0", "1.0.7", "1.0.6", "1.0.5", "latest"},
		ContainerPort:   80,
		DefaultHostPort: 18011,
		OpenPath:        "/",
		NotesID:         "Aplikasi berlisensi berlangganan bulanan. Dikelola dan dibayar langsung melalui panel Hosting Reneo.",
		NotesEN:         "Subscription-based licensed application. Managed and billed directly through the Reneo Hosting panel.",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "data", ContainerPath: "/app/data", Label: "Data CRM & Berkas"},
		},
		Env: []catalogEnvSpec{
			{Key: "DATABASE_URL", DefaultValue: "", LabelID: "Koneksi PostgreSQL", LabelEN: "PostgreSQL Database URL", Hidden: true},
			{Key: "REDIS_URL", DefaultValue: "", LabelID: "Koneksi Redis Queue", LabelEN: "Redis Queue URL", Hidden: true},
			{Key: "WAHA_BASE_URL", DefaultValue: "http://reneo-waha:3000", LabelID: "Base URL WAHA Reneo", LabelEN: "Reneo WAHA Base URL", Hidden: true},
			{Key: "WAHA_SESSION", DefaultValue: "", LabelID: "Nama Sesi WhatsApp", LabelEN: "WhatsApp Session Name", Hidden: true},
			{Key: "WAHA_API_KEY", DefaultValue: "", LabelID: "API Key WAHA (opsional)", LabelEN: "WAHA API Key", Secret: true, Hidden: true},
			{Key: "RENEO_PANEL_URL", DefaultValue: "", LabelID: "URL Panel Reneo", LabelEN: "Reneo Panel URL", Hidden: true},
		},
	},
	{
		ID:              "reneo-sidesa",
		Name:            "Reneo SIDesa",
		TaglineID:       "Sistem Informasi & Website Resmi Desa: Persuratan, Kependudukan, APBDes, Bansos & PPID",
		TaglineEN:       "Village Information System & Official Portal: Letters, Demographics, APBDes, Social Aid & PPID",
		DescriptionID:   "Portal resmi desa dan back-office pemerintahan desa terpadu: administrasi kependudukan (Permendagri 47/2016), layanan & cetak surat mandiri (Permendagri 109/2019), transparansi APBDes, cek penerima Bansos, PBB-P2, PPID (UU KIP), pengaduan warga, berita desa, lapak UMKM, serta notifikasi WhatsApp opsional lewat WAHA Reneo.",
		DescriptionEN:   "Integrated village public portal and back-office: population administration, self-service citizen letters, APBDes transparency, social aid lookup, PBB-P2 tax tracking, PPID, citizen complaints, village news, UMKM marketplace, and optional WhatsApp notifications via Reneo WAHA.",
		Category:        "automation",
		IconKey:         "reneo-sidesa",
		IconColor:       "emerald",
		SuperadminOnly:  true,
		Official:        true,
		Image:           "ghcr.io/aknalre/reneo-sidesa:latest",
		Versions:        []string{"1.0.6", "1.0.5", "1.0.4", "1.0.3", "1.0.2", "1.0.1", "latest"},
		ContainerPort:   80,
		DefaultHostPort: 18022,
		OpenPath:        "/",
		NotesID:         "Beranda platform SaaS SIDesa tampil di halaman utama (/); Website Resmi Desa diakses melalui path /desa/sugihwaras dan Back-Office di /admin.",
		NotesEN:         "The SIDesa SaaS platform landing page loads at root (/); open the Village Official Website at /desa/sugihwaras or Village Back-Office at /admin.",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "data", ContainerPath: "/app/data", Label: "Data & Berkas SIDesa"},
		},
		Env: []catalogEnvSpec{
			{Key: "DATABASE_URL", DefaultValue: "", LabelID: "Koneksi PostgreSQL", LabelEN: "PostgreSQL Database URL", Hidden: true},
			{Key: "WAHA_BASE_URL", DefaultValue: "http://reneo-waha:3000", LabelID: "Base URL WAHA Reneo", LabelEN: "Reneo WAHA Base URL", Hidden: true},
			{Key: "WAHA_SESSION", DefaultValue: "", LabelID: "Nama Sesi WhatsApp", LabelEN: "WhatsApp Session Name", Hidden: true},
			{Key: "WAHA_API_KEY", DefaultValue: "", LabelID: "API Key WAHA (opsional)", LabelEN: "WAHA API Key", Secret: true, Hidden: true},
			{Key: "RENEO_PANEL_URL", DefaultValue: "", LabelID: "URL Panel Reneo", LabelEN: "Reneo Panel URL", Hidden: true},
		},
	},
	{
		ID:              "reneo-skills",
		Name:            "Reneo Skills",
		TaglineID:       "Galeri & Registry Skill Agent: Katalog SKILL.md, Unduh ZIP & Panel Admin",
		TaglineEN:       "Agent Skills Gallery & Registry: SKILL.md Catalog, ZIP Packages & Admin Console",
		DescriptionID:   "Pusat galeri dan manajemen skill untuk agent coding (Antigravity, Claude Code, Codex, Cursor, Cline). Dilengkapi pencarian, pratinjau SKILL.md, manajemen file pendukung, perintah pasang cepat, unduh paket ZIP, serta panel admin terpisah dengan SQLite bawaan.",
		DescriptionEN:   "Centralized skill gallery and management console for coding agents (Antigravity, Claude Code, Codex, Cursor, Cline) with search, SKILL.md preview, supporting files manager, install snippets, ZIP downloads, and built-in SQLite.",
		Category:        "dev",
		IconKey:         "reneo-skills",
		IconColor:       "emerald",
		SuperadminOnly:  true,
		Official:        true,
		Image:           "ghcr.io/aknalre/skills-services:latest",
		Versions:        []string{"1.0.4", "1.0.3", "latest"},
		ContainerPort:   5055,
		DefaultHostPort: 18023,
		OpenPath:        "/",
		NotesID:         "Galeri publik tampil di halaman utama (/) dan Panel Admin manajemen skill diakses melalui /admin.",
		NotesEN:         "The public skill gallery loads at root (/) and the Admin management console is available at /admin.",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "data", ContainerPath: "/app/data", Label: "Database SQLite & Paket Skill"},
		},
		Env: []catalogEnvSpec{
			{Key: "ADMIN_EMAIL", DefaultValue: "admin@reneo.my.id", LabelID: "Email Admin Panel", LabelEN: "Admin Panel Email"},
			{Key: "ADMIN_PASSWORD", DefaultValue: "", LabelID: "Kata Sandi Admin", LabelEN: "Admin Password", Secret: true},
			{Key: "SESSION_SECRET", DefaultValue: "", LabelID: "Kunci Rahasia Sesi (acak)", LabelEN: "Session Secret Key", Secret: true},
			{Key: "CORS_ORIGIN", DefaultValue: "*", LabelID: "Allowed Origin (CORS)", LabelEN: "Allowed Origin (CORS)"},
		},
	},
	{
		ID:              "reneo-icons",
		Name:            "Reneo Icons",
		TaglineID:       "Galeri & Layanan CDN Ikon SVG: Salin SVG/JSX, Ekspor PNG, ZIP & Panel Admin",
		TaglineEN:       "SVG Icon Gallery & Direct CDN Service: Copy SVG/JSX, PNG Export, ZIP & Admin Console",
		DescriptionID:   "Layanan terpusat untuk menyimpan dan membagikan kumpulan ikon SVG brand maupun antarmuka. Dilengkapi pratinjau warna dan ukuran langsung, salin SVG/React JSX, endpoint CDN langsung (/api/icons/:slug.svg), ekspor PNG/ZIP, serta panel admin.",
		DescriptionEN:   "Centralized SVG icon gallery and direct CDN service with live size/color preview, SVG/React JSX copy, direct CDN URLs (/api/icons/:slug.svg), PNG/ZIP export, and admin CRUD console.",
		Category:        "dev",
		IconKey:         "reneo-icons",
		IconColor:       "blue",
		SuperadminOnly:  true,
		Official:        true,
		Image:           "ghcr.io/aknalre/icons-services:latest",
		Versions:        []string{"1.0.2", "1.0.1", "latest"},
		ContainerPort:   5056,
		DefaultHostPort: 18024,
		OpenPath:        "/",
		NotesID:         "Galeri ikon tampil di halaman utama (/), URL CDN SVG langsung di /api/icons/:slug.svg, dan Panel Admin di /admin.",
		NotesEN:         "The icon gallery loads at root (/), direct SVG CDN URLs at /api/icons/:slug.svg, and Admin console at /admin.",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "data", ContainerPath: "/app/data", Label: "Database SQLite & Koleksi Ikon"},
		},
		Env: []catalogEnvSpec{
			{Key: "ADMIN_EMAIL", DefaultValue: "admin@reneo.my.id", LabelID: "Email Admin Panel", LabelEN: "Admin Panel Email"},
			{Key: "ADMIN_PASSWORD", DefaultValue: "", LabelID: "Kata Sandi Admin", LabelEN: "Admin Password", Secret: true},
			{Key: "SESSION_SECRET", DefaultValue: "", LabelID: "Kunci Rahasia Sesi (acak)", LabelEN: "Session Secret Key", Secret: true},
			{Key: "CORS_ORIGIN", DefaultValue: "*", LabelID: "Allowed Origin (CORS)", LabelEN: "Allowed Origin (CORS)"},
		},
	},
	{
		ID:            "reneo-devdesk",
		Name:          "Reneo Dev Desk",
		TaglineID:     "Penawaran, Invoice, URL Publik Bertoken, Checklist Developer & AI Generator",
		TaglineEN:     "Quotations, Invoices, Tokenized Public Links, Developer Checklists & AI Generator",
		DescriptionID: "Alat pencatatan developer bawaan Reneo: buat dan simpan riwayat penawaran serta invoice, generate otomatis dari catatan klien lewat integrasi AI di Pengaturan, bagikan tautan publik bertoken (/doc/<token>) siap cetak PDF, dan kelola checklist pengerjaan per proyek.",
		DescriptionEN: "Built-in developer desk for Reneo: create and store quotation and invoice history, auto-generate from client briefs via Settings AI integration, share tokenized public print-ready URLs (/doc/<token>), and track per-project checklists.",
		Category:      "dev",
		IconKey:       "reneo-devdesk",
		IconColor:     "blue",
		Official:      true,
		BuiltinWindow: "dev-desk",
		Image:         "reneo-builtin/dev-desk",
	},
	{
		ID:              "reneo-resto",
		Name:            "Reneo Resto",
		TaglineID:       "Platform Website Restoran Multi-Tenant: Buku Menu Online, Promo, Acara & Reservasi WhatsApp",
		TaglineEN:       "Multi-Tenant Restaurant Website Platform: Online Menu Book, Promos, Events & WhatsApp Booking",
		DescriptionID:   "Layanan website restoran multi-tenant dengan dukungan custom domain per klien, tema Heritage/Bistro/Cafe, buku menu online, promo terjadwal, paket ruang acara, panel admin pemilik restoran, dan portal superadmin berbasis PostgreSQL.",
		DescriptionEN:   "Multi-tenant restaurant website SaaS with per-client custom domain routing, Heritage/Bistro/Cafe presets, online menu book, promos, event packages, tenant admin dashboard, and superadmin portal backed by PostgreSQL.",
		Category:        "automation",
		IconKey:         "reneo-resto",
		IconColor:       "amber",
		SuperadminOnly:  true,
		Official:        true,
		Image:           "ghcr.io/aknalre/resto-services:latest",
		Versions:        []string{"1.1.0", "1.0.0", "latest"},
		ContainerPort:   5057,
		DefaultHostPort: 18025,
		OpenPath:        "/",
		NotesID:         "Menggunakan PostgreSQL server panel Reneo (database terpisah otomatis tanpa container Postgres tambahan). Beranda platform tampil di (/), website demo di /r/kedai-heritage, panel admin restoran di /admin, dan portal superadmin di /superadmin/restaurants.",
		NotesEN:         "Reuses the Reneo Panel PostgreSQL server (auto-provisioned logical database with zero extra Postgres containers). Platform home loads at (/), demo storefront at /r/kedai-heritage, tenant admin at /admin, and superadmin portal at /superadmin/restaurants.",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "data", ContainerPath: "/app/data", Label: "Data & Media Reneo Resto"},
		},
		Env: []catalogEnvSpec{
			{Key: "DATABASE_URL", DefaultValue: "", LabelID: "Koneksi PostgreSQL", LabelEN: "PostgreSQL Database URL", Hidden: true},
			{Key: "ADMIN_EMAIL", DefaultValue: "admin@reneo.my.id", LabelID: "Email Superadmin", LabelEN: "Superadmin Email"},
			{Key: "ADMIN_PASSWORD", DefaultValue: "", LabelID: "Kata Sandi Superadmin", LabelEN: "Superadmin Password", Secret: true},
			{Key: "SESSION_SECRET", DefaultValue: "", LabelID: "Kunci Rahasia Sesi (acak)", LabelEN: "Session Secret Key", Secret: true},
			{Key: "PLATFORM_DOMAIN", DefaultValue: "resto.reneo.my.id", LabelID: "Domain Utama Platform", LabelEN: "Platform Root Domain"},
		},
	},
	{
		ID:              "adguard-home",
		Name:            "AdGuard Home",
		TaglineID:       "DNS blocker tingkat jaringan untuk memblokir iklan, pelacak, & malware",
		TaglineEN:       "Network-wide DNS sinkhole for blocking ads, trackers, and malware",
		DescriptionID:   "Server DNS pribadi dengan dashboard analitik kueri, parental control, dan dukungan DoH/DoT.",
		DescriptionEN:   "Private DNS server with query analytics dashboard, parental control, and DoH/DoT support.",
		Category:        "security",
		IconKey:         "adguard-home",
		IconColor:       "emerald",
		Image:           "adguard/adguardhome:latest",
		Versions:        []string{"latest"},
		ContainerPort:   3000,
		DefaultHostPort: 18012,
		OpenPath:        "/",
		NotesID:         "Wizard setup awal berjalan di port 3000; saat setup, arahkan web admin port ke 3000 agar tetap dapat dibuka lewat proxy ini.",
		NotesEN:         "Initial setup runs on port 3000; keep the admin web port set to 3000 during setup so this proxy stays reachable.",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "work", ContainerPath: "/opt/adguardhome/work", Label: "Data kerja AdGuard Home"},
			{HostSubdir: "conf", ContainerPath: "/opt/adguardhome/conf", Label: "Konfigurasi AdGuard Home"},
		},
	},
	{
		ID:              "jellyfin",
		Name:            "Jellyfin",
		TaglineID:       "Server streaming media film, serial TV, dan musik open-source",
		TaglineEN:       "Free and open-source media server for movies, TV shows, and music",
		DescriptionID:   "Streaming koleksi video dan musik pribadi ke browser, TV, maupun ponsel tanpa biaya langganan.",
		DescriptionEN:   "Stream your personal video and music library to browsers, TVs, and mobile apps without subscriptions.",
		Category:        "media",
		IconKey:         "jellyfin",
		IconColor:       "violet",
		Image:           "jellyfin/jellyfin:latest",
		Versions:        []string{"latest", "10.10"},
		ContainerPort:   8096,
		DefaultHostPort: 18013,
		OpenPath:        "/",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "config", ContainerPath: "/config", Label: "Konfigurasi & metadata Jellyfin"},
			{HostSubdir: "cache", ContainerPath: "/cache", Label: "Cache transcoding"},
			{HostSubdir: "media", ContainerPath: "/media", Label: "Direktori media"},
		},
		Env: []catalogEnvSpec{
			{Key: "TZ", DefaultValue: "Asia/Jakarta", LabelID: "Zona Waktu", LabelEN: "Timezone"},
		},
	},
	{
		ID:              "nextcloud",
		Name:            "Nextcloud",
		TaglineID:       "Cloud storage pribadi, sinkronisasi berkas, kalender & kolaborasi tim",
		TaglineEN:       "Self-hosted cloud storage, file sync, calendar, and team collaboration",
		DescriptionID:   "Alternatif Google Drive dan Office pribadi yang menyimpan seluruh data dan dokumen di server Anda.",
		DescriptionEN:   "Private alternative to Google Drive for storing files, photos, calendars, and shared documents on your server.",
		Category:        "files",
		IconKey:         "nextcloud",
		IconColor:       "blue",
		Image:           "nextcloud:latest",
		Versions:        []string{"latest", "apache", "30"},
		ContainerPort:   80,
		DefaultHostPort: 18014,
		OpenPath:        "/",
		NotesID:         "SQLite bawaan dapat langsung digunakan saat wizard awal untuk penggunaan pribadi.",
		NotesEN:         "Built-in SQLite works out of the box during initial setup for personal use.",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "html", ContainerPath: "/var/www/html", Label: "Data & aplikasi Nextcloud"},
		},
	},
	{
		ID:              "nginx-proxy-manager",
		Name:            "Nginx Proxy Manager",
		TaglineID:       "Manajemen reverse proxy visual dengan sertifikat SSL Let's Encrypt otomatis",
		TaglineEN:       "Visual reverse proxy manager with automated Let's Encrypt SSL certificates",
		DescriptionID:   "Kelola domain, subdomain, access list, dan SSL certificate melalui antarmuka web tanpa konfigurasi manual.",
		DescriptionEN:   "Manage proxy hosts, domains, access lists, and SSL certificates from a clean web interface.",
		Category:        "security",
		IconKey:         "nginx-proxy-manager",
		IconColor:       "amber",
		Image:           "jc21/nginx-proxy-manager:latest",
		Versions:        []string{"latest", "2"},
		ContainerPort:   81,
		DefaultHostPort: 18015,
		OpenPath:        "/",
		NotesID:         "Login awal: admin@example.com / changeme (segera ubah setelah masuk).",
		NotesEN:         "Default login: admin@example.com / changeme (change immediately after login).",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "data", ContainerPath: "/data", Label: "Database & konfigurasi proxy"},
			{HostSubdir: "letsencrypt", ContainerPath: "/etc/letsencrypt", Label: "Sertifikat SSL Let's Encrypt"},
		},
	},
	{
		ID:              "open-webui",
		Name:            "Open WebUI",
		TaglineID:       "Antarmuka web modern untuk model AI lokal (Ollama) & API kompatibel OpenAI",
		TaglineEN:       "Modern ChatGPT-style web interface for local Ollama models and OpenAI APIs",
		DescriptionID:   "Jalankan obrolan AI, RAG dokumen, dan manajemen prompt secara privat terhubung ke Ollama atau endpoint OpenAI.",
		DescriptionEN:   "Run private AI chat, document RAG, and prompt workflows connected to Ollama or OpenAI-compatible endpoints.",
		Category:        "automation",
		IconKey:         "open-webui",
		IconColor:       "slate",
		Image:           "ghcr.io/open-webui/open-webui:main",
		Versions:        []string{"main", "latest"},
		ContainerPort:   8080,
		DefaultHostPort: 18016,
		OpenPath:        "/",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "data", ContainerPath: "/app/backend/data", Label: "Database riwayat chat & model"},
		},
		Env: []catalogEnvSpec{
			{Key: "OLLAMA_BASE_URL", DefaultValue: "http://host.docker.internal:11434", LabelID: "URL Ollama Server", LabelEN: "Ollama Server URL"},
			{Key: "WEBUI_AUTH", DefaultValue: "true", LabelID: "Aktifkan Autentikasi Akun", LabelEN: "Enable User Auth"},
		},
	},
	{
		ID:              "beszel",
		Name:            "Beszel",
		TaglineID:       "Hub pemantauan server ringan dengan riwayat CPU, RAM, disk, & Docker",
		TaglineEN:       "Lightweight server monitoring hub with CPU, memory, disk, and Docker stats",
		DescriptionID:   "Pantau statistik beberapa server dan status container Docker dengan konsumsi sumber daya sangat kecil.",
		DescriptionEN:   "Monitor server metrics, resource alerts, and Docker container stats with minimal footprint.",
		Category:        "monitoring",
		IconKey:         "beszel",
		IconColor:       "cyan",
		Image:           "henrygd/beszel:latest",
		Versions:        []string{"latest"},
		ContainerPort:   8090,
		DefaultHostPort: 18017,
		OpenPath:        "/",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "data", ContainerPath: "/beszel_data", Label: "Database metrik Beszel"},
		},
	},
	{
		ID:              "actual-budget",
		Name:            "Actual Budget",
		TaglineID:       "Aplikasi manajemen keuangan & anggaran pribadi berkonsep local-first",
		TaglineEN:       "Local-first personal finance and envelope budgeting application",
		DescriptionID:   "Kelola pemasukan, pengeluaran, target tabungan, dan laporan kas bulanan secara privat di server Anda.",
		DescriptionEN:   "Track expenses, manage monthly budgets, and analyze cashflow privately on your own server.",
		Category:        "files",
		IconKey:         "actual-budget",
		IconColor:       "violet",
		Image:           "actualbudget/actual-server:latest",
		Versions:        []string{"latest"},
		ContainerPort:   5006,
		DefaultHostPort: 18018,
		OpenPath:        "/",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "data", ContainerPath: "/data", Label: "Data anggaran Actual"},
		},
	},
	{
		ID:              "vikunja",
		Name:            "Vikunja",
		TaglineID:       "Manajer tugas & papan Kanban open-source alternatif Trello/Todoist",
		TaglineEN:       "Open-source task manager and Kanban board alternative to Trello and Todoist",
		DescriptionID:   "Atur daftar tugas proyek, papan Kanban, kalender tenggat waktu, dan kolaborasi tim dengan SQLite bawaan.",
		DescriptionEN:   "Organize project tasks, Kanban boards, Gantt timelines, and team checklists with built-in SQLite.",
		Category:        "automation",
		IconKey:         "vikunja",
		IconColor:       "blue",
		Image:           "vikunja/vikunja:latest",
		Versions:        []string{"latest"},
		ContainerPort:   3456,
		DefaultHostPort: 18019,
		OpenPath:        "/",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "files", ContainerPath: "/app/vikunja/files", Label: "Berkas & database SQLite Vikunja"},
		},
	},
	{
		ID:              "metube",
		Name:            "MeTube",
		TaglineID:       "Antarmuka web yt-dlp untuk mengunduh video & audio dari berbagai platform",
		TaglineEN:       "Web GUI for yt-dlp to download videos and audio from YouTube and more",
		DescriptionID:   "Unduh video maupun audio playlist langsung ke folder server dengan pemilihan format dan kualitas otomatis.",
		DescriptionEN:   "Download videos and audio playlists directly to your server storage with format presets.",
		Category:        "media",
		IconKey:         "metube",
		IconColor:       "rose",
		Image:           "ghcr.io/alexta69/metube:latest",
		Versions:        []string{"latest"},
		ContainerPort:   8081,
		DefaultHostPort: 18020,
		OpenPath:        "/",
		Volumes: []catalogVolumeSpec{
			{HostSubdir: "downloads", ContainerPath: "/downloads", Label: "Folder hasil unduhan"},
		},
	},
	{
		ID:              "pairdrop",
		Name:            "PairDrop",
		TaglineID:       "Berbagi berkas lintas perangkat bergaya AirDrop langsung di browser",
		TaglineEN:       "Local AirDrop-style cross-platform file sharing directly in your browser",
		DescriptionID:   "Kirim foto, video, dan dokumen antar ponsel atau PC dengan cepat tanpa instalasi aplikasi tambahan.",
		DescriptionEN:   "Transfer files across phones and desktops instantaneously over local network or rooms.",
		Category:        "files",
		IconKey:         "pairdrop",
		IconColor:       "sky",
		Image:           "lscr.io/linuxserver/pairdrop:latest",
		Versions:        []string{"latest"},
		ContainerPort:   3000,
		DefaultHostPort: 18021,
		OpenPath:        "/",
		Env: []catalogEnvSpec{
			{Key: "TZ", DefaultValue: "Asia/Jakarta", LabelID: "Zona Waktu", LabelEN: "Timezone"},
		},
	},
}

func findCatalogApp(id string) (CatalogApp, bool) {
	trimmed := strings.TrimSpace(id)
	for _, item := range builtinCatalogApps {
		if item.ID == trimmed {
			return item, true
		}
	}
	return CatalogApp{}, false
}

var customCatalogMu sync.Mutex

func (s *Server) customCatalogPath() string {
	return filepath.Join(s.cfg.StateDir, "custom_app_catalog.json")
}

func (s *Server) loadCustomCatalogApps() []CatalogApp {
	customCatalogMu.Lock()
	defer customCatalogMu.Unlock()
	data, err := os.ReadFile(s.customCatalogPath())
	if err != nil {
		return nil
	}
	var items []CatalogApp
	if err := json.Unmarshal(data, &items); err != nil {
		return nil
	}
	return items
}

func (s *Server) saveCustomCatalogApps(items []CatalogApp) error {
	customCatalogMu.Lock()
	defer customCatalogMu.Unlock()
	if err := os.MkdirAll(s.cfg.StateDir, 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.customCatalogPath(), raw, 0o600)
}

func (s *Server) findCatalogAppByID(id string) (CatalogApp, bool) {
	if item, ok := findCatalogApp(id); ok {
		return item, true
	}
	trimmed := strings.TrimSpace(id)
	for _, item := range s.loadCustomCatalogApps() {
		if item.ID == trimmed {
			return item, true
		}
	}
	return CatalogApp{}, false
}

type createCustomCatalogRequest struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Tagline         string   `json:"tagline"`
	Description     string   `json:"description"`
	Category        string   `json:"category"`
	IconKey         string   `json:"iconKey"`
	IconColor       string   `json:"iconColor"`
	Image           string   `json:"image"`
	Versions        []string `json:"versions"`
	ContainerPort   int      `json:"containerPort"`
	DefaultHostPort int      `json:"defaultHostPort"`
	OpenPath        string   `json:"openPath"`
	Notes           string   `json:"notes"`
}

var customCatalogSlugRe = regexp.MustCompile(`[^a-z0-9-]+`)

func customCatalogSlug(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = customCatalogSlugRe.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func (s *Server) handleCreateCustomCatalogApp(w http.ResponseWriter, r *http.Request) {
	actor := s.currentUserRecord(r)
	if actor == nil || !auth.IsSuperAdmin(actor.Role) {
		s.writeJSON(w, http.StatusForbidden, jsonResponse{"error": "hanya superadmin yang dapat menambahkan item katalog"})
		return
	}
	var req createCustomCatalogRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "payload tidak valid"})
		return
	}
	name := strings.TrimSpace(req.Name)
	image := strings.TrimSpace(req.Image)
	if name == "" || image == "" {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "nama dan image Docker wajib diisi"})
		return
	}
	if req.ContainerPort < 1 || req.ContainerPort > 65535 {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "port container tidak valid (1-65535)"})
		return
	}
	slug := customCatalogSlug(req.ID)
	if slug == "" {
		slug = customCatalogSlug(name)
	}
	if slug == "" {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "id/slug katalog tidak valid"})
		return
	}
	if _, exists := s.findCatalogAppByID(slug); exists {
		s.writeJSON(w, http.StatusConflict, jsonResponse{"error": "aplikasi dengan ID tersebut sudah ada di katalog"})
		return
	}
	tagline := strings.TrimSpace(req.Tagline)
	if tagline == "" {
		tagline = name
	}
	desc := strings.TrimSpace(req.Description)
	if desc == "" {
		desc = tagline
	}
	cat := strings.TrimSpace(req.Category)
	if cat == "" {
		cat = "tools"
	}
	iconKey := strings.TrimSpace(req.IconKey)
	if iconKey == "" {
		iconKey = "box"
	}
	iconColor := strings.TrimSpace(req.IconColor)
	if iconColor == "" {
		iconColor = "sky"
	}
	openPath := strings.TrimSpace(req.OpenPath)
	if openPath == "" {
		openPath = "/"
	} else if !strings.HasPrefix(openPath, "/") {
		openPath = "/" + openPath
	}
	defaultHostPort := req.DefaultHostPort
	if defaultHostPort < 1 || defaultHostPort > 65535 {
		defaultHostPort = 18100
	}
	versions := req.Versions
	if len(versions) == 0 {
		if idx := strings.LastIndex(image, ":"); idx > strings.LastIndex(image, "/") {
			versions = []string{image[idx+1:]}
		} else {
			versions = []string{"latest"}
		}
	}
	item := CatalogApp{
		ID:              slug,
		Name:            name,
		TaglineID:       tagline,
		TaglineEN:       tagline,
		DescriptionID:   desc,
		DescriptionEN:   desc,
		Category:        cat,
		IconKey:         iconKey,
		IconColor:       iconColor,
		Image:           image,
		Versions:        versions,
		ContainerPort:   req.ContainerPort,
		DefaultHostPort: defaultHostPort,
		OpenPath:        openPath,
		NotesID:         strings.TrimSpace(req.Notes),
		NotesEN:         strings.TrimSpace(req.Notes),
	}
	existing := s.loadCustomCatalogApps()
	existing = append(existing, item)
	if err := s.saveCustomCatalogApps(existing); err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.auditSensitiveAction(r, actor, "appcatalog.create_catalog", "ok", map[string]any{"id": item.ID, "image": item.Image})
	s.writeJSON(w, http.StatusCreated, jsonResponse{"item": item})
}

func (s *Server) handleDeleteCustomCatalogApp(w http.ResponseWriter, r *http.Request) {
	actor := s.currentUserRecord(r)
	if actor == nil || !auth.IsSuperAdmin(actor.Role) {
		s.writeJSON(w, http.StatusForbidden, jsonResponse{"error": "hanya superadmin yang dapat menghapus item katalog kustom"})
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if _, isBuiltin := findCatalogApp(id); isBuiltin {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "item katalog bawaan tidak dapat dihapus"})
		return
	}
	existing := s.loadCustomCatalogApps()
	next := make([]CatalogApp, 0, len(existing))
	found := false
	for _, item := range existing {
		if item.ID == id {
			found = true
			continue
		}
		next = append(next, item)
	}
	if !found {
		s.writeJSON(w, http.StatusNotFound, jsonResponse{"error": "item katalog kustom tidak ditemukan"})
		return
	}
	if err := s.saveCustomCatalogApps(next); err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.writeJSON(w, http.StatusOK, jsonResponse{"ok": true})
}

type installedAppView struct {
	database.InstalledApp
	KeepPrefix      bool   `json:"keepPrefix"`
	ProxyPath       string `json:"proxyPath"`
	ContainerID     string `json:"containerId,omitempty"`
	ContainerStatus string `json:"containerStatus,omitempty"`
	ContainerState  string `json:"containerState,omitempty"`
	VersionTag      string `json:"versionTag,omitempty"`
	ResolvedVersion string `json:"resolvedVersion,omitempty"`
	IsFloatingTag   bool   `json:"isFloatingTag,omitempty"`
	CurrentDigest   string `json:"currentDigest,omitempty"`
	PreviousImage   string `json:"previousImage,omitempty"`
	PreviousDigest  string `json:"previousDigest,omitempty"`
	PreviousVersion string `json:"previousVersion,omitempty"`
	CanRollback     bool   `json:"canRollback,omitempty"`
}

type appConfigMeta struct {
	KeepPrefix      bool   `json:"keepPrefix,omitempty"`
	NotesID         string `json:"notesId,omitempty"`
	NotesEN         string `json:"notesEn,omitempty"`
	PreviousImage   string `json:"previousImage,omitempty"`
	PreviousDigest  string `json:"previousDigest,omitempty"`
	PreviousVersion string `json:"previousVersion,omitempty"`
	CurrentDigest   string `json:"currentDigest,omitempty"`
	ResolvedVersion string `json:"resolvedVersion,omitempty"`
}

func parseAppConfigMeta(raw string) appConfigMeta {
	var meta appConfigMeta
	if strings.TrimSpace(raw) != "" {
		_ = json.Unmarshal([]byte(raw), &meta)
	}
	return meta
}

func sanitizeAppSlug(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func normalizeOpenPath(raw string, slugs ...string) string {
	p := strings.TrimSpace(raw)
	if p == "" {
		return "/"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	// Strip proxy prefix if accidentally included (/api/v1/app-catalog/proxy/<id>)
	if idx := strings.Index(p, appCatalogProxyPrefix); idx != -1 {
		rest := p[idx+len(appCatalogProxyPrefix):]
		if slash := strings.Index(rest, "/"); slash != -1 {
			p = rest[slash:]
		} else {
			return "/"
		}
	}
	// Strip repeated leading /app/ or /app
	for strings.HasPrefix(p, "/app/") {
		p = strings.TrimPrefix(p, "/app")
	}
	if p == "/app" {
		return "/"
	}
	// Strip specified slugs
	for _, s := range slugs {
		clean := strings.TrimSpace(s)
		if clean == "" {
			continue
		}
		prefix := "/" + clean
		for strings.HasPrefix(p, prefix+"/") {
			p = strings.TrimPrefix(p, prefix)
		}
		if p == prefix {
			return "/"
		}
	}
	// Strip builtin catalog IDs (e.g. /grafana, /n8n, /uptime-kuma)
	for _, cat := range builtinCatalogApps {
		prefix := "/" + cat.ID
		for strings.HasPrefix(p, prefix+"/") {
			p = strings.TrimPrefix(p, prefix)
		}
		if p == prefix {
			return "/"
		}
	}
	if p == "" || !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	for strings.Contains(p, "//") {
		p = strings.ReplaceAll(p, "//", "/")
	}
	return p
}

func (s *Server) uniqueAppSlug(userID int64, base string) string {
	slug := sanitizeAppSlug(base)
	if slug == "" {
		slug = "app"
	}
	if len(slug) > 60 {
		slug = strings.Trim(slug[:60], "-")
	}
	usedContainers := make(map[string]bool)
	if containers, err := docker.ListContainers(); err == nil {
		for _, c := range containers {
			for _, n := range c.Names {
				usedContainers[strings.TrimPrefix(n, "/")] = true
			}
		}
	}
	candidate := slug
	for i := 2; i < 100; i++ {
		existing, _ := s.database.GetInstalledAppBySlug(userID, candidate)
		projectName := fmt.Sprintf("reneo-app-%d-%s", userID, candidate)
		if existing == nil && !usedContainers[projectName] {
			return candidate
		}
		candidate = fmt.Sprintf("%s-%d", slug, i)
	}
	return fmt.Sprintf("%s-%d", slug, time.Now().Unix()%10000)
}

func effectiveKeepPrefix(app database.InstalledApp, meta appConfigMeta) bool {
	if app.CatalogID == "n8n" || app.CatalogID == "stirling-pdf" || app.CatalogID == "reneo-crm" || app.CatalogID == "reneo-sidesa" {
		return false
	}
	return meta.KeepPrefix
}

func matchContainerForApp(app database.InstalledApp, containers []docker.Container, scope ownerScope) *docker.Container {
	if app.ContainerName == "" {
		return nil
	}
	want := strings.TrimPrefix(app.ContainerName, "/")
	for i := range containers {
		c := &containers[i]
		if !scope.all && !scope.has(c.OwnerUserID) {
			continue
		}
		for _, name := range c.Names {
			clean := strings.TrimPrefix(name, "/")
			if clean == want || clean == want+"-"+want || strings.HasPrefix(clean, want+"-") {
				return c
			}
		}
		if strings.EqualFold(strings.TrimSpace(c.ProjectName), want) {
			return c
		}
	}
	return nil
}

// ensureOfficialAppPostgres provisions a dedicated logical database for official Reneo apps
// (reneo-crm, reneo-sidesa, reneo-resto) inside Reneo Panel's own PostgreSQL server whenever
// containers can reach it: avoiding bloated separate Postgres containers and images per app.
// Existing legacy dedicated DB containers (e.g. reneo-crm-db) are reused transparently so upgrades
// never lose data; if Panel PG is strictly loopback-only on the host, all official apps share a
// single managed Postgres container (reneo-official-db) with separate logical databases.
func (s *Server) ensureOfficialAppPostgres(actor *database.User, specID, legacyDBName string) (string, error) {
	if actor == nil || s.database == nil || !s.database.IsConnected() {
		return "", errors.New("database panel tidak aktif")
	}
	// 1. Preserve existing legacy dedicated container if already provisioned for this app
	if existing, err := s.database.ListManagedDatabases(actor.ID, false); err == nil {
		for i := range existing {
			item := &existing[i]
			if item.Engine == "postgres" && item.Status != "error" && item.Name == legacyDBName {
				return s.ensureManagedDependencyDB(actor, "postgres", legacyDBName)
			}
		}
	}

	logicalDB := userdb.SQLIdent(strings.ReplaceAll(specID, "-", "_"))
	if logicalDB == "" {
		logicalDB = userdb.SQLIdent(legacyDBName)
	}

	// 2. Primary: reuse Reneo Panel's own PostgreSQL server (zero extra containers / images)
	if pgHost, pgPort, _, pgUser, pgPass, ok := s.database.ConnectionDetails(); ok {
		containerHost := ""
		containerPort := pgPort

		// Check if Panel PG itself is a Docker container publishing pgPort
		if containers, cErr := docker.ListContainers(); cErr == nil {
			wantPort, _ := strconv.Atoi(pgPort)
			for _, c := range containers {
				if strings.ToLower(c.State) != "running" {
					continue
				}
				if !strings.Contains(strings.ToLower(c.Image), "postgres") {
					continue
				}
				rawName := ""
				if len(c.Names) > 0 {
					rawName = strings.TrimPrefix(strings.TrimSpace(c.Names[0]), "/")
				}
				for _, p := range c.Ports {
					if int(p.PublicPort) == wantPort || (rawName != "" && strings.EqualFold(pgHost, rawName) && p.PrivatePort == 5432) {
						if rawName != "" && docker.EnsureContainerOnNetwork("reneo-internal", rawName) == nil {
							containerHost = rawName
							containerPort = "5432"
							break
						}
					}
				}
				if containerHost != "" {
					break
				}
			}
		}

		// If not a Docker container, check if host/remote PostgreSQL is reachable from container network
		if containerHost == "" {
			lowerHost := strings.ToLower(strings.TrimSpace(pgHost))
			if lowerHost != "127.0.0.1" && lowerHost != "localhost" && lowerHost != "::1" {
				containerHost = pgHost
			} else {
				// Probe docker bridge gateway (172.17.0.1) to see if host PostgreSQL listens beyond loopback
				if conn, dErr := net.DialTimeout("tcp", net.JoinHostPort("172.17.0.1", pgPort), 350*time.Millisecond); dErr == nil {
					_ = conn.Close()
					containerHost = "host.docker.internal"
				}
			}
		}

		if containerHost != "" {
			if err := s.database.EnsureLogicalDatabase(logicalDB); err == nil {
				u := &url.URL{
					Scheme:   "postgres",
					User:     url.UserPassword(pgUser, pgPass),
					Host:     net.JoinHostPort(containerHost, containerPort),
					Path:     "/" + logicalDB,
					RawQuery: "sslmode=disable",
				}
				return u.String(), nil
			}
		}
	}

	// 3. Fallback when host Postgres only listens on 127.0.0.1: share ONE single Postgres container across all official apps
	sharedURL, err := s.ensureManagedDependencyDB(actor, "postgres", "reneo-official-db")
	if err != nil {
		return "", err
	}
	parsed, pErr := url.Parse(sharedURL)
	if pErr != nil {
		return sharedURL, nil
	}
	// Create logical DB inside the shared reneo-official-db container so apps never collide on tables
	if existing, lErr := s.database.ListManagedDatabases(actor.ID, false); lErr == nil {
		for i := range existing {
			item := &existing[i]
			if item.Engine == "postgres" && item.Name == "reneo-official-db" && item.Status != "error" {
				cName := strings.TrimSpace(item.ContainerName)
				if cName == "" {
					cName = fmt.Sprintf("reneo-db-%d", item.ID)
				}
				ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
				_, _ = dockerOutput(ctx, "exec", cName, "psql", "-U", item.Username, "-d", item.DatabaseName, "-tc",
					fmt.Sprintf("SELECT 1 FROM pg_database WHERE datname = '%s'", logicalDB))
				out, _ := dockerOutput(ctx, "exec", cName, "psql", "-U", item.Username, "-d", item.DatabaseName, "-tAc",
					fmt.Sprintf("SELECT 1 FROM pg_database WHERE datname = '%s'", logicalDB))
				if strings.TrimSpace(out) != "1" {
					_, _ = dockerOutput(ctx, "exec", cName, "psql", "-U", item.Username, "-d", item.DatabaseName, "-c",
						fmt.Sprintf(`CREATE DATABASE "%s"`, logicalDB))
				}
				cancel()
				parsed.Path = "/" + logicalDB
				return parsed.String(), nil
			}
		}
	}
	return sharedURL, nil
}

func (s *Server) ensureManagedDependencyDB(actor *database.User, engineID, defaultName string) (string, error) {
	if actor == nil || s.database == nil || !s.database.IsConnected() {
		return "", errors.New("database panel tidak aktif")
	}
	engine, ok := userdb.Lookup(engineID)
	if !ok {
		return "", fmt.Errorf("engine %s tidak didukung", engineID)
	}
	existing, err := s.database.ListManagedDatabases(actor.ID, false)
	if err == nil {
		var matched *database.ManagedDatabase
		for i := range existing {
			item := &existing[i]
			if item.Engine != engineID || item.Status == "error" {
				continue
			}
			// Only reuse the dedicated dependency DB matching defaultName to avoid colliding with another app's schema
			if item.Name == defaultName {
				matched = item
				break
			}
		}
		if matched != nil {
			if matched.Status == "stopped" {
				_ = userdb.Start(matched.ID)
				_ = s.database.SetManagedDatabaseStatus(matched.ID, "ready", "")
			}
			password, decErr := crypto.Decrypt(s.cfg.EncryptionKey, matched.PasswordEncrypted)
			if decErr == nil && password != "" {
				cName := strings.TrimSpace(matched.ContainerName)
				if cName == "" {
					cName = fmt.Sprintf("reneo-db-%d", matched.ID)
				}
				if netErr := docker.EnsureContainerOnNetwork("reneo-internal", cName); netErr == nil {
					return userdb.ConnectionURL(engine, cName, engine.InternalPort, matched.DatabaseName, matched.Username, password), nil
				}
				return userdb.ConnectionURL(engine, "host.docker.internal", matched.HostPort, matched.DatabaseName, matched.Username, password), nil
			}
		}
	}

	s.databaseCreateMu.Lock()
	defer s.databaseCreateMu.Unlock()
	port, err := s.allocateDatabasePort()
	if err != nil {
		return "", err
	}
	password, err := userdb.RandomPassword(24)
	if err != nil {
		return "", err
	}
	encrypted, err := crypto.Encrypt(s.cfg.EncryptionKey, password)
	if err != nil {
		return "", err
	}
	dbName, dbUser := "", ""
	if engine.HasDatabaseName {
		dbName = userdb.SQLIdent(defaultName)
	}
	if engine.HasUser {
		dbUser = userdb.SQLIdent(defaultName)
	}
	row, err := s.database.CreateManagedDatabase(actor.ID, defaultName, engine.ID, engine.DefaultVersion, dbName, dbUser, encrypted, port)
	if err != nil {
		return "", err
	}
	spec := userdb.Spec{
		ID:        row.ID,
		OwnerID:   actor.ID,
		OwnerName: actor.Username,
		Name:      defaultName,
		Engine:    engine,
		Version:   engine.DefaultVersion,
		HostPort:  port,
		Database:  dbName,
		User:      dbUser,
		Password:  password,
	}
	if err := userdb.Create(spec); err != nil {
		_ = s.database.SetManagedDatabaseStatus(row.ID, "error", err.Error())
		return "", err
	}
	_ = s.database.SetManagedDatabaseStatus(row.ID, "ready", "")
	cName := strings.TrimSpace(row.ContainerName)
	if cName == "" {
		cName = fmt.Sprintf("reneo-db-%d", row.ID)
	}
	if netErr := docker.EnsureContainerOnNetwork("reneo-internal", cName); netErr == nil {
		return userdb.ConnectionURL(engine, cName, engine.InternalPort, dbName, dbUser, password), nil
	}
	return userdb.ConnectionURL(engine, "host.docker.internal", port, dbName, dbUser, password), nil
}

func (s *Server) buildInstalledAppView(app database.InstalledApp, containers []docker.Container, scope ownerScope) installedAppView {
	meta := parseAppConfigMeta(app.ConfigJSON)
	slug := strings.TrimSpace(app.Slug)
	cleanOpen := normalizeOpenPath(app.OpenPath, slug, app.CatalogID)
	var proxyPath string
	if slug != "" {
		proxyPath = fmt.Sprintf("/app/%s%s", slug, cleanOpen)
	} else {
		proxyPath = fmt.Sprintf("%s%d%s", appCatalogProxyPrefix, app.ID, cleanOpen)
	}
	if !app.UseProxy && app.TargetURL != "" {
		proxyPath = app.TargetURL
	}
	app.OpenPath = cleanOpen
	if app.CatalogID != "" {
		if cat, ok := s.findCatalogAppByID(app.CatalogID); ok && cat.IconKey != "" {
			switch strings.ToLower(strings.TrimSpace(app.IconKey)) {
			case "", "activity", "folder", "wrench", "workflow", "shield", "bar-chart", "chart", "file-text", "pen-tool", "pen", "git-branch", "notebook", "note", "box", "globe":
				app.IconKey = cat.IconKey
			}
		}
	}
	tag := extractImageTag(app.Image)
	isFloating := isFloatingImageTag(tag)
	resolvedVer := resolveInstalledVersion(tag, meta.ResolvedVersion, nil)

	view := installedAppView{
		InstalledApp:    app,
		KeepPrefix:      effectiveKeepPrefix(app, meta),
		ProxyPath:       proxyPath,
		VersionTag:      tag,
		ResolvedVersion: resolvedVer,
		IsFloatingTag:   isFloating,
		CurrentDigest:   shortDigest(meta.CurrentDigest),
		PreviousImage:   meta.PreviousImage,
		PreviousDigest:  shortDigest(meta.PreviousDigest),
		PreviousVersion: meta.PreviousVersion,
		CanRollback:     strings.TrimSpace(meta.PreviousImage) != "" || strings.TrimSpace(meta.PreviousDigest) != "",
	}
	if app.Kind == "docker" || app.Kind == "existing-container" {
		if matched := matchContainerForApp(app, containers, scope); matched != nil {
			view.ContainerID = matched.ID
			view.ContainerStatus = matched.Status
			view.ContainerState = matched.State
			if v := resolveInstalledVersion(tag, meta.ResolvedVersion, matched.Labels); v != "" {
				view.ResolvedVersion = v
			}
		} else {
			view.ContainerState = "missing"
		}
	}
	return view
}

func (s *Server) handleAppCatalogList(w http.ResponseWriter, r *http.Request) {
	actor := s.currentUserRecord(r)
	if actor == nil {
		s.writeJSON(w, http.StatusUnauthorized, jsonResponse{"error": "unauthorized"})
		return
	}
	if s.isDemoUser(actor) {
		s.writeJSON(w, http.StatusForbidden, jsonResponse{"error": "demo account cannot access app catalog"})
		return
	}

	catalog := make([]CatalogApp, 0, len(builtinCatalogApps))
	isSuper := auth.IsSuperAdmin(actor.Role)
	for _, item := range builtinCatalogApps {
		if item.SuperadminOnly && !isSuper {
			continue
		}
		catalog = append(catalog, item)
	}
	for _, item := range s.loadCustomCatalogApps() {
		if item.SuperadminOnly && !isSuper {
			continue
		}
		catalog = append(catalog, item)
	}

	bypassCache := r.URL.Query().Get("refresh") == "1" || strings.EqualFold(r.URL.Query().Get("refresh"), "true")

	if bypassCache {
		s.refreshCatalogTagsConcurrent(r.Context(), catalog)
	} else {
		s.applyCachedCatalogTagsAndWarmup(catalog)
	}

	installed, err := s.database.ListInstalledApps(actor.ID)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}

	containers, _ := docker.ListContainers()
	scope := s.ownerScopeFor(actor)
	repairedAny := false
	for _, item := range installed {
		if item.Kind != "docker" || strings.TrimSpace(item.ContainerName) == "" {
			continue
		}
		if !bypassCache {
			checkKey := fmt.Sprintf("%d:%s", item.ID, item.ContainerName)
			if _, loaded := s.appCatalogChecked.LoadOrStore(checkKey, struct{}{}); loaded {
				continue
			}
		}
		matched := matchContainerForApp(item, containers, scope)
		owner, ownerErr := s.resolveDockerOwnerContext(actor, item.UserID)
		if ownerErr != nil {
			continue
		}
		composePath := filepath.Join(owner.DockerRootDir, item.ContainerName, "compose.yml")
		rawCompose, readErr := os.ReadFile(composePath)
		if readErr != nil || len(rawCompose) == 0 {
			continue
		}
		sanitized, changed := sanitizeExistingAppCompose(string(rawCompose), item.ContainerName, item.CatalogID)
		if changed || matched == nil {
			ensureAppVolumePermissions(owner, item.ContainerName)
			_ = docker.DeleteContainer(item.ContainerName+"-"+item.ContainerName, false, false)
			if _, deployErr := docker.DeployFromCompose(owner, docker.DeployComposeRequest{
				Name:        item.ContainerName,
				ComposeYAML: sanitized,
			}); deployErr == nil {
				ensureAppVolumePermissions(owner, item.ContainerName)
				repairedAny = true
			}
		}
	}
	if repairedAny {
		containers, _ = docker.ListContainers()
	}
	views := make([]installedAppView, 0, len(installed))
	for _, item := range installed {
		views = append(views, s.buildInstalledAppView(item, containers, scope))
	}

	hasOwnCrm := false
	hasOwnSidesa := false
	for _, item := range installed {
		if item.CatalogID == "reneo-crm" {
			hasOwnCrm = true
		}
		if item.CatalogID == "reneo-sidesa" {
			hasOwnSidesa = true
		}
	}

	resp := jsonResponse{
		"catalog":   catalog,
		"installed": views,
	}
	if !hasOwnCrm {
		if shared := s.resolveSharedReneoCrmApp(); shared != nil {
			openPath := strings.TrimSpace(shared.OpenPath)
			if openPath == "" || openPath == "/" {
				openPath = "/"
			} else if !strings.HasPrefix(openPath, "/") {
				openPath = "/" + openPath
			}
			resp["sharedCrm"] = jsonResponse{
				"name":      shared.Name,
				"slug":      shared.Slug,
				"iconKey":   shared.IconKey,
				"iconColor": shared.IconColor,
				"openUrl":   "/app/" + shared.Slug + openPath,
			}
		}
	}
	if !hasOwnSidesa {
		if shared := s.resolveSharedReneoSidesaApp(); shared != nil {
			openPath := strings.TrimSpace(shared.OpenPath)
			if openPath == "" || openPath == "/" {
				openPath = "/"
			} else if !strings.HasPrefix(openPath, "/") {
				openPath = "/" + openPath
			}
			resp["sharedSidesa"] = jsonResponse{
				"name":      shared.Name,
				"slug":      shared.Slug,
				"iconKey":   shared.IconKey,
				"iconColor": shared.IconColor,
				"openUrl":   "/app/" + shared.Slug + openPath,
			}
		}
	}

	s.writeJSON(w, http.StatusOK, resp)
}

func (s *Server) resolveSharedReneoCrmApp() *database.InstalledApp {
	app, err := s.database.GetInstalledAppBySlugForAdmin("reneo-crm")
	if err != nil || app == nil || app.CatalogID != "reneo-crm" || strings.TrimSpace(app.Slug) == "" {
		return nil
	}
	return app
}

func (s *Server) resolveSharedReneoSidesaApp() *database.InstalledApp {
	app, err := s.database.GetInstalledAppBySlugForAdmin("reneo-sidesa")
	if err != nil || app == nil || app.CatalogID != "reneo-sidesa" || strings.TrimSpace(app.Slug) == "" {
		return nil
	}
	return app
}

type installCatalogAppRequest struct {
	Mode        string            `json:"mode"` // "catalog" | "existing-container" | "custom-url"
	CatalogID   string            `json:"catalogId"`
	Version     string            `json:"version"`
	Slug        string            `json:"slug"`
	ContainerID string            `json:"containerId"`
	Name        string            `json:"name"`
	Tagline     string            `json:"tagline"`
	Category    string            `json:"category"`
	IconKey     string            `json:"iconKey"`
	IconColor   string            `json:"iconColor"`
	HostPort    int               `json:"hostPort"`
	OpenPath    string            `json:"openPath"`
	TargetURL   string            `json:"targetUrl"`
	UseProxy    *bool             `json:"useProxy"`
	Env         map[string]string `json:"env"`
}

var dockerTagRe = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$`)

func splitImageRepoTag(image string) (repo, tag string) {
	trimmed := strings.TrimSpace(image)
	lastSlash := strings.LastIndexByte(trimmed, '/')
	lastColon := strings.LastIndexByte(trimmed, ':')
	if lastColon > lastSlash {
		return trimmed[:lastColon], trimmed[lastColon+1:]
	}
	return trimmed, "latest"
}

func resolveCatalogImage(baseImage, requestedVersion string) (string, error) {
	tag := strings.TrimSpace(requestedVersion)
	if tag == "" {
		return baseImage, nil
	}
	if !dockerTagRe.MatchString(tag) {
		return "", errors.New("tag versi image tidak valid (gunakan huruf, angka, titik, strip, atau garis bawah)")
	}
	repo, _ := splitImageRepoTag(baseImage)
	return repo + ":" + tag, nil
}

func validateTargetURLForRole(rawURL, role string, willProxy bool) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed == nil {
		return "", errors.New("URL target tidak valid")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", errors.New("URL harus menggunakan skema http:// atau https://")
	}
	host := strings.TrimSpace(parsed.Hostname())
	if host == "" {
		return "", errors.New("hostname URL wajib diisi")
	}
	if willProxy && !auth.IsSuperAdmin(role) {
		if err := rejectInternalTargetHost(host); err != nil {
			return "", err
		}
	}
	return parsed.String(), nil
}

func rejectInternalTargetHost(host string) error {
	lower := strings.ToLower(strings.TrimSpace(host))
	if lower == "localhost" || strings.HasSuffix(lower, ".localhost") || strings.HasSuffix(lower, ".local") || lower == "metadata.google.internal" {
		return errors.New("proxy custom URL untuk akun non-superadmin tidak boleh mengarah ke localhost atau jaringan lokal")
	}
	if ip := net.ParseIP(lower); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast() {
			return errors.New("proxy custom URL untuk akun non-superadmin tidak boleh mengarah ke alamat IP lokal/internal")
		}
		return nil
	}
	addrs, err := net.LookupIP(lower)
	if err == nil {
		for _, ip := range addrs {
			if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
				return errors.New("proxy custom URL untuk akun non-superadmin tidak boleh mengarah ke alamat IP lokal/internal")
			}
		}
	}
	return nil
}

func (s *Server) handleAppCatalogInstall(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	actor := s.currentUserRecord(r)
	if actor == nil {
		s.writeJSON(w, http.StatusUnauthorized, jsonResponse{"error": "unauthorized"})
		return
	}
	if s.isDemoUser(actor) {
		s.writeJSON(w, http.StatusForbidden, jsonResponse{"error": "demo account cannot install applications"})
		return
	}

	if quota, _ := s.database.GetUserQuota(actor.ID); quota != nil {
		existingApps, _ := s.database.ListInstalledApps(actor.ID)
		if len(existingApps) >= quota.MaxApps {
			if quota.MaxApps <= 0 {
				s.writeJSON(w, http.StatusForbidden, jsonResponse{"error": "paket hosting Anda tidak mengizinkan pemasangan aplikasi katalog"})
			} else {
				s.writeJSON(w, http.StatusForbidden, jsonResponse{"error": fmt.Sprintf("kuota aplikasi katalog telah mencapai batas paket Anda (%d/%d aplikasi)", len(existingApps), quota.MaxApps)})
			}
			return
		}
	}

	var req installCatalogAppRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "invalid JSON payload"})
		return
	}

	mode := strings.TrimSpace(req.Mode)
	if mode == "" {
		mode = "catalog"
	}

	switch mode {
	case "catalog":
		s.installFromCatalog(w, r, actor, req)
	case "existing-container":
		s.installFromExistingContainer(w, r, actor, req)
	case "custom-url":
		s.installFromCustomURL(w, r, actor, req)
	default:
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "invalid install mode"})
	}
}

func (s *Server) installFromCatalog(w http.ResponseWriter, r *http.Request, actor *database.User, req installCatalogAppRequest) {
	if !auth.HasCapability(actor.Role, auth.CapabilityDockerDeploy) {
		s.writeJSON(w, http.StatusForbidden, jsonResponse{"error": "tidak memiliki izin deploy container Docker"})
		return
	}
	spec, ok := s.findCatalogAppByID(req.CatalogID)
	if !ok {
		s.writeJSON(w, http.StatusNotFound, jsonResponse{"error": "aplikasi tidak ditemukan di katalog"})
		return
	}
	if spec.SuperadminOnly && !auth.IsSuperAdmin(actor.Role) {
		s.writeJSON(w, http.StatusForbidden, jsonResponse{"error": "aplikasi ini memerlukan hak superadmin"})
		return
	}
	if spec.ID == "reneo-crm" && !s.isHostAllowed(r.Host) {
		s.writeJSON(w, http.StatusForbidden, jsonResponse{"error": "Reneo CRM hanya dapat diinstal dari hostname dan domain yang diizinkan di lingkungan Reneo"})
		return
	}

	requestedVersion := strings.TrimSpace(req.Version)
	if requestedVersion == "" && isFloatingImageTag(extractImageTag(spec.Image)) {
		versions := spec.Versions
		if strings.HasPrefix(spec.Image, "ghcr.io/") || strings.Contains(spec.Image, "/") {
			if dynTags, dynErr := s.fetchRemoteImageTags(r.Context(), spec.Image, false); dynErr == nil && len(dynTags) > 0 {
				versions = mergeOrderedImageTags(dynTags, spec.Versions)
			}
		}
		if preferred := pickPreferredReleaseTag(versions); preferred != "" {
			requestedVersion = preferred
		}
	}
	imageRef, imgErr := resolveCatalogImage(spec.Image, requestedVersion)
	if imgErr != nil {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": imgErr.Error()})
		return
	}

	owner, err := s.resolveDockerOwnerContext(actor, actor.ID)
	if err != nil {
		s.writeJSON(w, http.StatusForbidden, jsonResponse{"error": err.Error()})
		return
	}
	if !auth.IsSuperAdmin(actor.Role) && owner.DiskQuotaMB > 0 && s.accountDiskUsed(actor) >= uint64(owner.DiskQuotaMB)<<20 {
		s.writeJSON(w, http.StatusForbidden, jsonResponse{"error": "kuota penyimpanan disk paket Anda sudah penuh"})
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = spec.Name
	}
	slugCandidate := strings.TrimSpace(req.Slug)
	if slugCandidate == "" && strings.HasPrefix(strings.TrimSpace(req.OpenPath), "/app/") {
		parts := strings.Split(strings.TrimPrefix(strings.TrimSpace(req.OpenPath), "/app/"), "/")
		if len(parts) > 0 && strings.TrimSpace(parts[0]) != "" {
			slugCandidate = parts[0]
		}
	}
	if slugCandidate == "" {
		slugCandidate = name
	}
	slug := s.uniqueAppSlug(actor.ID, slugCandidate)
	containerProject := fmt.Sprintf("reneo-app-%d-%s", actor.ID, slug)

	hostPort := req.HostPort
	if hostPort > 0 {
		if err := s.ensurePortsFree([]docker.HostPort{{Port: hostPort, Proto: "tcp"}}, portIgnore{composeName: containerProject}); err != nil {
			suggestedPort, _ := s.freePort(appCatalogPortMin, appCatalogPortMax, func(p int) bool { return p == hostPort })
			s.writePortErrorWithSuggestion(w, actor, err, suggestedPort)
			return
		}
	} else {
		preferred := spec.DefaultHostPort
		if preferred >= appCatalogPortMin && preferred <= appCatalogPortMax && s.ensurePortsFree([]docker.HostPort{{Port: preferred, Proto: "tcp"}}, portIgnore{}) == nil {
			hostPort = preferred
		} else {
			free, portErr := s.freePort(appCatalogPortMin, appCatalogPortMax, nil)
			if portErr != nil {
				s.writeError(w, http.StatusConflict, portErr)
				return
			}
			hostPort = free
		}
	}

	metaBytes, _ := json.Marshal(appConfigMeta{
		KeepPrefix: spec.KeepPrefix,
		NotesID:    spec.NotesID,
		NotesEN:    spec.NotesEN,
	})

	tagline := strings.TrimSpace(req.Tagline)
	if tagline == "" {
		tagline = spec.TaglineID
	}
	iconKey := strings.TrimSpace(req.IconKey)
	if iconKey == "" {
		iconKey = spec.IconKey
	}
	iconColor := strings.TrimSpace(req.IconColor)
	if iconColor == "" {
		iconColor = spec.IconColor
	}
	openPath := normalizeOpenPath(spec.OpenPath, slug, spec.ID)
	if strings.TrimSpace(req.OpenPath) != "" {
		openPath = normalizeOpenPath(req.OpenPath, slug, spec.ID)
	}
	useProxy := true
	if req.UseProxy != nil {
		useProxy = *req.UseProxy
	}
	targetURL := ""
	if !useProxy {
		targetURL = fmt.Sprintf("http://127.0.0.1:%d%s", hostPort, openPath)
	}

	created, err := s.database.CreateInstalledApp(&database.InstalledApp{
		UserID:        actor.ID,
		Slug:          slug,
		CatalogID:     spec.ID,
		Name:          name,
		Tagline:       tagline,
		Category:      spec.Category,
		IconKey:       iconKey,
		IconColor:     iconColor,
		Kind:          "docker",
		Image:         imageRef,
		ContainerName: containerProject,
		HostPort:      hostPort,
		ContainerPort: spec.ContainerPort,
		OpenPath:      openPath,
		TargetURL:     targetURL,
		UseProxy:      useProxy,
		ConfigJSON:    string(metaBytes),
	})
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}

	proxyPrefix := fmt.Sprintf("%s%d", appCatalogProxyPrefix, created.ID)
	envMap := make(map[string]string)
	for _, e := range spec.Env {
		if strings.TrimSpace(e.DefaultValue) != "" {
			envMap[e.Key] = e.DefaultValue
		}
	}
	if useProxy {
		for k, v := range spec.ProxyEnv {
			envMap[k] = strings.ReplaceAll(v, "{{PROXY_PREFIX}}", proxyPrefix)
		}
	}
	for k, v := range req.Env {
		if strings.TrimSpace(k) != "" {
			envMap[strings.TrimSpace(k)] = v
		}
	}

	if spec.ID == "reneo-crm" || spec.ID == "reneo-sidesa" || spec.ID == "reneo-resto" {
		dbName := "reneo-crm-db"
		switch spec.ID {
		case "reneo-sidesa":
			dbName = "reneo-sidesa-db"
		case "reneo-resto":
			dbName = "reneo-resto-db"
		}
		if v, ok := envMap["DATABASE_URL"]; !ok || strings.TrimSpace(v) == "" {
			pgURL, pgErr := s.ensureOfficialAppPostgres(actor, spec.ID, dbName)
			if pgErr != nil {
				_ = s.database.DeleteInstalledApp(created.ID)
				s.writeJSON(w, http.StatusInternalServerError, jsonResponse{"error": "gagal menyiapkan PostgreSQL bawaan Reneo: " + pgErr.Error()})
				return
			}
			envMap["DATABASE_URL"] = pgURL
		}
		if spec.ID == "reneo-crm" {
			if v, ok := envMap["REDIS_URL"]; !ok || strings.TrimSpace(v) == "" {
				redisURL, redisErr := s.ensureManagedDependencyDB(actor, "redis", "reneo-crm-redis")
				if redisErr != nil {
					_ = s.database.DeleteInstalledApp(created.ID)
					s.writeJSON(w, http.StatusInternalServerError, jsonResponse{"error": "gagal menyiapkan Redis bawaan Reneo: " + redisErr.Error()})
					return
				}
				envMap["REDIS_URL"] = redisURL
			}
		}
		if v, ok := envMap["RENEO_PANEL_URL"]; !ok || strings.TrimSpace(v) == "" {
			port := listenPort(s.cfg.BindAddr)
			if port == "" {
				port = "8000"
			}
			envMap["RENEO_PANEL_URL"] = "http://host.docker.internal:" + port
		}
		if appTok := s.signAppToken(actor.ID, spec.ID, created.ID); appTok != "" {
			envMap["RENEO_APP_TOKEN"] = appTok
		}
		if spec.ID == "reneo-crm" {
			envMap["CRM_ENFORCE_DOMAIN"] = "true"
			envMap["CRM_REQUIRE_RENEO_ENV"] = "true"
			if allowedCSV := s.mergeAllowedAppHostCSV(envMap["CRM_ALLOWED_DOMAINS"], actor.ID, spec.ID, created.ID, normalizeHost(r.Host)); allowedCSV != "" {
				envMap["CRM_ALLOWED_DOMAINS"] = allowedCSV
			}
		}
		userSession := strings.TrimSpace(actor.Username)
		if userSession == "" {
			userSession = "default"
		}
		if s, ok := envMap["WAHA_SESSION"]; !ok || strings.TrimSpace(s) == "" || strings.TrimSpace(s) == "default" {
			envMap["WAHA_SESSION"] = userSession
		}
		if b, ok := envMap["WAHA_BASE_URL"]; !ok || strings.TrimSpace(b) == "" {
			envMap["WAHA_BASE_URL"] = "http://reneo-waha:3000"
		}
		if spec.ID == "reneo-crm" {
			if u, ok := envMap["WEBHOOK_URL"]; !ok || strings.TrimSpace(u) == "" {
				envMap["WEBHOOK_URL"] = fmt.Sprintf("http://%s/api/waha/webhook", containerProject)
			}
		}
		if k, ok := envMap["WAHA_API_KEY"]; !ok || strings.TrimSpace(k) == "" {
			if s.notify != nil {
				_ = s.notify.EnableWaha()
				_, wahaKey, _, _, err := s.notify.WahaProxyTarget()
				if err == nil && wahaKey != "" {
					envMap["WAHA_API_KEY"] = wahaKey
				}
			}
		} else if s.notify != nil {
			_ = s.notify.EnableWaha()
		}
	}

	envVars := make([]docker.EnvVar, 0, len(envMap))
	for k, v := range envMap {
		envVars = append(envVars, docker.EnvVar{Key: k, Value: v})
	}

	volumes := make([]docker.VolumeBinding, 0, len(spec.Volumes))
	for _, vol := range spec.Volumes {
		volumes = append(volumes, docker.VolumeBinding{
			HostPath:      fmt.Sprintf("docker/%s/%s", containerProject, vol.HostSubdir),
			ContainerPath: vol.ContainerPath,
		})
	}

	deployNetwork := ""
	if spec.ID == "reneo-crm" || spec.ID == "reneo-sidesa" || spec.ID == "reneo-resto" {
		deployNetwork = "reneo-internal"
		_ = docker.EnsureContainerOnNetwork(deployNetwork, "reneo-waha")
	}

	_, deployErr := docker.DeployFromImage(owner, docker.DeployImageRequest{
		Name:  containerProject,
		Image: imageRef,
		Ports: []docker.PortBinding{{
			HostPort:      strconv.Itoa(hostPort),
			ContainerPort: strconv.Itoa(spec.ContainerPort),
			Protocol:      "tcp",
		}},
		Env:       envVars,
		Volumes:   volumes,
		Network:   deployNetwork,
		ForcePull: true,
	})
	if deployErr != nil {
		_ = s.database.DeleteInstalledApp(created.ID)
		s.writeError(w, http.StatusUnprocessableEntity, deployErr)
		return
	}

	ensureAppVolumePermissions(owner, containerProject)
	docker.InvalidateAll()
	waitForAppHTTPReady([]string{net.JoinHostPort("127.0.0.1", strconv.Itoa(hostPort))}, 2500*time.Millisecond)

	containers, _ := docker.ListContainers()
	scope := s.ownerScopeFor(actor)
	matched := matchContainerForApp(*created, containers, scope)
	localInfo := inspectLocalImageForApp(imageRef, matched)
	var containerLabels map[string]string
	if matched != nil {
		containerLabels = matched.Labels
	}
	installedMeta := parseAppConfigMeta(created.ConfigJSON)
	if localInfo.PrimaryDigest != "" {
		installedMeta.CurrentDigest = localInfo.PrimaryDigest
	}
	if rv := resolveVersionFromTagOrInfo(extractImageTag(imageRef), localInfo, containerLabels); rv != "" {
		installedMeta.ResolvedVersion = rv
	}
	if updatedMetaBytes, mErr := json.Marshal(installedMeta); mErr == nil {
		if saved, saveErr := s.database.UpdateInstalledApp(created.ID, map[string]any{"config_json": string(updatedMetaBytes)}); saveErr == nil && saved != nil {
			created = saved
		}
	}

	s.auditSensitiveAction(r, actor, "appcatalog.install", "ok", map[string]any{"catalogId": spec.ID, "image": imageRef, "name": name, "port": hostPort})
	view := s.buildInstalledAppView(*created, containers, scope)
	s.writeJSON(w, http.StatusCreated, jsonResponse{"ok": true, "app": view})
}

func (s *Server) installFromExistingContainer(w http.ResponseWriter, r *http.Request, actor *database.User, req installCatalogAppRequest) {
	cid := strings.TrimSpace(req.ContainerID)
	if cid == "" {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "container wajib dipilih"})
		return
	}
	if _, err := s.ensureContainerAccess(r, cid); err != nil {
		s.writeError(w, http.StatusForbidden, err)
		return
	}
	containers, err := docker.ListContainers()
	if err != nil {
		s.writeError(w, http.StatusBadGateway, err)
		return
	}

	var matched *docker.Container
	for i := range containers {
		if containers[i].ID == cid || strings.HasPrefix(containers[i].ID, cid) {
			matched = &containers[i]
			break
		}
	}
	if matched == nil {
		s.writeJSON(w, http.StatusNotFound, jsonResponse{"error": "container tidak ditemukan"})
		return
	}

	var selectedHostPort, selectedContainerPort int
	for _, p := range matched.Ports {
		if p.PublicPort > 0 && (req.HostPort == 0 || p.PublicPort == req.HostPort) {
			selectedHostPort = p.PublicPort
			selectedContainerPort = p.PrivatePort
			break
		}
	}
	if selectedHostPort <= 0 {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "container yang dipilih belum mem-publish port host yang bisa diakses"})
		return
	}

	containerName := ""
	if len(matched.Names) > 0 {
		containerName = strings.TrimPrefix(matched.Names[0], "/")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = containerName
	}
	if name == "" {
		name = matched.Image
	}

	iconKey := strings.TrimSpace(req.IconKey)
	if iconKey == "" {
		iconKey = "box"
	}
	iconColor := strings.TrimSpace(req.IconColor)
	if iconColor == "" {
		iconColor = "sky"
	}

	slugCandidate := strings.TrimSpace(req.Slug)
	if slugCandidate == "" {
		slugCandidate = name
	}
	slug := s.uniqueAppSlug(actor.ID, slugCandidate)

	localInfo := inspectLocalImageForApp(matched.Image, matched)
	initMetaBytes, _ := json.Marshal(appConfigMeta{
		CurrentDigest:   localInfo.PrimaryDigest,
		ResolvedVersion: resolveVersionFromTagOrInfo(extractImageTag(matched.Image), localInfo, matched.Labels),
	})

	created, err := s.database.CreateInstalledApp(&database.InstalledApp{
		UserID:        actor.ID,
		Slug:          slug,
		CatalogID:     "",
		Name:          name,
		Tagline:       strings.TrimSpace(req.Tagline),
		Category:      "custom",
		IconKey:       iconKey,
		IconColor:     iconColor,
		Kind:          "existing-container",
		Image:         matched.Image,
		ContainerName: containerName,
		HostPort:      selectedHostPort,
		ContainerPort: selectedContainerPort,
		OpenPath:      normalizeOpenPath(req.OpenPath, slug),
		TargetURL:     "",
		UseProxy:      true,
		ConfigJSON:    string(initMetaBytes),
	})
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}

	s.auditSensitiveAction(r, actor, "appcatalog.attach_container", "ok", map[string]any{"container": containerName, "port": selectedHostPort})
	view := s.buildInstalledAppView(*created, containers, s.ownerScopeFor(actor))
	s.writeJSON(w, http.StatusCreated, jsonResponse{"ok": true, "app": view})
}

func (s *Server) installFromCustomURL(w http.ResponseWriter, r *http.Request, actor *database.User, req installCatalogAppRequest) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "nama aplikasi wajib diisi"})
		return
	}
	useProxy := true
	if req.UseProxy != nil {
		useProxy = *req.UseProxy
	}
	validatedURL, err := validateTargetURLForRole(req.TargetURL, actor.Role, useProxy)
	if err != nil {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": err.Error()})
		return
	}

	iconKey := strings.TrimSpace(req.IconKey)
	if iconKey == "" {
		iconKey = "globe"
	}
	iconColor := strings.TrimSpace(req.IconColor)
	if iconColor == "" {
		iconColor = "blue"
	}

	slugCandidate := strings.TrimSpace(req.Slug)
	if slugCandidate == "" {
		slugCandidate = name
	}
	slug := s.uniqueAppSlug(actor.ID, slugCandidate)

	created, err := s.database.CreateInstalledApp(&database.InstalledApp{
		UserID:    actor.ID,
		Slug:      slug,
		CatalogID: "",
		Name:      name,
		Tagline:   strings.TrimSpace(req.Tagline),
		Category:  "custom",
		IconKey:   iconKey,
		IconColor: iconColor,
		Kind:      "custom-url",
		OpenPath:  "/",
		TargetURL: validatedURL,
		UseProxy:  useProxy,
	})
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}

	s.auditSensitiveAction(r, actor, "appcatalog.add_custom_url", "ok", map[string]any{"name": name})
	view := s.buildInstalledAppView(*created, nil, s.ownerScopeFor(actor))
	s.writeJSON(w, http.StatusCreated, jsonResponse{"ok": true, "app": view})
}

func (s *Server) loadOwnedInstalledApp(r *http.Request) (*database.User, *database.InstalledApp, int, error) {
	actor := s.currentUserRecord(r)
	if actor == nil {
		return nil, nil, http.StatusUnauthorized, errors.New("unauthorized")
	}
	if s.isDemoUser(actor) {
		return nil, nil, http.StatusForbidden, errors.New("demo account cannot access installed apps")
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return nil, nil, http.StatusBadRequest, errors.New("invalid app id")
	}
	app, err := s.database.GetInstalledApp(id)
	if err != nil {
		return nil, nil, http.StatusInternalServerError, err
	}
	if app == nil {
		return nil, nil, http.StatusNotFound, errors.New("aplikasi tidak ditemukan")
	}
	if app.UserID != actor.ID && !s.ownerScopeFor(actor).has(app.UserID) {
		return nil, nil, http.StatusForbidden, errors.New("forbidden: aplikasi bukan milik akun ini")
	}
	return actor, app, http.StatusOK, nil
}

func (s *Server) handleAppCatalogUpdate(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	actor, app, code, err := s.loadOwnedInstalledApp(r)
	if err != nil {
		s.writeError(w, code, err)
		return
	}
	var body struct {
		Name      *string `json:"name"`
		Slug      *string `json:"slug"`
		Tagline   *string `json:"tagline"`
		IconKey   *string `json:"iconKey"`
		IconColor *string `json:"iconColor"`
		OpenPath  *string `json:"openPath"`
		TargetURL *string `json:"targetUrl"`
		UseProxy  *bool   `json:"useProxy"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "invalid JSON payload"})
		return
	}

	patch := map[string]any{}
	if body.Name != nil {
		trimmed := strings.TrimSpace(*body.Name)
		if trimmed == "" {
			s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "nama aplikasi tidak boleh kosong"})
			return
		}
		patch["name"] = trimmed
	}
	if body.Slug != nil {
		candidate := sanitizeAppSlug(*body.Slug)
		if candidate == "" {
			candidate = sanitizeAppSlug(app.Name)
		}
		if candidate != "" && candidate != app.Slug {
			if existing, _ := s.database.GetInstalledAppBySlug(actor.ID, candidate); existing != nil && existing.ID != app.ID {
				s.writeJSON(w, http.StatusConflict, jsonResponse{"error": "path slug aplikasi ini sudah digunakan"})
				return
			}
			patch["slug"] = candidate
		}
	}
	if body.Tagline != nil {
		patch["tagline"] = strings.TrimSpace(*body.Tagline)
	}
	if body.IconKey != nil && strings.TrimSpace(*body.IconKey) != "" {
		patch["iconKey"] = strings.TrimSpace(*body.IconKey)
	}
	if body.IconColor != nil && strings.TrimSpace(*body.IconColor) != "" {
		patch["iconColor"] = strings.TrimSpace(*body.IconColor)
	}
	if body.OpenPath != nil {
		activeSlug := app.Slug
		if s, ok := patch["slug"].(string); ok && s != "" {
			activeSlug = s
		}
		patch["openPath"] = normalizeOpenPath(*body.OpenPath, activeSlug, app.CatalogID)
	}
	nextUseProxy := app.UseProxy
	if body.UseProxy != nil {
		nextUseProxy = *body.UseProxy
		patch["useProxy"] = nextUseProxy
	}
	if app.Kind == "custom-url" {
		rawURL := app.TargetURL
		if body.TargetURL != nil {
			rawURL = *body.TargetURL
		}
		if body.TargetURL != nil || body.UseProxy != nil {
			validURL, err := validateTargetURLForRole(rawURL, actor.Role, nextUseProxy)
			if err != nil {
				s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": err.Error()})
				return
			}
			patch["targetUrl"] = validURL
		}
	}

	updated, err := s.database.UpdateInstalledApp(app.ID, patch)
	if err != nil || updated == nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	containers, _ := docker.ListContainers()
	view := s.buildInstalledAppView(*updated, containers, s.ownerScopeFor(actor))
	s.writeJSON(w, http.StatusOK, jsonResponse{"ok": true, "app": view})
}

func (s *Server) handleAppCatalogAction(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	actor, app, code, err := s.loadOwnedInstalledApp(r)
	if err != nil {
		s.writeError(w, code, err)
		return
	}
	if app.Kind != "docker" && app.Kind != "existing-container" {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "aksi container hanya tersedia untuk aplikasi Docker"})
		return
	}
	var body struct {
		Action string `json:"action"` // start | stop | restart
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "invalid JSON payload"})
		return
	}
	containers, err := docker.ListContainers()
	if err != nil {
		s.writeError(w, http.StatusBadGateway, err)
		return
	}
	actionName := strings.ToLower(strings.TrimSpace(body.Action))
	if (actionName == "start" || actionName == "restart") && app.CatalogID != "" && s.database != nil && s.database.IsConnected() {
		if lic, licErr := s.database.GetAppLicense(app.UserID, app.CatalogID); licErr == nil && lic != nil && strings.EqualFold(lic.Status, "SUSPENDED") {
			s.writeJSON(w, http.StatusForbidden, jsonResponse{"error": "Lisensi aplikasi ini sedang disuspend. Aktifkan kembali lisensi sebelum menjalankan aplikasi."})
			return
		}
	}
	matched := matchContainerForApp(*app, containers, s.ownerScopeFor(actor))
	if matched == nil && (actionName == "start" || actionName == "restart") {
		_, matched = s.healAndResolveAppTargets(actor, app)
	}
	if matched == nil {
		s.writeJSON(w, http.StatusNotFound, jsonResponse{"error": "container aplikasi tidak ditemukan"})
		return
	}

	if owner, ownerErr := s.resolveDockerOwnerContext(actor, app.UserID); ownerErr == nil {
		ensureAppVolumePermissions(owner, app.ContainerName)
	}

	if (actionName == "start" || actionName == "restart") && (app.CatalogID == "reneo-crm" || app.CatalogID == "reneo-sidesa" || app.CatalogID == "reneo-resto") {
		switch app.CatalogID {
		case "reneo-sidesa":
			_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-sidesa-db")
		case "reneo-resto":
			_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-resto-db")
		default:
			_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-crm-db")
			_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-crm-redis")
		}
		_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-waha")
		_ = docker.EnsureContainerOnNetwork("reneo-internal", matched.ID)
	}

	switch actionName {
	case "start":
		err = docker.StartContainer(matched.ID)
	case "stop":
		err = docker.StopContainer(matched.ID)
	case "restart":
		err = docker.RestartContainer(matched.ID)
	default:
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "aksi tidak dikenal (gunakan start, stop, atau restart)"})
		return
	}
	if err != nil {
		s.writeError(w, http.StatusBadGateway, err)
		return
	}
	if (actionName == "start" || actionName == "restart") && app.HostPort > 0 {
		waitForAppHTTPReady([]string{net.JoinHostPort("127.0.0.1", strconv.Itoa(app.HostPort))}, 2000*time.Millisecond)
	}

	s.auditSensitiveAction(r, actor, "appcatalog.action", "ok", map[string]any{"appId": app.ID, "action": body.Action})
	nextContainers, _ := docker.ListContainers()
	view := s.buildInstalledAppView(*app, nextContainers, s.ownerScopeFor(actor))
	s.writeJSON(w, http.StatusOK, jsonResponse{"ok": true, "app": view})
}

var composeImageLineRe = regexp.MustCompile(`(?m)^([ \t]*image:[ \t]*)(?:["'][^"'\r\n]+["']|[^\s#\r\n]+)([ \t]*(?:#.*)?)$`)

func replaceComposeImageLine(composeYAML, newImage string) (string, bool) {
	replaced := false
	updated := composeImageLineRe.ReplaceAllStringFunc(composeYAML, func(line string) string {
		if replaced {
			return line
		}
		sub := composeImageLineRe.FindStringSubmatch(line)
		if len(sub) != 3 {
			return line
		}
		replaced = true
		return sub[1] + `"` + newImage + `"` + sub[2]
	})
	return updated, replaced
}

func filterNonDefaultEnvVars(env []docker.EnvVar) []docker.EnvVar {
	out := make([]docker.EnvVar, 0, len(env))
	for _, item := range env {
		switch item.Key {
		case "PATH", "HOME", "TERM", "HOSTNAME":
			continue
		}
		out = append(out, item)
	}
	return out
}

func (s *Server) handleAppCatalogUpgrade(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	actor, app, code, err := s.loadOwnedInstalledApp(r)
	if err != nil {
		s.writeError(w, code, err)
		return
	}
	if app.Kind != "docker" && app.Kind != "existing-container" {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "pembaruan container hanya tersedia untuk aplikasi Docker"})
		return
	}

	var body struct {
		Version string `json:"version"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "invalid JSON payload"})
		return
	}

	owner, err := s.resolveDockerOwnerContext(actor, app.UserID)
	if err != nil {
		s.writeJSON(w, http.StatusForbidden, jsonResponse{"error": err.Error()})
		return
	}
	if !auth.IsSuperAdmin(actor.Role) && owner.DiskQuotaMB > 0 && s.accountDiskUsed(actor) >= uint64(owner.DiskQuotaMB)<<20 {
		s.writeJSON(w, http.StatusForbidden, jsonResponse{"error": "kuota penyimpanan disk paket Anda sudah penuh"})
		return
	}

	prevImage := strings.TrimSpace(app.Image)
	specImage := ""
	if spec, ok := s.findCatalogAppByID(app.CatalogID); ok && strings.TrimSpace(spec.Image) != "" {
		specImage = strings.TrimSpace(spec.Image)
	}
	baseImage := prevImage
	if baseImage == "" {
		baseImage = specImage
	}
	if specImage != "" {
		repoFromSpec, _ := splitImageRepoTag(specImage)
		if repoFromSpec != "" && baseImage == "" {
			baseImage = specImage
		}
	}
	targetImage := baseImage
	if strings.TrimSpace(body.Version) != "" {
		versionBase := baseImage
		if specImage != "" {
			versionBase = specImage
		}
		resolved, verErr := resolveCatalogImage(versionBase, body.Version)
		if verErr != nil {
			s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": verErr.Error()})
			return
		}
		targetImage = resolved
	}
	if targetImage == "" {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "nama image aplikasi tidak ditemukan"})
		return
	}

	preContainers, _ := docker.ListContainers()
	scope := s.ownerScopeFor(actor)
	preMatched := matchContainerForApp(*app, preContainers, scope)
	prevInfo := inspectLocalImageForApp(prevImage, preMatched)
	prevDigest := prevInfo.PrimaryDigest
	var preLabels map[string]string
	if preMatched != nil {
		preLabels = preMatched.Labels
	}
	prevResolvedVer := resolveVersionFromTagOrInfo(extractImageTag(prevImage), prevInfo, preLabels)

	if err := docker.PullImage(targetImage, nil); err != nil {
		s.writeError(w, http.StatusBadGateway, err)
		return
	}

	if errStatus, deployErr := s.redeployAppWithImage(actor, owner, app, targetImage); deployErr != nil {
		s.writeError(w, errStatus, deployErr)
		return
	}

	nextContainers, _ := docker.ListContainers()
	nextMatched := matchContainerForApp(*app, nextContainers, scope)
	nextInfo := inspectLocalImageForApp(targetImage, nextMatched)
	nextDigest := nextInfo.PrimaryDigest
	var nextLabels map[string]string
	if nextMatched != nil {
		nextLabels = nextMatched.Labels
	}
	nextResolvedVer := resolveVersionFromTagOrInfo(extractImageTag(targetImage), nextInfo, nextLabels)

	if prevDigest != "" && nextDigest != "" && prevDigest != nextDigest {
		if inUse, _ := docker.IsImageInUse(prevDigest, ""); !inUse {
			_ = docker.RemoveImage(prevDigest)
		}
	}
	meta := parseAppConfigMeta(app.ConfigJSON)
	if prevImage != "" {
		meta.PreviousImage = prevImage
	}
	if prevDigest != "" {
		meta.PreviousDigest = prevDigest
	}
	if prevResolvedVer != "" {
		meta.PreviousVersion = prevResolvedVer
	}
	if nextDigest != "" {
		meta.CurrentDigest = nextDigest
	}
	meta.ResolvedVersion = nextResolvedVer
	metaBytes, _ := json.Marshal(meta)

	patch := map[string]any{"config_json": string(metaBytes)}
	if targetImage != app.Image {
		patch["image"] = targetImage
	}
	updatedApp := app
	if saved, saveErr := s.database.UpdateInstalledApp(app.ID, patch); saveErr == nil && saved != nil {
		updatedApp = saved
	}

	s.auditSensitiveAction(r, actor, "appcatalog.upgrade", "ok", map[string]any{
		"appId":       app.ID,
		"name":        app.Name,
		"prevImage":   app.Image,
		"nextImage":   targetImage,
		"prevDigest":  shortDigest(prevDigest),
		"nextDigest":  shortDigest(nextDigest),
		"nextVersion": nextResolvedVer,
	})
	view := s.buildInstalledAppView(*updatedApp, nextContainers, scope)
	s.writeJSON(w, http.StatusOK, jsonResponse{"ok": true, "app": view})
}

func (s *Server) redeployAppWithImage(actor *database.User, owner docker.OwnerContext, app *database.InstalledApp, targetImage string) (int, error) {
	composePath := filepath.Join(owner.DockerRootDir, app.ContainerName, "compose.yml")
	ensureAppVolumePermissions(owner, app.ContainerName)

	removeExistingContainers := func() (int, error) {
		existingContainers, _ := docker.ListContainers()
		if matched := matchContainerForApp(*app, existingContainers, s.ownerScopeFor(actor)); matched != nil {
			if delErr := docker.DeleteContainer(matched.ID, false, false); delErr != nil && !strings.Contains(strings.ToLower(delErr.Error()), "no such container") {
				return http.StatusConflict, fmt.Errorf("gagal menghentikan container lama %s: %w", matched.ID, delErr)
			}
			for _, rawName := range matched.Names {
				cleanName := strings.TrimPrefix(rawName, "/")
				if cleanName != "" && cleanName != app.ContainerName {
					_ = docker.DeleteContainer(cleanName, false, false)
				}
			}
		}
		if app.ContainerName != "" {
			_ = docker.DeleteContainer(app.ContainerName, false, false)
			_ = docker.DeleteContainer(app.ContainerName+"-"+app.ContainerName, false, false)
		}
		return 0, nil
	}

	if rawCompose, readErr := os.ReadFile(composePath); readErr == nil && len(rawCompose) > 0 {
		sanitized, _ := sanitizeExistingAppCompose(string(rawCompose), app.ContainerName, app.CatalogID)
		updatedCompose, ok := replaceComposeImageLine(sanitized, targetImage)
		if !ok {
			return http.StatusUnprocessableEntity, errors.New("gagal memperbarui baris image di compose.yml aplikasi")
		}
		if app.CatalogID == "reneo-crm" || app.CatalogID == "reneo-sidesa" || app.CatalogID == "reneo-resto" {
			switch app.CatalogID {
			case "reneo-sidesa":
				_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-sidesa-db")
			case "reneo-resto":
				_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-resto-db")
			default:
				_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-crm-db")
				_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-crm-redis")
			}
			_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-waha")
			if appTok := s.signAppToken(app.UserID, app.CatalogID, app.ID); appTok != "" {
				updatedCompose = upsertComposeEnvVar(updatedCompose, "RENEO_APP_TOKEN", appTok)
			}
			if app.CatalogID == "reneo-crm" {
				updatedCompose = upsertComposeEnvVar(updatedCompose, "CRM_ENFORCE_DOMAIN", "true")
				updatedCompose = upsertComposeEnvVar(updatedCompose, "CRM_REQUIRE_RENEO_ENV", "true")
				if allowedCSV := s.mergeAllowedAppHostCSV("", app.UserID, app.CatalogID, app.ID); allowedCSV != "" {
					updatedCompose = upsertComposeEnvVar(updatedCompose, "CRM_ALLOWED_DOMAINS", allowedCSV)
				}
			}
		}
		if valErr := docker.ValidateCompose(owner, app.ContainerName, updatedCompose); valErr != nil {
			return http.StatusUnprocessableEntity, valErr
		}
		if delCode, delErr := removeExistingContainers(); delErr != nil {
			return delCode, delErr
		}
		if _, deployErr := docker.DeployFromCompose(owner, docker.DeployComposeRequest{
			Name:        app.ContainerName,
			ComposeYAML: updatedCompose,
			ForcePull:   true,
		}); deployErr != nil {
			return http.StatusUnprocessableEntity, deployErr
		}
	} else {
		containers, listErr := docker.ListContainers()
		if listErr != nil {
			return http.StatusBadGateway, listErr
		}
		matched := matchContainerForApp(*app, containers, s.ownerScopeFor(actor))
		if matched == nil {
			return http.StatusNotFound, errors.New("container aplikasi dan compose.yml tidak ditemukan")
		}
		cfg, inspErr := docker.InspectContainerConfig(matched.ID)
		if inspErr != nil {
			return http.StatusBadGateway, inspErr
		}
		projectName := strings.TrimSpace(app.ContainerName)
		if projectName == "" {
			projectName = cfg.Name
		}
		if delErr := docker.DeleteContainer(matched.ID, false, false); delErr != nil {
			return http.StatusBadGateway, delErr
		}
		if delCode, delErr := removeExistingContainers(); delErr != nil {
			return delCode, delErr
		}
		nextEnv := filterNonDefaultEnvVars(cfg.Env)
		if app.CatalogID == "reneo-crm" || app.CatalogID == "reneo-sidesa" {
			if appTok := s.signAppToken(app.UserID, app.CatalogID, app.ID); appTok != "" {
				nextEnv = upsertSliceEnvVar(nextEnv, "RENEO_APP_TOKEN", appTok)
			}
			if app.CatalogID == "reneo-crm" {
				nextEnv = upsertSliceEnvVar(nextEnv, "CRM_ENFORCE_DOMAIN", "true")
				nextEnv = upsertSliceEnvVar(nextEnv, "CRM_REQUIRE_RENEO_ENV", "true")
				if allowedCSV := s.mergeAllowedAppHostCSV("", app.UserID, app.CatalogID, app.ID); allowedCSV != "" {
					nextEnv = upsertSliceEnvVar(nextEnv, "CRM_ALLOWED_DOMAINS", allowedCSV)
				}
			}
		}
		deployNet := cfg.Network
		if app.CatalogID == "reneo-crm" || app.CatalogID == "reneo-sidesa" || app.CatalogID == "reneo-resto" {
			deployNet = "reneo-internal"
			switch app.CatalogID {
			case "reneo-sidesa":
				_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-sidesa-db")
			case "reneo-resto":
				_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-resto-db")
			default:
				_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-crm-db")
				_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-crm-redis")
			}
			_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-waha")
		}
		if _, deployErr := docker.DeployFromImage(owner, docker.DeployImageRequest{
			Name:      projectName,
			Image:     targetImage,
			Network:   deployNet,
			Ports:     cfg.Ports,
			Env:       nextEnv,
			Volumes:   cfg.Volumes,
			ForcePull: true,
		}); deployErr != nil {
			return http.StatusUnprocessableEntity, deployErr
		}
	}

	ensureAppVolumePermissions(owner, app.ContainerName)
	docker.InvalidateAll()
	if app.CatalogID == "reneo-crm" || app.CatalogID == "reneo-sidesa" || app.CatalogID == "reneo-resto" {
		switch app.CatalogID {
		case "reneo-sidesa":
			_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-sidesa-db")
		case "reneo-resto":
			_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-resto-db")
		default:
			_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-crm-db")
			_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-crm-redis")
		}
		_ = docker.EnsureContainerOnNetwork("reneo-internal", "reneo-waha")
		if nextContainers, listErr := docker.ListContainers(); listErr == nil {
			if matched := matchContainerForApp(*app, nextContainers, s.ownerScopeFor(actor)); matched != nil {
				_ = docker.EnsureContainerOnNetwork("reneo-internal", matched.ID)
			}
		}
	}
	if app.HostPort > 0 {
		waitForAppHTTPReady([]string{net.JoinHostPort("127.0.0.1", strconv.Itoa(app.HostPort))}, 2500*time.Millisecond)
	}
	return http.StatusOK, nil
}

func (s *Server) handleAppCatalogRollback(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	actor, app, code, err := s.loadOwnedInstalledApp(r)
	if err != nil {
		s.writeError(w, code, err)
		return
	}
	if app.Kind != "docker" && app.Kind != "existing-container" {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "rollback hanya tersedia untuk aplikasi Docker"})
		return
	}
	owner, err := s.resolveDockerOwnerContext(actor, app.UserID)
	if err != nil {
		s.writeJSON(w, http.StatusForbidden, jsonResponse{"error": err.Error()})
		return
	}

	meta := parseAppConfigMeta(app.ConfigJSON)
	rollbackTarget := strings.TrimSpace(meta.PreviousDigest)
	if rollbackTarget == "" || !strings.Contains(rollbackTarget, "@sha256:") {
		rollbackTarget = strings.TrimSpace(meta.PreviousImage)
	}
	if rollbackTarget == "" {
		s.writeJSON(w, http.StatusBadRequest, jsonResponse{"error": "tidak ada versi/image sebelumnya untuk rollback"})
		return
	}

	currentImage := strings.TrimSpace(app.Image)
	preContainers, _ := docker.ListContainers()
	scope := s.ownerScopeFor(actor)
	preMatched := matchContainerForApp(*app, preContainers, scope)
	currentInfo := inspectLocalImageForApp(currentImage, preMatched)
	currentDigest := currentInfo.PrimaryDigest
	var preLabels map[string]string
	if preMatched != nil {
		preLabels = preMatched.Labels
	}
	currentResolvedVer := resolveVersionFromTagOrInfo(extractImageTag(currentImage), currentInfo, preLabels)

	if _, localID := inspectLocalImageDigest(rollbackTarget); localID == "" {
		if pullErr := docker.PullImage(rollbackTarget, nil); pullErr != nil {
			if meta.PreviousImage != "" && meta.PreviousImage != rollbackTarget {
				rollbackTarget = meta.PreviousImage
				if pullErr2 := docker.PullImage(rollbackTarget, nil); pullErr2 != nil {
					s.writeError(w, http.StatusBadGateway, pullErr2)
					return
				}
			} else {
				s.writeError(w, http.StatusBadGateway, pullErr)
				return
			}
		}
	}

	if errStatus, deployErr := s.redeployAppWithImage(actor, owner, app, rollbackTarget); deployErr != nil {
		s.writeError(w, errStatus, deployErr)
		return
	}

	nextContainers, _ := docker.ListContainers()
	nextMatched := matchContainerForApp(*app, nextContainers, scope)

	nextImageName := meta.PreviousImage
	if nextImageName == "" {
		nextImageName = rollbackTarget
	}
	nextInfo := inspectLocalImageForApp(nextImageName, nextMatched)
	if len(nextInfo.RepoDigests) == 0 && nextImageName != rollbackTarget {
		nextInfo = inspectLocalImageForApp(rollbackTarget, nextMatched)
	}
	var nextLabels map[string]string
	if nextMatched != nil {
		nextLabels = nextMatched.Labels
	}

	nextMeta := meta
	nextMeta.PreviousImage = currentImage
	nextMeta.PreviousDigest = currentDigest
	nextMeta.PreviousVersion = currentResolvedVer
	if nextInfo.PrimaryDigest != "" {
		nextMeta.CurrentDigest = nextInfo.PrimaryDigest
	} else {
		nextMeta.CurrentDigest = rollbackTarget
	}
	if rv := resolveVersionFromTagOrInfo(extractImageTag(nextImageName), nextInfo, nextLabels); rv != "" {
		nextMeta.ResolvedVersion = rv
	} else {
		nextMeta.ResolvedVersion = meta.PreviousVersion
	}
	metaBytes, _ := json.Marshal(nextMeta)

	updatedApp := app
	if saved, saveErr := s.database.UpdateInstalledApp(app.ID, map[string]any{
		"image":       nextImageName,
		"config_json": string(metaBytes),
	}); saveErr == nil && saved != nil {
		updatedApp = saved
	}

	s.auditSensitiveAction(r, actor, "appcatalog.rollback", "ok", map[string]any{
		"appId":       app.ID,
		"name":        app.Name,
		"fromImage":   currentImage,
		"targetImage": rollbackTarget,
		"nextVersion": nextMeta.ResolvedVersion,
	})
	view := s.buildInstalledAppView(*updatedApp, nextContainers, scope)
	s.writeJSON(w, http.StatusOK, jsonResponse{"ok": true, "app": view})
}

type appUpdateCheckEntry struct {
	HasUpdate         bool     `json:"hasUpdate"`
	CurrentVersion    string   `json:"currentVersion,omitempty"`
	ResolvedVersion   string   `json:"resolvedVersion,omitempty"`
	IsFloatingTag     bool     `json:"isFloatingTag,omitempty"`
	LatestVersion     string   `json:"latestVersion,omitempty"`
	AvailableVersions []string `json:"availableVersions,omitempty"`
	LocalDigest       string   `json:"localDigest,omitempty"`
	RemoteDigest      string   `json:"remoteDigest,omitempty"`
	TargetImage       string   `json:"targetImage"`
	Error             string   `json:"error,omitempty"`
}

type localImageInfo struct {
	RepoDigests   []string
	PrimaryDigest string
	ImageID       string
	TagImageID    string
	Labels        map[string]string
	ResolvedVer   string
}

type appUpdateEvalInput struct {
	InstalledImage            string
	CatalogSpecImage          string
	LocalDigests              []string
	ContainerImageID          string
	TagImageID                string
	ContainerLabels           map[string]string
	ImageLabels               map[string]string
	StoredMeta                appConfigMeta
	RemoteTags                []string
	RemoteInstalledDigests    []string
	RemoteInstalledErr        error
	RemoteLatestDigests       []string
	RemoteLatestErr           error
	MatchedReleaseTagByDigest string
}

func evaluateAppUpdateStatus(in appUpdateEvalInput) appUpdateCheckEntry {
	currentTag := extractImageTag(in.InstalledImage)
	isFloating := isFloatingImageTag(currentTag)
	latestVer := pickLatestReleaseTag(in.RemoteTags)

	repo, _ := splitImageRepoTag(strings.TrimSpace(in.InstalledImage))
	if repo == "" && strings.TrimSpace(in.CatalogSpecImage) != "" {
		repo, _ = splitImageRepoTag(strings.TrimSpace(in.CatalogSpecImage))
	}
	targetImg := strings.TrimSpace(in.InstalledImage)
	if latestVer != "" && repo != "" {
		targetImg = repo + ":" + latestVer
	} else if strings.TrimSpace(in.CatalogSpecImage) != "" {
		targetImg = strings.TrimSpace(in.CatalogSpecImage)
	}

	localDigests := make([]string, 0, len(in.LocalDigests)+1)
	for _, d := range in.LocalDigests {
		if n := normalizeDigest(d); n != "" {
			localDigests = append(localDigests, n)
		}
	}
	if len(localDigests) == 0 && strings.TrimSpace(in.StoredMeta.CurrentDigest) != "" {
		if n := normalizeDigest(in.StoredMeta.CurrentDigest); n != "" {
			localDigests = append(localDigests, n)
		}
	}
	localDigestDisplay := firstNonEmptyString(localDigests)
	if localDigestDisplay == "" {
		localDigestDisplay = strings.TrimSpace(in.ContainerImageID)
	}

	resolvedVer := ""
	if !isFloating && currentTag != "" {
		resolvedVer = normalizeVersionLabel(currentTag)
	} else if isFloating {
		if m := strings.TrimSpace(in.MatchedReleaseTagByDigest); m != "" && !isFloatingImageTag(m) {
			resolvedVer = normalizeVersionLabel(m)
		} else if latestVer != "" && digestsOverlap(localDigests, in.RemoteLatestDigests) {
			resolvedVer = normalizeVersionLabel(latestVer)
		} else if v := extractConcreteVersionFromLabels(in.ContainerLabels); v != "" {
			resolvedVer = v
		} else if v := extractConcreteVersionFromLabels(in.ImageLabels); v != "" {
			resolvedVer = v
		} else if isConcreteVersionTag(in.StoredMeta.ResolvedVersion) {
			resolvedVer = normalizeVersionLabel(in.StoredMeta.ResolvedVersion)
		}
	}

	remoteDigestDisplay := ""
	if latestVer != "" && len(in.RemoteLatestDigests) > 0 {
		remoteDigestDisplay = firstNonEmptyString(in.RemoteLatestDigests)
	} else if len(in.RemoteInstalledDigests) > 0 {
		remoteDigestDisplay = firstNonEmptyString(in.RemoteInstalledDigests)
	}

	entry := appUpdateCheckEntry{
		CurrentVersion:    currentTag,
		ResolvedVersion:   resolvedVer,
		IsFloatingTag:     isFloating,
		LatestVersion:     latestVer,
		AvailableVersions: in.RemoteTags,
		LocalDigest:       shortDigest(localDigestDisplay),
		RemoteDigest:      shortDigest(remoteDigestDisplay),
		TargetImage:       targetImg,
	}

	containerBehindTag := strings.TrimSpace(in.ContainerImageID) != "" &&
		strings.TrimSpace(in.TagImageID) != "" &&
		strings.TrimSpace(in.ContainerImageID) != strings.TrimSpace(in.TagImageID)

	if containerBehindTag {
		entry.HasUpdate = true
		return entry
	}

	if !isFloating {
		if latestVer != "" && currentTag != "" && compareVersionsDesc(latestVer, currentTag) {
			entry.HasUpdate = true
			return entry
		}
		// Only inspect remote digest for current pinned tag when no newer semver tag exists
		if len(localDigests) > 0 && len(in.RemoteInstalledDigests) > 0 && !digestsOverlap(localDigests, in.RemoteInstalledDigests) {
			entry.HasUpdate = true
			return entry
		}
		if latestVer == "" && in.RemoteInstalledErr != nil {
			entry.Error = in.RemoteInstalledErr.Error()
		}
		return entry
	}

	// Floating tag (e.g. :latest / :stable / :main)
	if latestVer != "" {
		if resolvedVer != "" && compareVersionsDesc(latestVer, resolvedVer) {
			entry.HasUpdate = true
			return entry
		}
		if len(in.RemoteLatestDigests) > 0 {
			if len(localDigests) == 0 || !digestsOverlap(localDigests, in.RemoteLatestDigests) {
				entry.HasUpdate = true
			}
			return entry
		}
		if len(in.RemoteInstalledDigests) > 0 {
			if len(localDigests) == 0 || !digestsOverlap(localDigests, in.RemoteInstalledDigests) {
				entry.HasUpdate = true
			}
			return entry
		}
		if resolvedVer == "" || !versionsEqual(resolvedVer, latestVer) {
			entry.HasUpdate = true
		}
		return entry
	}

	// Rolling-only repository (no concrete semver release tags available)
	if len(in.RemoteInstalledDigests) > 0 {
		if len(localDigests) > 0 && !digestsOverlap(localDigests, in.RemoteInstalledDigests) {
			entry.HasUpdate = true
		}
	} else if in.RemoteInstalledErr != nil {
		entry.Error = in.RemoteInstalledErr.Error()
	}
	return entry
}

func (s *Server) handleAppCatalogCheckUpdates(w http.ResponseWriter, r *http.Request) {
	actor := s.currentUserRecord(r)
	if actor == nil {
		s.writeJSON(w, http.StatusUnauthorized, jsonResponse{"error": "unauthorized"})
		return
	}
	apps, err := s.database.ListInstalledApps(actor.ID)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}

	bypassCache := r.URL.Query().Get("refresh") == "1" || strings.EqualFold(r.URL.Query().Get("refresh"), "true")
	containers, _ := docker.ListContainers()
	scope := s.ownerScopeFor(actor)

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	results := make(map[int64]appUpdateCheckEntry)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, app := range apps {
		if app.Kind != "docker" && app.Kind != "existing-container" {
			continue
		}
		installedImg := strings.TrimSpace(app.Image)
		specImage := installedImg
		var specVersions []string
		if spec, ok := s.findCatalogAppByID(app.CatalogID); ok {
			if strings.TrimSpace(spec.Image) != "" {
				specImage = strings.TrimSpace(spec.Image)
			}
			specVersions = spec.Versions
		}
		if installedImg == "" && specImage == "" {
			continue
		}
		if installedImg == "" {
			installedImg = specImage
		}
		matched := matchContainerForApp(app, containers, scope)

		wg.Add(1)
		go func(installedApp database.InstalledApp, curImg, catImg string, fallbackTags []string, cont *docker.Container) {
			defer wg.Done()
			localInfo := inspectLocalImageForApp(curImg, cont)
			meta := parseAppConfigMeta(installedApp.ConfigJSON)

			tagLookupImg := curImg
			if tagLookupImg == "" {
				tagLookupImg = catImg
			}
			dynTags, _ := s.fetchRemoteImageTags(ctx, tagLookupImg, bypassCache)
			mergedTags := mergeOrderedImageTags(dynTags, fallbackTags)
			latestVer := pickLatestReleaseTag(mergedTags)

			var (
				remoteInstalledDigests []string
				remInstalledErr        error
				remoteLatestDigests    []string
				remLatestErr           error
			)

			var fetchWg sync.WaitGroup
			fetchWg.Add(1)
			go func() {
				defer fetchWg.Done()
				remoteInstalledDigests, remInstalledErr = fetchRemoteImageDigests(ctx, curImg)
			}()

			currentTag := extractImageTag(curImg)
			isFloating := isFloatingImageTag(currentTag)
			repo, _ := splitImageRepoTag(curImg)
			if repo == "" {
				repo, _ = splitImageRepoTag(catImg)
			}
			if latestVer != "" && repo != "" && (isFloating || !versionsEqual(currentTag, latestVer)) {
				fetchWg.Add(1)
				go func(targetVer string) {
					defer fetchWg.Done()
					remoteLatestDigests, remLatestErr = fetchRemoteImageDigests(ctx, repo+":"+targetVer)
				}(latestVer)
			} else if latestVer != "" && versionsEqual(currentTag, latestVer) {
				// Pinned to latestVer already: remoteLatestDigests == remoteInstalledDigests
			}
			fetchWg.Wait()

			if latestVer != "" && versionsEqual(currentTag, latestVer) && len(remoteLatestDigests) == 0 {
				remoteLatestDigests = remoteInstalledDigests
				remLatestErr = remInstalledErr
			}

			var contLabels map[string]string
			var contImgID string
			if cont != nil {
				contLabels = cont.Labels
				contImgID = cont.ImageID
			}

			matchedByDigest := ""
			if isFloating && len(localInfo.RepoDigests) > 0 && repo != "" {
				if latestVer != "" && digestsOverlap(localInfo.RepoDigests, remoteLatestDigests) {
					matchedByDigest = latestVer
				} else if extractConcreteVersionFromLabels(contLabels) == "" && extractConcreteVersionFromLabels(localInfo.Labels) == "" {
					matchedByDigest = findMatchingReleaseTagByDigest(ctx, repo, mergedTags, latestVer, localInfo.RepoDigests)
				}
			}

			entry := evaluateAppUpdateStatus(appUpdateEvalInput{
				InstalledImage:            curImg,
				CatalogSpecImage:          catImg,
				LocalDigests:              localInfo.RepoDigests,
				ContainerImageID:          contImgID,
				TagImageID:                localInfo.TagImageID,
				ContainerLabels:           contLabels,
				ImageLabels:               localInfo.Labels,
				StoredMeta:                meta,
				RemoteTags:                mergedTags,
				RemoteInstalledDigests:    remoteInstalledDigests,
				RemoteInstalledErr:        remInstalledErr,
				RemoteLatestDigests:       remoteLatestDigests,
				RemoteLatestErr:           remLatestErr,
				MatchedReleaseTagByDigest: matchedByDigest,
			})

			mu.Lock()
			results[installedApp.ID] = entry
			mu.Unlock()
		}(app, installedImg, specImage, specVersions, matched)
	}
	wg.Wait()

	s.writeJSON(w, http.StatusOK, jsonResponse{"updates": results})
}

func extractImageTag(imageRef string) string {
	ref := strings.TrimSpace(imageRef)
	if ref == "" {
		return ""
	}
	if idx := strings.Index(ref, "@"); idx != -1 {
		ref = ref[:idx]
	}
	lastSlash := strings.LastIndex(ref, "/")
	lastColon := strings.LastIndex(ref, ":")
	if lastColon > lastSlash {
		return ref[lastColon+1:]
	}
	return "latest"
}

func shortDigest(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if idx := strings.Index(s, "@"); idx != -1 {
		s = s[idx+1:]
	}
	if strings.HasPrefix(s, "sha256:") && len(s) > 19 {
		return s[:19]
	}
	if len(s) > 16 {
		return s[:16]
	}
	return s
}

func inspectLocalImageRaw(imageRef string) localImageInfo {
	ref := strings.TrimSpace(imageRef)
	if ref == "" {
		return localImageInfo{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "docker", "image", "inspect", "--format", "{{json .RepoDigests}}|{{.Id}}|{{json .Config.Labels}}", ref).Output()
	if err != nil {
		return localImageInfo{}
	}
	parts := strings.SplitN(strings.TrimSpace(string(out)), "|", 3)
	var info localImageInfo
	if len(parts) >= 2 {
		info.ImageID = strings.TrimSpace(parts[1])
	}
	var digests []string
	if len(parts) >= 1 && json.Unmarshal([]byte(parts[0]), &digests) == nil {
		for _, d := range digests {
			if trimmed := strings.TrimSpace(d); trimmed != "" {
				info.RepoDigests = append(info.RepoDigests, trimmed)
			}
		}
	}
	if len(info.RepoDigests) > 0 {
		info.PrimaryDigest = info.RepoDigests[0]
	}
	if len(parts) >= 3 {
		var lbls map[string]string
		if json.Unmarshal([]byte(parts[2]), &lbls) == nil {
			info.Labels = lbls
		}
	}
	return info
}

func inspectLocalImageForApp(imageRef string, matched *docker.Container) localImageInfo {
	info := inspectLocalImageRaw(imageRef)
	tagImageID := info.ImageID

	if matched != nil && strings.TrimSpace(matched.ImageID) != "" {
		if info.ImageID == "" || strings.TrimSpace(matched.ImageID) != info.ImageID {
			contInfo := inspectLocalImageRaw(strings.TrimSpace(matched.ImageID))
			if contInfo.ImageID != "" {
				info = contInfo
			}
		}
		if len(matched.Labels) > 0 {
			if info.Labels == nil {
				info.Labels = make(map[string]string, len(matched.Labels))
			}
			for k, v := range matched.Labels {
				if strings.TrimSpace(v) != "" && info.Labels[k] == "" {
					info.Labels[k] = v
				}
			}
		}
	}
	info.TagImageID = tagImageID
	if info.PrimaryDigest == "" && len(info.RepoDigests) > 0 {
		info.PrimaryDigest = info.RepoDigests[0]
	}
	var matchedLabels map[string]string
	if matched != nil {
		matchedLabels = matched.Labels
	}
	info.ResolvedVer = resolveVersionFromTagOrInfo(extractImageTag(imageRef), info, matchedLabels)
	return info
}

func inspectLocalImageDigest(imageRef string) (repoDigest string, imageID string) {
	info := inspectLocalImageRaw(imageRef)
	return info.PrimaryDigest, info.ImageID
}

func parseOCIRef(imageRef string) (registry, repo, tag string) {
	ref := strings.TrimSpace(imageRef)
	if idx := strings.Index(ref, "@"); idx != -1 {
		ref = ref[:idx]
	}
	tag = "latest"
	lastSlash := strings.LastIndex(ref, "/")
	lastColon := strings.LastIndex(ref, ":")
	if lastColon > lastSlash {
		tag = ref[lastColon+1:]
		ref = ref[:lastColon]
	}
	parts := strings.SplitN(ref, "/", 2)
	if len(parts) == 2 && (strings.Contains(parts[0], ".") || strings.Contains(parts[0], ":") || parts[0] == "localhost") {
		registry = parts[0]
		repo = parts[1]
	} else {
		registry = "registry-1.docker.io"
		if !strings.Contains(ref, "/") {
			repo = "library/" + ref
		} else {
			repo = ref
		}
	}
	return registry, repo, tag
}

func fetchRemoteImageDigests(ctx context.Context, imageRef string) ([]string, error) {
	registry, repo, tag := parseOCIRef(imageRef)
	if repo == "" {
		return nil, errors.New("empty image repo")
	}
	client := &http.Client{Timeout: 6 * time.Second}
	manifestURL := fmt.Sprintf("https://%s/v2/%s/manifests/%s", registry, repo, tag)
	accept := "application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json"

	doGet := func(token string) (*http.Response, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, manifestURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", accept)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		return client.Do(req)
	}

	resp, err := doGet("")
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		authHeader := resp.Header.Get("Www-Authenticate")
		resp.Body.Close()
		token, tokErr := fetchOCIBearerToken(ctx, client, authHeader, registry, repo)
		if tokErr != nil {
			return nil, tokErr
		}
		resp, err = doGet(token)
		if err != nil {
			return nil, err
		}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("registry HTTP %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	var digests []string
	seen := make(map[string]bool)
	addDigest := func(raw string) {
		if d := normalizeDigest(raw); d != "" && !seen[d] {
			seen[d] = true
			digests = append(digests, d)
		}
	}

	topDigest := strings.TrimSpace(resp.Header.Get("Docker-Content-Digest"))
	if topDigest == "" {
		topDigest = strings.Trim(strings.TrimSpace(resp.Header.Get("ETag")), `"`)
	}
	if topDigest == "" && len(body) > 0 {
		sum := sha256.Sum256(body)
		topDigest = "sha256:" + hex.EncodeToString(sum[:])
	}
	addDigest(topDigest)

	// Extract matching platform manifest digest from multi-arch OCI index / manifest list
	var indexPayload struct {
		Manifests []struct {
			Digest   string `json:"digest"`
			Platform struct {
				Architecture string `json:"architecture"`
				OS           string `json:"os"`
			} `json:"platform"`
		} `json:"manifests"`
	}
	if len(body) > 0 && json.Unmarshal(body, &indexPayload) == nil && len(indexPayload.Manifests) > 0 {
		hostArch := runtime.GOARCH
		for _, m := range indexPayload.Manifests {
			osName := strings.ToLower(strings.TrimSpace(m.Platform.OS))
			arch := strings.ToLower(strings.TrimSpace(m.Platform.Architecture))
			if osName == "linux" && (arch == hostArch || (hostArch == "" && (arch == "amd64" || arch == "arm64"))) {
				addDigest(m.Digest)
			}
		}
	}
	return digests, nil
}

func fetchOCIBearerToken(ctx context.Context, client *http.Client, wwwAuth, registry, repo string) (string, error) {
	var realm, service, scope string
	if strings.HasPrefix(strings.ToLower(wwwAuth), "bearer ") {
		for _, part := range strings.Split(wwwAuth[7:], ",") {
			kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
			if len(kv) != 2 {
				continue
			}
			val := strings.Trim(kv[1], `"`)
			switch strings.ToLower(kv[0]) {
			case "realm":
				realm = val
			case "service":
				service = val
			case "scope":
				scope = val
			}
		}
	}
	if realm == "" {
		if registry == "ghcr.io" {
			realm = "https://ghcr.io/token"
			scope = fmt.Sprintf("repository:%s:pull", repo)
		} else {
			realm = "https://auth.docker.io/token"
			service = "registry.docker.io"
			scope = fmt.Sprintf("repository:%s:pull", repo)
		}
	}
	u, err := url.Parse(realm)
	if err != nil {
		return "", err
	}
	q := u.Query()
	if service != "" {
		q.Set("service", service)
	}
	if scope != "" {
		q.Set("scope", scope)
	}
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token HTTP %d", resp.StatusCode)
	}
	var payload struct {
		Token       string `json:"token"`
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", err
	}
	if payload.Token != "" {
		return payload.Token, nil
	}
	return payload.AccessToken, nil
}

var (
	remoteTagsCache        = make(map[string]cachedTagsEntry)
	remoteTagsCacheMu      sync.RWMutex
	remoteTagsWarmupMu     sync.Mutex
	remoteTagsWarmupActive bool
)

const (
	remoteTagsPositiveTTL = 5 * time.Minute
	remoteTagsNegativeTTL = 2 * time.Minute
)

type cachedTagsEntry struct {
	tags      []string
	fetchedAt time.Time
	negative  bool
}

func parseSemverNumbers(v string) []int {
	v = strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(v), "v"), "V")
	if idx := strings.IndexAny(v, "-+"); idx >= 0 {
		v = v[:idx]
	}
	if v == "" {
		return nil
	}
	parts := strings.Split(v, ".")
	nums := make([]int, 0, len(parts))
	for _, p := range parts {
		if p == "" {
			return nil
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return nil
		}
		nums = append(nums, n)
	}
	// Avoid treating un-dotted YYYYMMDD build timestamps/PR numbers as higher than dotted semver
	if len(nums) == 1 && nums[0] >= 10000 {
		return nil
	}
	return nums
}

func hasVersionSuffix(v string) bool {
	trimmed := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(v), "v"), "V")
	return strings.ContainsAny(trimmed, "-+")
}

func compareVersionsDesc(a, b string) bool {
	if a == b {
		return false
	}
	numsA := parseSemverNumbers(a)
	numsB := parseSemverNumbers(b)
	if numsA != nil && numsB != nil {
		maxLen := len(numsA)
		if len(numsB) > maxLen {
			maxLen = len(numsB)
		}
		for i := 0; i < maxLen; i++ {
			valA := 0
			if i < len(numsA) {
				valA = numsA[i]
			}
			valB := 0
			if i < len(numsB) {
				valB = numsB[i]
			}
			if valA != valB {
				return valA > valB
			}
		}
		// Canonical release tags (e.g. 1.6.39) rank higher than suffixed variants (e.g. 1.6.39-rc.1, 2-slim)
		sufA := hasVersionSuffix(a)
		sufB := hasVersionSuffix(b)
		if sufA != sufB {
			return !sufA
		}
		return a > b
	}
	if numsA != nil {
		return true
	}
	if numsB != nil {
		return false
	}
	return a > b
}

func isFloatingImageTag(tag string) bool {
	switch strings.ToLower(strings.TrimSpace(tag)) {
	case "", "latest", "stable", "main", "master", "edge", "nightly", "dev", "rolling", "next", "canary":
		return true
	}
	return false
}

func isNonReleaseImageTag(tag string) bool {
	t := strings.TrimSpace(tag)
	if t == "" {
		return true
	}
	lower := strings.ToLower(t)
	if strings.HasPrefix(lower, "sha-") || strings.HasPrefix(lower, "sha256-") {
		return true
	}
	for _, suf := range []string{".sig", ".att", ".sbom", ".pem", ".crt"} {
		if strings.HasSuffix(lower, suf) {
			return true
		}
	}
	return false
}

func hasPrereleaseSuffix(tag string) bool {
	lower := strings.ToLower(strings.TrimSpace(tag))
	for _, token := range []string{"-alpha", "-beta", "-rc", "-dev", "-canary", "-nightly", "-snapshot", "-pre"} {
		if strings.Contains(lower, token) {
			return true
		}
	}
	return false
}

func hasArchSuffix(tag string) bool {
	lower := strings.ToLower(strings.TrimSpace(tag))
	for _, suf := range []string{"-amd64", "-arm64", "-armv7", "-arm", "-386", "-ppc64le", "-s390x", "-linux-amd64", "-linux-arm64"} {
		if strings.HasSuffix(lower, suf) {
			return true
		}
	}
	return false
}

func isConcreteVersionTag(raw string) bool {
	t := strings.TrimSpace(raw)
	if t == "" || isFloatingImageTag(t) || isNonReleaseImageTag(t) {
		return false
	}
	return parseSemverNumbers(t) != nil
}

func normalizeVersionLabel(raw string) string {
	t := strings.TrimSpace(raw)
	if t == "" {
		return ""
	}
	if (strings.HasPrefix(t, "v") || strings.HasPrefix(t, "V")) && len(t) > 1 && t[1] >= '0' && t[1] <= '9' {
		return t[1:]
	}
	return t
}

func versionsEqual(a, b string) bool {
	na := normalizeVersionLabel(a)
	nb := normalizeVersionLabel(b)
	return na != "" && na == nb
}

func pickLatestReleaseTag(tags []string) string {
	fallback := ""
	for _, raw := range tags {
		t := strings.TrimSpace(raw)
		if !isConcreteVersionTag(t) || hasArchSuffix(t) {
			continue
		}
		if hasPrereleaseSuffix(t) {
			if fallback == "" {
				fallback = t
			}
			continue
		}
		return t
	}
	return fallback
}

func pickPreferredReleaseTag(tags []string) string {
	for _, raw := range tags {
		t := strings.TrimSpace(raw)
		if !isConcreteVersionTag(t) || hasArchSuffix(t) || hasPrereleaseSuffix(t) {
			continue
		}
		// Require dotted semver (e.g. 1.6.39 or 1.23) for automatic default tag selection
		if strings.Contains(t, ".") {
			return t
		}
	}
	return ""
}

func mergeOrderedImageTags(primaryTags, fallbackTags []string) []string {
	seen := make(map[string]bool)
	var all []string
	add := func(t string) {
		t = strings.TrimSpace(t)
		if t == "" || isNonReleaseImageTag(t) || seen[t] {
			return
		}
		seen[t] = true
		all = append(all, t)
	}
	for _, t := range primaryTags {
		add(t)
	}
	for _, t := range fallbackTags {
		add(t)
	}
	return orderImageTags(all)
}

func orderImageTags(tags []string) []string {
	var releaseTags []string
	var otherTags []string
	var floatingTags []string
	seen := make(map[string]bool)
	hasLatest := false

	for _, raw := range tags {
		t := strings.TrimSpace(raw)
		if t == "" || isNonReleaseImageTag(t) || seen[t] {
			continue
		}
		seen[t] = true
		if t == "latest" {
			hasLatest = true
			continue
		}
		if isFloatingImageTag(t) {
			floatingTags = append(floatingTags, t)
		} else if parseSemverNumbers(t) != nil {
			releaseTags = append(releaseTags, t)
		} else {
			otherTags = append(otherTags, t)
		}
	}

	sort.Slice(releaseTags, func(i, j int) bool {
		return compareVersionsDesc(releaseTags[i], releaseTags[j])
	})

	result := make([]string, 0, len(releaseTags)+len(otherTags)+len(floatingTags)+1)
	result = append(result, releaseTags...)
	result = append(result, otherTags...)
	if hasLatest {
		result = append(result, "latest")
	}
	result = append(result, floatingTags...)
	return result
}

func normalizeDigest(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if idx := strings.Index(s, "@"); idx != -1 {
		s = s[idx+1:]
	}
	return strings.TrimSpace(s)
}

func digestsOverlap(a, b []string) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	set := make(map[string]bool, len(b))
	for _, d := range b {
		if n := normalizeDigest(d); n != "" {
			set[n] = true
		}
	}
	for _, d := range a {
		if n := normalizeDigest(d); n != "" && set[n] {
			return true
		}
	}
	return false
}

func firstNonEmptyString(items []string) string {
	for _, s := range items {
		if trimmed := strings.TrimSpace(s); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func extractConcreteVersionFromLabels(labels map[string]string) string {
	if len(labels) == 0 {
		return ""
	}
	for _, key := range []string{"org.opencontainers.image.version", "org.label-schema.version", "version"} {
		val := strings.TrimSpace(labels[key])
		if val == "" || isFloatingImageTag(val) {
			continue
		}
		if isConcreteVersionTag(val) {
			return normalizeVersionLabel(val)
		}
	}
	return ""
}

func resolveInstalledVersion(tag, storedResolved string, labels map[string]string) string {
	if !isFloatingImageTag(tag) && strings.TrimSpace(tag) != "" {
		return normalizeVersionLabel(tag)
	}
	if v := extractConcreteVersionFromLabels(labels); v != "" {
		return v
	}
	if isConcreteVersionTag(storedResolved) {
		return normalizeVersionLabel(storedResolved)
	}
	return ""
}

func resolveVersionFromTagOrInfo(tag string, info localImageInfo, containerLabels map[string]string) string {
	if !isFloatingImageTag(tag) && strings.TrimSpace(tag) != "" {
		return normalizeVersionLabel(tag)
	}
	if v := extractConcreteVersionFromLabels(containerLabels); v != "" {
		return v
	}
	if v := extractConcreteVersionFromLabels(info.Labels); v != "" {
		return v
	}
	return ""
}

func findMatchingReleaseTagByDigest(ctx context.Context, repo string, orderedTags []string, skipTag string, localDigests []string) string {
	if repo == "" || len(localDigests) == 0 || len(orderedTags) == 0 {
		return ""
	}
	const maxCandidates = 5
	candidates := make([]string, 0, maxCandidates)
	for _, raw := range orderedTags {
		t := strings.TrimSpace(raw)
		if t == "" || t == skipTag || !isConcreteVersionTag(t) || hasArchSuffix(t) || hasPrereleaseSuffix(t) {
			continue
		}
		candidates = append(candidates, t)
		if len(candidates) >= maxCandidates {
			break
		}
	}
	if len(candidates) == 0 {
		return ""
	}

	probeCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	matched := make([]string, len(candidates))
	var wg sync.WaitGroup
	for i, tag := range candidates {
		wg.Add(1)
		go func(idx int, verTag string) {
			defer wg.Done()
			digs, err := fetchRemoteImageDigests(probeCtx, repo+":"+verTag)
			if err == nil && digestsOverlap(localDigests, digs) {
				matched[idx] = verTag
			}
		}(i, tag)
	}
	wg.Wait()

	for _, tag := range matched {
		if tag != "" {
			return tag
		}
	}
	return ""
}

func parseNextRegistryLink(linkHeader, registry string) string {
	for _, segment := range strings.Split(linkHeader, ",") {
		parts := strings.Split(segment, ";")
		if len(parts) < 2 {
			continue
		}
		isNext := false
		for _, p := range parts[1:] {
			if strings.Contains(strings.ToLower(p), `rel="next"`) || strings.Contains(strings.ToLower(p), "rel=next") {
				isNext = true
				break
			}
		}
		if !isNext {
			continue
		}
		rawURL := strings.TrimSpace(parts[0])
		rawURL = strings.TrimPrefix(rawURL, "<")
		rawURL = strings.TrimSuffix(rawURL, ">")
		if rawURL == "" {
			continue
		}
		if strings.HasPrefix(rawURL, "/") {
			return fmt.Sprintf("https://%s%s", registry, rawURL)
		}
		if strings.HasPrefix(rawURL, "http://") || strings.HasPrefix(rawURL, "https://") {
			return rawURL
		}
	}
	return ""
}

func isRemoteCatalogImage(imageRef string) bool {
	return strings.HasPrefix(imageRef, "ghcr.io/") || strings.Contains(imageRef, "/")
}

func (s *Server) applyCachedCatalogTagsAndWarmup(catalog []CatalogApp) {
	var toWarm []string
	now := time.Now()
	remoteTagsCacheMu.RLock()
	for i := range catalog {
		if !isRemoteCatalogImage(catalog[i].Image) {
			continue
		}
		registry, repo, _ := parseOCIRef(catalog[i].Image)
		if repo == "" {
			continue
		}
		cacheKey := registry + "/" + repo
		cached, ok := remoteTagsCache[cacheKey]
		if ok && len(cached.tags) > 0 {
			catalog[i].Versions = mergeOrderedImageTags(cached.tags, catalog[i].Versions)
		}
		ttl := remoteTagsPositiveTTL
		if ok && cached.negative {
			ttl = remoteTagsNegativeTTL
		}
		if !ok || now.Sub(cached.fetchedAt) >= ttl {
			toWarm = append(toWarm, catalog[i].Image)
		}
	}
	remoteTagsCacheMu.RUnlock()

	if len(toWarm) > 0 {
		s.triggerCatalogTagsWarmup(toWarm)
	}
}

func (s *Server) triggerCatalogTagsWarmup(images []string) {
	if len(images) == 0 {
		return
	}
	remoteTagsWarmupMu.Lock()
	if remoteTagsWarmupActive {
		remoteTagsWarmupMu.Unlock()
		return
	}
	remoteTagsWarmupActive = true
	remoteTagsWarmupMu.Unlock()

	unique := make([]string, 0, len(images))
	seen := make(map[string]struct{}, len(images))
	for _, img := range images {
		if _, ok := seen[img]; !ok {
			seen[img] = struct{}{}
			unique = append(unique, img)
		}
	}

	go func() {
		defer func() {
			remoteTagsWarmupMu.Lock()
			remoteTagsWarmupActive = false
			remoteTagsWarmupMu.Unlock()
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		s.fetchRemoteImageTagsBatch(ctx, unique, false)
	}()
}

func (s *Server) refreshCatalogTagsConcurrent(ctx context.Context, catalog []CatalogApp) {
	images := make([]string, 0, len(catalog))
	for i := range catalog {
		if isRemoteCatalogImage(catalog[i].Image) {
			images = append(images, catalog[i].Image)
		}
	}
	if len(images) == 0 {
		return
	}
	results := s.fetchRemoteImageTagsBatch(ctx, images, true)
	for i := range catalog {
		if tags := results[catalog[i].Image]; len(tags) > 0 {
			catalog[i].Versions = mergeOrderedImageTags(tags, catalog[i].Versions)
		}
	}
}

func (s *Server) fetchRemoteImageTagsBatch(ctx context.Context, images []string, bypassCache bool) map[string][]string {
	out := make(map[string][]string, len(images))
	var outMu sync.Mutex
	const maxWorkers = 6
	sem := make(chan struct{}, maxWorkers)
	var wg sync.WaitGroup

	for _, img := range images {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		go func(imageRef string) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}
			perCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
			defer cancel()
			if tags, err := s.fetchRemoteImageTags(perCtx, imageRef, bypassCache); err == nil && len(tags) > 0 {
				outMu.Lock()
				out[imageRef] = tags
				outMu.Unlock()
			}
		}(img)
	}
	wg.Wait()
	return out
}

func (s *Server) fetchRemoteImageTags(ctx context.Context, imageRef string, bypassCache bool) ([]string, error) {
	registry, repo, _ := parseOCIRef(imageRef)
	if repo == "" {
		return nil, errors.New("empty repo")
	}

	cacheKey := registry + "/" + repo
	if !bypassCache {
		remoteTagsCacheMu.RLock()
		cached, ok := remoteTagsCache[cacheKey]
		remoteTagsCacheMu.RUnlock()
		if ok {
			if cached.negative && time.Since(cached.fetchedAt) < remoteTagsNegativeTTL {
				return nil, errors.New("registry tags temporarily unavailable")
			}
			if !cached.negative && time.Since(cached.fetchedAt) < remoteTagsPositiveTTL && len(cached.tags) > 0 {
				cp := make([]string, len(cached.tags))
				copy(cp, cached.tags)
				return cp, nil
			}
		}
	}

	storeNegative := func() {
		remoteTagsCacheMu.Lock()
		prev, hasPrev := remoteTagsCache[cacheKey]
		if hasPrev && !prev.negative && len(prev.tags) > 0 {
			// Keep stale positive tags so UI still has versions while delaying next retry
			prev.fetchedAt = time.Now().Add(-(remoteTagsPositiveTTL - remoteTagsNegativeTTL))
			remoteTagsCache[cacheKey] = prev
		} else {
			remoteTagsCache[cacheKey] = cachedTagsEntry{
				fetchedAt: time.Now(),
				negative:  true,
			}
		}
		remoteTagsCacheMu.Unlock()
	}

	client := &http.Client{Timeout: 4 * time.Second}
	nextURL := fmt.Sprintf("https://%s/v2/%s/tags/list?n=1000", registry, repo)
	token := ""
	var allTags []string

	for page := 0; page < 3 && nextURL != ""; page++ {
		doGet := func(tok string) (*http.Response, error) {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, nextURL, nil)
			if err != nil {
				return nil, err
			}
			req.Header.Set("Accept", "application/json")
			if tok != "" {
				req.Header.Set("Authorization", "Bearer "+tok)
			}
			return client.Do(req)
		}

		resp, err := doGet(token)
		if err != nil {
			if len(allTags) > 0 {
				break
			}
			storeNegative()
			return nil, err
		}
		if resp.StatusCode == http.StatusUnauthorized {
			authHeader := resp.Header.Get("Www-Authenticate")
			resp.Body.Close()
			tok, tokErr := fetchOCIBearerToken(ctx, client, authHeader, registry, repo)
			if tokErr != nil {
				if len(allTags) > 0 {
					break
				}
				storeNegative()
				return nil, tokErr
			}
			token = tok
			resp, err = doGet(token)
			if err != nil {
				if len(allTags) > 0 {
					break
				}
				storeNegative()
				return nil, err
			}
		}
		if resp.StatusCode != http.StatusOK {
			code := resp.StatusCode
			resp.Body.Close()
			if len(allTags) > 0 {
				break
			}
			storeNegative()
			return nil, fmt.Errorf("registry HTTP %d", code)
		}

		var payload struct {
			Tags []string `json:"tags"`
		}
		decErr := json.NewDecoder(resp.Body).Decode(&payload)
		linkHeader := resp.Header.Get("Link")
		resp.Body.Close()
		if decErr != nil {
			if len(allTags) > 0 {
				break
			}
			storeNegative()
			return nil, decErr
		}
		allTags = append(allTags, payload.Tags...)
		nextURL = parseNextRegistryLink(linkHeader, registry)
	}

	result := orderImageTags(allTags)
	if len(result) > 0 {
		cp := make([]string, len(result))
		copy(cp, result)
		remoteTagsCacheMu.Lock()
		remoteTagsCache[cacheKey] = cachedTagsEntry{
			tags:      cp,
			fetchedAt: time.Now(),
		}
		remoteTagsCacheMu.Unlock()
	} else {
		storeNegative()
	}

	return result, nil
}

func (s *Server) handleAppCatalogUninstall(w http.ResponseWriter, r *http.Request) {
	actor, app, code, err := s.loadOwnedInstalledApp(r)
	if err != nil {
		s.writeError(w, code, err)
		return
	}

	removeContainerParam := r.URL.Query().Get("removeContainer")
	removeContainer := removeContainerParam != "false"
	removeVolumes := r.URL.Query().Get("removeVolumes") == "true"
	removeImage := r.URL.Query().Get("removeImage") == "true"

	var matchedID string
	var matchedImage string

	if app.Kind == "docker" || app.Kind == "existing-container" {
		if removeContainer && !auth.HasCapability(actor.Role, auth.CapabilityDockerLifecycle) {
			s.writeJSON(w, http.StatusForbidden, jsonResponse{"error": "tidak memiliki izin menghapus container"})
			return
		}
		if containers, listErr := docker.ListContainers(); listErr == nil {
			if matched := matchContainerForApp(*app, containers, s.ownerScopeFor(actor)); matched != nil {
				matchedID = matched.ID
				matchedImage = matched.Image
				if removeContainer && docker.ManagedKind(*matched) == "" {
					if delErr := docker.DeleteContainer(matched.ID, removeVolumes, false); delErr != nil {
						s.writeError(w, http.StatusBadGateway, delErr)
						return
					}
				}
			}
		}
		if removeContainer && app.Kind == "docker" && strings.TrimSpace(app.ContainerName) != "" {
			_ = docker.DeleteContainer(app.ContainerName, removeVolumes, false)
			_ = docker.DeleteContainer(app.ContainerName+"-"+app.ContainerName, removeVolumes, false)
			if owner, ownerErr := s.resolveDockerOwnerContext(actor, app.UserID); ownerErr == nil {
				projectDir := filepath.Join(owner.DockerRootDir, app.ContainerName)
				if filepath.Dir(projectDir) == filepath.Clean(owner.DockerRootDir) {
					composePath := filepath.Join(projectDir, "compose.yml")
					if _, statErr := os.Stat(composePath); statErr == nil {
						downArgs := []string{"compose", "-f", composePath, "-p", app.ContainerName, "down", "--remove-orphans"}
						if removeVolumes {
							downArgs = append(downArgs, "-v")
						}
						downCmd := exec.Command("docker", downArgs...)
						downCmd.Dir = projectDir
						_ = downCmd.Run()
					}
					if removeVolumes {
						_ = os.RemoveAll(projectDir)
					}
				}
			}
		}
	}

	imageDeleted := false
	imageInUse := false
	imageSkippedReason := ""

	targetImage := strings.TrimSpace(matchedImage)
	if targetImage == "" {
		targetImage = strings.TrimSpace(app.Image)
	}

	if removeImage && targetImage != "" {
		if !auth.HasCapability(actor.Role, auth.CapabilityDockerLifecycle) {
			s.writeJSON(w, http.StatusForbidden, jsonResponse{"error": "tidak memiliki izin menghapus image docker"})
			return
		}
		excludeID := ""
		if removeContainer {
			excludeID = matchedID
		}
		inUse, chkErr := docker.IsImageInUse(targetImage, excludeID)
		if chkErr == nil && inUse {
			imageInUse = true
			imageSkippedReason = "Image masih digunakan oleh container lain di sistem"
		} else {
			if delImgErr := docker.RemoveImage(targetImage); delImgErr != nil {
				imageSkippedReason = delImgErr.Error()
			} else {
				imageDeleted = true
			}
		}
	}

	if err := s.database.DeleteInstalledApp(app.ID); err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.auditSensitiveAction(r, actor, "appcatalog.uninstall", "ok", map[string]any{
		"appId":           app.ID,
		"name":            app.Name,
		"removeContainer": removeContainer,
		"removeImage":     removeImage,
		"imageDeleted":    imageDeleted,
		"imageInUse":      imageInUse,
	})
	s.writeJSON(w, http.StatusOK, jsonResponse{
		"ok":                 true,
		"imageDeleted":       imageDeleted,
		"imageInUse":         imageInUse,
		"imageSkippedReason": imageSkippedReason,
		"targetImage":        targetImage,
	})
}

func appGatewaySplitPath(p string) (slug, rest string, hasSlash bool) {
	trimmed := strings.TrimPrefix(p, "/app/")
	if !strings.HasPrefix(p, "/app/") {
		trimmed = strings.TrimPrefix(p, "/app")
	}
	idx := strings.IndexByte(trimmed, '/')
	if idx == -1 {
		return trimmed, "", false
	}
	return trimmed[:idx], trimmed[idx+1:], true
}

func appCatalogSplitPath(p string) (idStr, rest string) {
	trimmed := strings.TrimPrefix(p, appCatalogProxyPrefix)
	idStr, rest, _ = strings.Cut(trimmed, "/")
	return idStr, rest
}

func stripPanelCookies(cookieHeader string) string {
	if strings.TrimSpace(cookieHeader) == "" {
		return ""
	}
	parts := strings.Split(cookieHeader, ";")
	kept := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		name, _, _ := strings.Cut(trimmed, "=")
		n := strings.TrimSpace(name)
		if strings.EqualFold(n, "reneo_session") || strings.EqualFold(n, "reneo_app_ctx") {
			continue
		}
		kept = append(kept, trimmed)
	}
	return strings.Join(kept, "; ")
}

var (
	htmlRootAttrRe  = regexp.MustCompile(`(?i)(\b(?:href|src|action|poster|data|data-src|formaction)=)(["'])(/(?:[^/"'][^"']*)?)(["'])`)
	htmlSrcsetRe    = regexp.MustCompile(`(?i)(\bsrcset=)(["'])([^"']+)(["'])`)
	htmlInlineStyle = regexp.MustCompile(`(?is)(<style\b[^>]*>)(.*?)(</style>)`)
	cssURLRe        = regexp.MustCompile(`(?i)url\(\s*(["']?)(/(?:[^/"')][^"')]*?)?)(["']?)\s*\)`)
)

func rewriteRootPath(val, prefix string) string {
	if !strings.HasPrefix(val, "/") || strings.HasPrefix(val, "//") {
		return val
	}
	if val == prefix || strings.HasPrefix(val, prefix+"/") {
		return val
	}
	return prefix + val
}

func rewriteProxyCSS(body []byte, prefix string) []byte {
	return cssURLRe.ReplaceAllFunc(body, func(match []byte) []byte {
		sub := cssURLRe.FindSubmatch(match)
		if len(sub) != 4 {
			return match
		}
		quote := string(sub[1])
		val := string(sub[2])
		endQuote := string(sub[3])
		if quote != endQuote {
			return match
		}
		rewritten := rewriteRootPath(val, prefix)
		if rewritten == val {
			return match
		}
		return []byte("url(" + quote + rewritten + quote + ")")
	})
}

func isInsideBaseTag(buf []byte, attrOffset int) bool {
	openIdx := bytes.LastIndexByte(buf[:attrOffset], '<')
	if openIdx == -1 {
		return false
	}
	if closeIdx := bytes.LastIndexByte(buf[:attrOffset], '>'); closeIdx > openIdx {
		return false
	}
	tagStart := strings.ToLower(strings.TrimSpace(string(buf[openIdx+1 : attrOffset])))
	return strings.HasPrefix(tagStart, "base ") || strings.HasPrefix(tagStart, "base\t") || strings.HasPrefix(tagStart, "base\n") || tagStart == "base"
}

const proxyShimTemplate = `<script>(function(){var P=__PREFIX__;var ORI=location.origin;function hasP(p){return p===P||p.indexOf(P+"/")===0}function isURLObj(v){return typeof URL!=="undefined"&&v instanceof URL}function rw(u){if(isURLObj(u))u=u.href;if(typeof u!=="string"||!u)return u;var c=u.charAt(0);if(c==="#"||c==="?")return u;if(/^(?:data|blob|mailto|tel|javascript):/i.test(u))return u;if(u.indexOf("//")===0)return u;if(c==="/"){return hasP(u)?u:P+u}if(/^(?:https?|wss?):\/\//i.test(u)){try{var parsed=new URL(u);if(parsed.host===location.host&&!hasP(parsed.pathname)){parsed.pathname=P+(parsed.pathname.charAt(0)==="/"?parsed.pathname:"/"+parsed.pathname);return parsed.href}}catch(e){}return u}try{var base=document.baseURI||location.href;var rel=new URL(u,base);if(rel.origin===ORI&&!hasP(rel.pathname)){rel.pathname=P+(rel.pathname.charAt(0)==="/"?rel.pathname:"/"+rel.pathname)}return rel.href}catch(e){return u}}function rwWS(u){var out=rw(u);if(typeof out==="string"&&/^https?:\/\//i.test(out)){out=out.replace(/^http/i,"ws")}return out}if(window.history&&window.history.pushState){var oPush=window.history.pushState;var oRep=window.history.replaceState;window.history.pushState=function(s,t,u){if(typeof u==="string"||isURLObj(u))u=rw(u);return oPush.call(this,s,t,u)};window.history.replaceState=function(s,t,u){if(typeof u==="string"||isURLObj(u))u=rw(u);return oRep.call(this,s,t,u)}}if(window.fetch){var oFetch=window.fetch;window.fetch=function(i,o){if(typeof i==="string"||isURLObj(i)){i=rw(i)}else if(i&&typeof i.url==="string"){var nu=rw(i.url);if(nu!==i.url){try{i=new Request(nu,i)}catch(e){}}}return oFetch.call(this,i,o)}}if(window.XMLHttpRequest){var oOpen=XMLHttpRequest.prototype.open;XMLHttpRequest.prototype.open=function(m,u){if(typeof u==="string"||isURLObj(u)){arguments[1]=rw(u)}return oOpen.apply(this,arguments)}}if(window.WebSocket){var OWS=window.WebSocket;var WWS=function WebSocket(u,pr){if(typeof u==="string"||isURLObj(u))u=rwWS(u);return pr!==undefined?new OWS(u,pr):new OWS(u)};WWS.prototype=OWS.prototype;try{Object.setPrototypeOf(WWS,OWS)}catch(e){}WWS.CONNECTING=OWS.CONNECTING;WWS.OPEN=OWS.OPEN;WWS.CLOSING=OWS.CLOSING;WWS.CLOSED=OWS.CLOSED;window.WebSocket=WWS}if(window.EventSource){var OES=window.EventSource;var WES=function EventSource(u,cfg){if(typeof u==="string"||isURLObj(u))u=rw(u);return cfg!==undefined?new OES(u,cfg):new OES(u)};WES.prototype=OES.prototype;try{Object.setPrototypeOf(WES,OES)}catch(e){}window.EventSource=WES}if(navigator.sendBeacon){var oSB=navigator.sendBeacon.bind(navigator);navigator.sendBeacon=function(u,d){return oSB((typeof u==="string"||isURLObj(u))?rw(u):u,d)}}if(window.Worker){var OWK=window.Worker;var WWK=function Worker(u,opts){if(typeof u==="string"||isURLObj(u))u=rw(u);return opts!==undefined?new OWK(u,opts):new OWK(u)};WWK.prototype=OWK.prototype;try{Object.setPrototypeOf(WWK,OWK)}catch(e){}window.Worker=WWK}if(window.SharedWorker){var OSW=window.SharedWorker;var WSW=function SharedWorker(u,opts){if(typeof u==="string"||isURLObj(u))u=rw(u);return opts!==undefined?new OSW(u,opts):new OSW(u)};WSW.prototype=OSW.prototype;try{Object.setPrototypeOf(WSW,OSW)}catch(e){}window.SharedWorker=WSW}if(window.Worklet&&window.Worklet.prototype&&window.Worklet.prototype.addModule){var oAM=window.Worklet.prototype.addModule;window.Worklet.prototype.addModule=function(u,opts){if(typeof u==="string"||isURLObj(u))u=rw(u);return opts!==undefined?oAM.call(this,u,opts):oAM.call(this,u)}}if(window.AudioWorklet&&window.AudioWorklet.prototype&&window.AudioWorklet.prototype.addModule&&window.AudioWorklet.prototype.addModule!==(window.Worklet&&window.Worklet.prototype&&window.Worklet.prototype.addModule)){var oAAM=window.AudioWorklet.prototype.addModule;window.AudioWorklet.prototype.addModule=function(u,opts){if(typeof u==="string"||isURLObj(u))u=rw(u);return opts!==undefined?oAAM.call(this,u,opts):oAAM.call(this,u)}}if(window.Audio){var OAU=window.Audio;var WAU=function Audio(u){if(typeof u==="string"||isURLObj(u))u=rw(u);return u!==undefined?new OAU(u):new OAU()};WAU.prototype=OAU.prototype;try{Object.setPrototypeOf(WAU,OAU)}catch(e){}window.Audio=WAU}var audioCtxList=[];function unlockAudio(){for(var i=audioCtxList.length-1;i>=0;i--){var c=audioCtxList[i];if(!c||c.state==="closed"){audioCtxList.splice(i,1);continue}if(c.state==="suspended"){try{c.resume()}catch(e){}}}}function wrapAudioCtx(name){var OAC=window[name];if(!OAC)return;var WAC=function(opts){var ctx=opts!==undefined?new OAC(opts):new OAC();audioCtxList.push(ctx);return ctx};WAC.prototype=OAC.prototype;try{Object.setPrototypeOf(WAC,OAC)}catch(e){}window[name]=WAC}wrapAudioCtx("AudioContext");wrapAudioCtx("webkitAudioContext");document.addEventListener("pointerdown",unlockAudio,true);document.addEventListener("keydown",unlockAudio,true);document.addEventListener("touchstart",unlockAudio,true);if(navigator.serviceWorker&&navigator.serviceWorker.register){var oSWR=navigator.serviceWorker.register.bind(navigator.serviceWorker);navigator.serviceWorker.register=function(u,opts){try{if(window.self!==window.top){return Promise.reject(new DOMException("ServiceWorker disabled in container frame","SecurityError")).catch(function(){})}if(typeof u==="string"||isURLObj(u))u=rw(u);opts=opts||{};if(typeof opts.scope==="string"||isURLObj(opts.scope))opts.scope=rw(opts.scope);return oSWR(u,opts)}catch(e){return Promise.reject(e)}}}var oSA=Element.prototype.setAttribute;var ATTRS={src:1,href:1,data:1,action:1,poster:1,"data-src":1,formaction:1};var TAGS={IMG:1,SCRIPT:1,LINK:1,OBJECT:1,IFRAME:1,SOURCE:1,VIDEO:1,AUDIO:1,FORM:1};Element.prototype.setAttribute=function(k,v){if(typeof k==="string"&&typeof v==="string"&&ATTRS[k.toLowerCase()]&&TAGS[this.tagName]){v=rw(v)}return oSA.call(this,k,v)};function hookProp(Proto,prop){if(!Proto)return;var desc=Object.getOwnPropertyDescriptor(Proto,prop);if(desc&&desc.set&&desc.configurable){Object.defineProperty(Proto,prop,{get:desc.get,set:function(v){return desc.set.call(this,(typeof v==="string"||isURLObj(v))?rw(v):v)},enumerable:desc.enumerable,configurable:true})}}hookProp(HTMLImageElement.prototype,"src");hookProp(HTMLScriptElement.prototype,"src");hookProp(HTMLLinkElement.prototype,"href");hookProp(HTMLObjectElement.prototype,"data");hookProp(HTMLMediaElement.prototype,"src");hookProp(HTMLSourceElement.prototype,"src");hookProp(HTMLIFrameElement.prototype,"src");document.addEventListener("click",function(e){if(e.defaultPrevented||e.button!==0||e.metaKey||e.ctrlKey||e.shiftKey||e.altKey)return;var a=e.target&&e.target.closest?e.target.closest("a[href]"):null;if(!a||a.target||a.hasAttribute("download"))return;var href=a.getAttribute("href");if(!href||href.charAt(0)==="#"||href.indexOf("javascript:")===0)return;try{var dest=new URL(href,document.baseURI||location.href);if(dest.origin===ORI&&!hasP(dest.pathname)){e.preventDefault();location.href=ORI+P+(dest.pathname.charAt(0)==="/"?dest.pathname:"/"+dest.pathname)+dest.search+dest.hash}}catch(err){}},false)})();</script>`

func rewriteProxyHTML(body []byte, prefix string) []byte {
	matches := htmlRootAttrRe.FindAllSubmatchIndex(body, -1)
	var outBuf bytes.Buffer
	last := 0
	for _, m := range matches {
		// m[0]:m[1] full match, m[2]:m[3] attr=, m[4]:m[5] q1, m[6]:m[7] val, m[8]:m[9] q2
		outBuf.Write(body[last:m[0]])
		if strings.EqualFold(string(body[m[2]:m[3]]), "href=") && isInsideBaseTag(body, m[0]) {
			outBuf.Write(body[m[0]:m[1]])
		} else {
			val := string(body[m[6]:m[7]])
			rewritten := rewriteRootPath(val, prefix)
			outBuf.Write(body[m[2]:m[3]])
			outBuf.Write(body[m[4]:m[5]])
			outBuf.WriteString(rewritten)
			outBuf.Write(body[m[8]:m[9]])
		}
		last = m[1]
	}
	outBuf.Write(body[last:])
	rewritten := outBuf.Bytes()

	// Rewrite srcset="/img-1x.png 1x, /img-2x.png 2x"
	rewritten = htmlSrcsetRe.ReplaceAllFunc(rewritten, func(match []byte) []byte {
		sub := htmlSrcsetRe.FindSubmatch(match)
		if len(sub) != 5 {
			return match
		}
		parts := strings.Split(string(sub[3]), ",")
		for i, part := range parts {
			trimmed := strings.TrimSpace(part)
			if trimmed == "" {
				continue
			}
			fields := strings.Fields(trimmed)
			if len(fields) > 0 {
				fields[0] = rewriteRootPath(fields[0], prefix)
				parts[i] = strings.Join(fields, " ")
			}
		}
		return []byte(string(sub[1]) + string(sub[2]) + strings.Join(parts, ", ") + string(sub[4]))
	})

	// Rewrite root-relative url(/...) inside inline <style> blocks
	rewritten = htmlInlineStyle.ReplaceAllFunc(rewritten, func(match []byte) []byte {
		sub := htmlInlineStyle.FindSubmatch(match)
		if len(sub) != 4 {
			return match
		}
		var b bytes.Buffer
		b.Write(sub[1])
		b.Write(rewriteProxyCSS(sub[2], prefix))
		b.Write(sub[3])
		return b.Bytes()
	})

	shim := strings.ReplaceAll(proxyShimTemplate, "__PREFIX__", strconv.Quote(prefix))

	if idx := bytes.Index(bytes.ToLower(rewritten), []byte("<head>")); idx != -1 {
		pos := idx + len("<head>")
		var out bytes.Buffer
		out.Write(rewritten[:pos])
		out.WriteString(shim)
		out.Write(rewritten[pos:])
		return out.Bytes()
	}
	if idx := bytes.Index(bytes.ToLower(rewritten), []byte("<head ")); idx != -1 {
		if gt := bytes.IndexByte(rewritten[idx:], '>'); gt != -1 {
			pos := idx + gt + 1
			var out bytes.Buffer
			out.Write(rewritten[:pos])
			out.WriteString(shim)
			out.Write(rewritten[pos:])
			return out.Bytes()
		}
	}
	return append([]byte(shim), rewritten...)
}

func rewriteProxyLocation(loc string, targetURL *url.URL, prefix string, keepPrefix bool, externalHosts ...string) string {
	trimmed := strings.TrimSpace(loc)
	if trimmed == "" {
		return loc
	}
	cleanPrefix := strings.TrimSuffix(prefix, "/")
	// Strip upstream internal loopback host or echoed external host (when upstream honored X-Forwarded-Host without prefix) so redirects stay inside the proxy prefix.
	if strings.HasPrefix(strings.ToLower(trimmed), "http://") || strings.HasPrefix(strings.ToLower(trimmed), "https://") {
		if parsed, err := url.Parse(trimmed); err == nil {
			hostMatch := false
			if targetURL != nil {
				hostMatch = strings.EqualFold(parsed.Host, targetURL.Host)
				if !hostMatch && targetURL.Port() != "" {
					hostMatch = strings.EqualFold(parsed.Host, net.JoinHostPort("localhost", targetURL.Port())) ||
						strings.EqualFold(parsed.Host, net.JoinHostPort("127.0.0.1", targetURL.Port()))
				}
			}
			if !hostMatch {
				for _, ext := range externalHosts {
					for _, candidate := range strings.Split(ext, ",") {
						cleanExt := strings.TrimSpace(candidate)
						if cleanExt != "" && strings.EqualFold(parsed.Host, cleanExt) &&
							(cleanPrefix == "" || !strings.HasPrefix(parsed.Path, cleanPrefix)) &&
							!strings.HasPrefix(parsed.Path, "/app/") &&
							!strings.HasPrefix(parsed.Path, appCatalogProxyPrefix) {
							hostMatch = true
							break
						}
					}
					if hostMatch {
						break
					}
				}
			}
			if hostMatch {
				rel := parsed.Path
				if rel == "" {
					rel = "/"
				}
				if parsed.RawQuery != "" {
					rel += "?" + parsed.RawQuery
				}
				if parsed.Fragment != "" {
					rel += "#" + parsed.Fragment
				}
				trimmed = rel
			}
		}
	}

	// Handle relative redirects (e.g. "grafana/" or "./login")
	if !strings.HasPrefix(trimmed, "/") && !strings.Contains(trimmed, "://") {
		cleanRel := strings.TrimPrefix(trimmed, "./")
		cleanSlug := strings.TrimPrefix(cleanPrefix, "/app/")
		if strings.TrimSuffix(cleanRel, "/") == cleanSlug || strings.HasSuffix(cleanPrefix, "/"+strings.TrimSuffix(cleanRel, "/")) {
			return cleanPrefix + "/"
		}
		return cleanPrefix + "/" + cleanRel
	}

	// For keepPrefix apps accessed via /app/<slug>, rewrite internal /api/v1/app-catalog/proxy/<id> redirects to /app/<slug>
	if keepPrefix && cleanPrefix != "" {
		if idx := strings.Index(trimmed, appCatalogProxyPrefix); idx != -1 {
			rest := trimmed[idx+len(appCatalogProxyPrefix):]
			if slash := strings.Index(rest, "/"); slash != -1 {
				trimmed = cleanPrefix + rest[slash:]
			} else {
				trimmed = cleanPrefix + "/"
			}
		}
		// Strip any nested repetition (e.g. /app/grafana/app/grafana)
		if strings.HasPrefix(cleanPrefix, "/app/") {
			dup := cleanPrefix + cleanPrefix
			for strings.Contains(trimmed, dup) {
				trimmed = strings.ReplaceAll(trimmed, dup, cleanPrefix)
			}
			if strings.HasPrefix(trimmed, cleanPrefix+"/app/") {
				trimmed = strings.ReplaceAll(trimmed, cleanPrefix+"/app/", "/app/")
			}
		}
		return trimmed
	}

	if !keepPrefix {
		return rewriteRootPath(trimmed, cleanPrefix)
	}
	return trimmed
}

func reqIsHTTPS(r *http.Request) bool {
	if r == nil {
		return true
	}
	if r.TLS != nil {
		return true
	}
	proto := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-Proto"), ",")[0])
	return strings.EqualFold(proto, "https")
}

func sanitizeCookieAttrs(cookieHeader string, allowSecure bool) string {
	parts := strings.Split(cookieHeader, ";")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		lower := strings.ToLower(trimmed)
		if strings.HasPrefix(lower, "domain=") {
			continue
		}
		if !allowSecure && lower == "secure" {
			continue
		}
		out = append(out, trimmed)
	}
	return strings.Join(out, "; ")
}

func rewriteCookiePath(cookieHeader, prefix string, isHTTPS ...bool) string {
	allowSecure := true
	if len(isHTTPS) > 0 {
		allowSecure = isHTTPS[0]
	}
	parts := strings.Split(cookieHeader, ";")
	out := make([]string, 0, len(parts)+1)
	hasPath := false
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		lower := strings.ToLower(trimmed)
		if strings.HasPrefix(lower, "domain=") {
			continue
		}
		if !allowSecure && lower == "secure" {
			continue
		}
		if strings.HasPrefix(lower, "path=/") {
			hasPath = true
			if lower == "path=/" {
				out = append(out, "Path="+prefix+"/")
			} else {
				origPath := trimmed[5:]
				if !strings.HasPrefix(origPath, prefix) {
					out = append(out, "Path="+prefix+origPath)
				} else {
					out = append(out, trimmed)
				}
			}
			continue
		}
		out = append(out, trimmed)
	}
	if !hasPath {
		out = append(out, "Path="+prefix+"/")
	}
	return strings.Join(out, "; ")
}

var zeroMemoryDeployRe = regexp.MustCompile(`(?m)\n[ \t]*deploy:\r?\n[ \t]*resources:\r?\n[ \t]*limits:\r?\n(?:[ \t]*cpus:[ \t]*"[^"]*"\r?\n)?[ \t]*memory:[ \t]*"0M"`)

func ensureAppVolumePermissions(owner docker.OwnerContext, containerName string) bool {
	if strings.TrimSpace(owner.DockerRootDir) == "" || strings.TrimSpace(containerName) == "" {
		return false
	}
	projectDir := filepath.Join(owner.DockerRootDir, strings.TrimSpace(containerName))
	entries, err := os.ReadDir(projectDir)
	if err != nil {
		return false
	}
	changed := false
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dirPath := filepath.Join(projectDir, entry.Name())
		if info, statErr := os.Stat(dirPath); statErr == nil && info.Mode().Perm() != 0777 {
			if chmodErr := os.Chmod(dirPath, 0777); chmodErr == nil {
				changed = true
			}
		}
	}
	return changed
}

func sanitizeExistingAppCompose(composeYAML, projectName, catalogID string) (string, bool) {
	updated := composeYAML
	changed := false

	if normalized, normChanged := normalizeComposeEnvBlocks(updated); normChanged {
		updated = normalized
		changed = true
	}

	if projectName != "" {
		doubled := projectName + "-" + projectName
		if strings.Contains(updated, doubled) {
			updated = strings.ReplaceAll(updated, doubled, projectName)
			changed = true
		}
	}

	if zeroMemoryDeployRe.MatchString(updated) {
		updated = zeroMemoryDeployRe.ReplaceAllString(updated, "")
		changed = true
	}

	if catalogID == "filebrowser" && !strings.Contains(updated, "FB_DATABASE:") {
		if strings.Contains(updated, "    environment:\n") {
			updated = strings.Replace(updated, "    environment:\n", "    environment:\n      FB_DATABASE: \"/database/filebrowser.db\"\n      FB_ROOT: \"/srv\"\n      FB_PORT: \"80\"\n      FB_ADDRESS: \"0.0.0.0\"\n", 1)
			changed = true
		}
	}

	if catalogID == "n8n" && strings.Contains(updated, "N8N_PATH:") {
		re := regexp.MustCompile(`(?m)^[ \t]*N8N_PATH:.*\r?\n`)
		updated = re.ReplaceAllString(updated, "")
		changed = true
	}

	if catalogID == "stirling-pdf" && strings.Contains(updated, "SERVER_SERVLET_CONTEXT_PATH:") {
		re := regexp.MustCompile(`(?m)^[ \t]*SERVER_SERVLET_CONTEXT_PATH:.*\r?\n`)
		updated = re.ReplaceAllString(updated, "")
		changed = true
	}

	if (catalogID == "reneo-crm" || catalogID == "reneo-sidesa" || catalogID == "reneo-resto") && !strings.Contains(updated, "reneo-internal") {
		if strings.Contains(updated, "    extra_hosts:\n") {
			updated = strings.Replace(updated, "    extra_hosts:\n", "    networks:\n      - reneo-internal\n    extra_hosts:\n", 1)
			changed = true
		} else if strings.Contains(updated, "    ports:\n") {
			updated = strings.Replace(updated, "    ports:\n", "    networks:\n      - reneo-internal\n    ports:\n", 1)
			changed = true
		}
		if !strings.Contains(updated, "networks:\n  reneo-internal:") {
			updated = strings.TrimRight(updated, "\r\n") + "\n\nnetworks:\n  reneo-internal:\n    external: true\n"
			changed = true
		}
	}

	return updated, changed
}

func waitForAppHTTPReady(hosts []string, maxWait time.Duration) (string, bool) {
	if len(hosts) == 0 {
		return "", false
	}
	client := &http.Client{
		Timeout: 450 * time.Millisecond,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	deadline := time.Now().Add(maxWait)
	for {
		for _, host := range hosts {
			if strings.TrimSpace(host) == "" {
				continue
			}
			resp, err := client.Get("http://" + host + "/")
			if err == nil {
				_ = resp.Body.Close()
				return host, true
			}
		}
		if time.Now().After(deadline) {
			break
		}
		time.Sleep(180 * time.Millisecond)
	}
	return "", false
}

func appendUniqueHost(list []string, host string) []string {
	trimmed := strings.TrimSpace(host)
	if trimmed == "" {
		return list
	}
	for _, item := range list {
		if strings.EqualFold(item, trimmed) {
			return list
		}
	}
	return append(list, trimmed)
}

func (s *Server) collectAppCandidateHosts(actor *database.User, app *database.InstalledApp) ([]string, *docker.Container) {
	var hosts []string
	if app.HostPort > 0 {
		hosts = appendUniqueHost(hosts, net.JoinHostPort("127.0.0.1", strconv.Itoa(app.HostPort)))
	}
	containers, err := docker.ListContainers()
	if err != nil {
		return hosts, nil
	}
	matched := matchContainerForApp(*app, containers, s.ownerScopeFor(actor))
	if matched == nil {
		return hosts, nil
	}
	for _, p := range matched.Ports {
		if p.PublicPort > 0 {
			hosts = appendUniqueHost(hosts, net.JoinHostPort("127.0.0.1", strconv.Itoa(p.PublicPort)))
		}
	}
	cPort := app.ContainerPort
	if cPort <= 0 {
		for _, p := range matched.Ports {
			if p.PrivatePort > 0 {
				cPort = p.PrivatePort
				break
			}
		}
	}
	if cPort > 0 {
		for _, ip := range matched.IPAddresses {
			if strings.TrimSpace(ip) != "" {
				hosts = appendUniqueHost(hosts, net.JoinHostPort(strings.TrimSpace(ip), strconv.Itoa(cPort)))
			}
		}
	}
	return hosts, matched
}

func (s *Server) healAndResolveAppTargets(actor *database.User, app *database.InstalledApp) ([]string, *docker.Container) {
	if app.Kind != "docker" && app.Kind != "existing-container" {
		return nil, nil
	}
	permsFixed := false
	composeRepaired := false
	if owner, err := s.resolveDockerOwnerContext(actor, app.UserID); err == nil {
		if app.CatalogID == "filebrowser" && app.ContainerName != "" {
			cfgDir := filepath.Join(owner.DockerRootDir, app.ContainerName, "config")
			_ = os.MkdirAll(cfgDir, 0777)
			_ = os.Chmod(cfgDir, 0777)
		}
		permsFixed = ensureAppVolumePermissions(owner, app.ContainerName)
		if app.ContainerName != "" {
			composePath := filepath.Join(owner.DockerRootDir, app.ContainerName, "compose.yml")
			if rawCompose, readErr := os.ReadFile(composePath); readErr == nil && len(rawCompose) > 0 {
				if sanitized, changed := sanitizeExistingAppCompose(string(rawCompose), app.ContainerName, app.CatalogID); changed {
					_ = docker.DeleteContainer(app.ContainerName+"-"+app.ContainerName, false, false)
					if _, deployErr := docker.DeployFromCompose(owner, docker.DeployComposeRequest{
						Name:        app.ContainerName,
						ComposeYAML: sanitized,
					}); deployErr == nil {
						composeRepaired = true
						ensureAppVolumePermissions(owner, app.ContainerName)
					}
				}
			}
		}
	}

	hosts, matched := s.collectAppCandidateHosts(actor, app)
	if matched == nil && !composeRepaired {
		if owner, err := s.resolveDockerOwnerContext(actor, app.UserID); err == nil && app.ContainerName != "" {
			composePath := filepath.Join(owner.DockerRootDir, app.ContainerName, "compose.yml")
			if rawCompose, readErr := os.ReadFile(composePath); readErr == nil && len(rawCompose) > 0 {
				sanitized, _ := sanitizeExistingAppCompose(string(rawCompose), app.ContainerName, app.CatalogID)
				if _, deployErr := docker.DeployFromCompose(owner, docker.DeployComposeRequest{
					Name:        app.ContainerName,
					ComposeYAML: sanitized,
				}); deployErr == nil {
					ensureAppVolumePermissions(owner, app.ContainerName)
					hosts, matched = s.collectAppCandidateHosts(actor, app)
				}
			}
		}
	} else if matched != nil && !composeRepaired {
		state := strings.ToLower(strings.TrimSpace(matched.State))
		if state == "exited" || state == "created" || state == "dead" {
			_ = docker.StartContainer(matched.ID)
			hosts, matched = s.collectAppCandidateHosts(actor, app)
		} else if permsFixed && (state == "restarting" || matched.RestartCount > 0) {
			_ = docker.RestartContainer(matched.ID)
			hosts, matched = s.collectAppCandidateHosts(actor, app)
		}
	}
	return hosts, matched
}

type appCatalogRoundTripper struct {
	base       http.RoundTripper
	server     *Server
	actor      *database.User
	app        *database.InstalledApp
	targetURL  *url.URL
	keepPrefix bool
	prefix     string
}

func (rt *appCatalogRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	base := rt.base
	if base == nil {
		base = http.DefaultTransport
	}
	resp, err := base.RoundTrip(req)
	if err == nil || rt.app.Kind == "custom-url" {
		return resp, err
	}
	if strings.EqualFold(req.Header.Get("Upgrade"), "websocket") {
		return nil, err
	}
	method := req.Method
	if method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions {
		return nil, err
	}

	hosts, _ := rt.server.healAndResolveAppTargets(rt.actor, rt.app)
	if len(hosts) == 0 {
		return nil, err
	}

	deadline := time.Now().Add(3200 * time.Millisecond)
	var lastErr error = err
	for {
		for _, host := range hosts {
			if req.Context().Err() != nil {
				return nil, lastErr
			}
			clone := req.Clone(req.Context())
			clone.URL.Host = host
			clone.Host = host
			if clone.Header.Get("Origin") != "" {
				clone.Header.Set("Origin", clone.URL.Scheme+"://"+host)
			}
			if ref := clone.Header.Get("Referer"); ref != "" {
				if refURL, parseErr := url.Parse(ref); parseErr == nil {
					refURL.Host = host
					clone.Header.Set("Referer", refURL.String())
				}
			}
			tryResp, tryErr := base.RoundTrip(clone)
			if tryErr == nil {
				rt.targetURL.Host = host
				return tryResp, nil
			}
			lastErr = tryErr
		}
		if time.Now().After(deadline) || req.Context().Err() != nil {
			break
		}
		time.Sleep(280 * time.Millisecond)
	}
	return nil, lastErr
}

func isLocalProxyTarget(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "" {
		return false
	}
	if h == "localhost" || h == "127.0.0.1" || h == "::1" || strings.HasSuffix(h, ".local") {
		return true
	}
	if ip := net.ParseIP(h); ip != nil {
		return ip.IsLoopback() || ip.IsPrivate()
	}
	return false
}

func (s *Server) serveAppProxy(w http.ResponseWriter, r *http.Request, u *database.User, app *database.InstalledApp, prefix, rest string) {
	// Intercept Cloudflare RUM / Web Analytics to avoid 404 upstream spam
	if strings.Contains(r.URL.Path, "cdn-cgi/rum") || strings.HasSuffix(rest, "cdn-cgi/rum") {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	// Lightweight readiness probe from the waiting screen so iframe reloads only once the container answers.
	if r.Header.Get("X-Reneo-Probe") == "1" {
		w.Header().Set("Cache-Control", "no-store")
		if app.Kind == "custom-url" {
			w.Header().Set("X-Reneo-Proxy-State", "ready")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		hosts, _ := s.collectAppCandidateHosts(u, app)
		if _, ok := waitForAppHTTPReady(hosts, 500*time.Millisecond); ok {
			w.Header().Set("X-Reneo-Proxy-State", "ready")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		hosts, _ = s.healAndResolveAppTargets(u, app)
		if _, ok := waitForAppHTTPReady(hosts, 700*time.Millisecond); ok {
			w.Header().Set("X-Reneo-Proxy-State", "ready")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("X-Reneo-Proxy-State", "waiting")
		w.WriteHeader(http.StatusNoContent)
		return
	}

	var targetURL *url.URL
	if app.Kind == "custom-url" {
		if !app.UseProxy {
			http.Error(w, "proxy disabled for this custom url app", http.StatusForbidden)
			return
		}
		role := ""
		if u != nil {
			role = u.Role
		}
		valid, err := validateTargetURLForRole(app.TargetURL, role, true)
		if err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		targetURL, err = url.Parse(valid)
		if err != nil {
			http.Error(w, "invalid target url", http.StatusBadGateway)
			return
		}
	} else {
		if app.HostPort <= 0 {
			http.Error(w, "application host port is not configured", http.StatusBadGateway)
			return
		}
		targetURL = &url.URL{
			Scheme: "http",
			Host:   net.JoinHostPort("127.0.0.1", strconv.Itoa(app.HostPort)),
		}
	}

	meta := parseAppConfigMeta(app.ConfigJSON)
	keepPrefix := effectiveKeepPrefix(*app, meta)
	cleanPrefix := strings.TrimSuffix(prefix, "/")
	internalProxyPrefix := fmt.Sprintf("%s%d", appCatalogProxyPrefix, app.ID)

	proxy := &httputil.ReverseProxy{
		FlushInterval: -1,
		Transport: &appCatalogRoundTripper{
			base:       http.DefaultTransport,
			server:     s,
			actor:      u,
			app:        app,
			targetURL:  targetURL,
			keepPrefix: keepPrefix,
			prefix:     cleanPrefix,
		},
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.Out.URL.Scheme = targetURL.Scheme
			pr.Out.URL.Host = targetURL.Host
			pr.Out.Host = targetURL.Host
			pr.Out.Header.Del("Authorization")
			if cleanedCookies := stripPanelCookies(pr.In.Header.Get("Cookie")); cleanedCookies != "" {
				pr.Out.Header.Set("Cookie", cleanedCookies)
			} else {
				pr.Out.Header.Del("Cookie")
			}
			if app.Kind != "custom-url" || isLocalProxyTarget(targetURL.Hostname()) {
				// Align Origin/Referer with container or local target so WebSocket, Selkies/KasmVNC audio, CSRF, and Socket.IO checks pass cleanly.
				upstreamOrigin := targetURL.Scheme + "://" + targetURL.Host
				if pr.In.Header.Get("Origin") != "" {
					pr.Out.Header.Set("Origin", upstreamOrigin)
				}
				if ref := pr.In.Header.Get("Referer"); ref != "" {
					if refURL, parseErr := url.Parse(ref); parseErr == nil {
						refURL.Scheme = targetURL.Scheme
						refURL.Host = targetURL.Host
						if !keepPrefix && (refURL.Path == cleanPrefix || strings.HasPrefix(refURL.Path, cleanPrefix+"/")) {
							refURL.Path = strings.TrimPrefix(refURL.Path, cleanPrefix)
							if refURL.Path == "" {
								refURL.Path = "/"
							}
						}
						pr.Out.Header.Set("Referer", refURL.String())
					}
				}
			}
			isWSUpgrade := strings.EqualFold(pr.In.Header.Get("Upgrade"), "websocket")
			if keepPrefix {
				if cleanPrefix != internalProxyPrefix && strings.HasPrefix(pr.In.URL.Path, cleanPrefix) {
					sub := strings.TrimPrefix(pr.In.URL.Path, cleanPrefix)
					if sub == "" {
						sub = "/"
					}
					pr.Out.URL.Path = internalProxyPrefix + sub
					pr.Out.URL.RawPath = ""
				} else {
					cleanedPath := pr.In.URL.Path
					if app.Slug != "" && strings.Contains(cleanedPath, "/app/"+app.Slug) && strings.Contains(cleanedPath, internalProxyPrefix) {
						cleanedPath = strings.ReplaceAll(cleanedPath, "/app/"+app.Slug, "")
					}
					pr.Out.URL.Path = cleanedPath
					pr.Out.URL.RawPath = ""
				}
			} else {
				basePath := strings.TrimSuffix(targetURL.Path, "/")
				pr.Out.URL.Path = basePath + "/" + rest
				pr.Out.URL.RawPath = ""
				if !isWSUpgrade {
					// Request uncompressed text so HTML/CSS sub-path rewrites and SPA shims always apply cleanly.
					pr.Out.Header.Del("Accept-Encoding")
					if strings.Contains(pr.In.Header.Get("Accept"), "text/html") || strings.Contains(pr.In.Header.Get("Accept"), "text/css") || strings.HasSuffix(pr.Out.URL.Path, ".html") || strings.HasSuffix(pr.Out.URL.Path, ".css") {
						pr.Out.Header.Del("If-None-Match")
						pr.Out.Header.Del("If-Modified-Since")
					}
				}
			}
			inProto := strings.TrimSpace(strings.Split(pr.In.Header.Get("X-Forwarded-Proto"), ",")[0])
			inHost := strings.TrimSpace(strings.Split(pr.In.Header.Get("X-Forwarded-Host"), ",")[0])
			pr.SetXForwarded()
			if inProto != "" {
				pr.Out.Header.Set("X-Forwarded-Proto", inProto)
			}
			if inHost != "" {
				pr.Out.Header.Set("X-Forwarded-Host", inHost)
			} else if pr.In.Host != "" {
				pr.Out.Header.Set("X-Forwarded-Host", pr.In.Host)
			}
			if !keepPrefix && cleanPrefix != "" {
				pr.Out.Header.Set("X-Forwarded-Prefix", cleanPrefix)
			}
		},
		ModifyResponse: func(resp *http.Response) error {
			if resp.StatusCode == http.StatusSwitchingProtocols {
				return nil
			}
			resp.Header.Del("X-Frame-Options")
			resp.Header.Del("Cross-Origin-Opener-Policy")
			resp.Header.Del("Cross-Origin-Embedder-Policy")
			resp.Header.Del("Content-Security-Policy")
			resp.Header.Del("Content-Security-Policy-Report-Only")
			resp.Header.Del("Permissions-Policy")
			resp.Header.Del("Feature-Policy")

			if loc := resp.Header.Get("Location"); loc != "" {
				rewritten := rewriteProxyLocation(loc, targetURL, cleanPrefix, keepPrefix, r.Host, r.Header.Get("X-Forwarded-Host"))
				if rewritten == r.URL.RequestURI() || rewritten == r.URL.Path {
					rewritten = cleanPrefix + "/"
				}
				resp.Header.Set("Location", rewritten)
			}

			httpsClient := reqIsHTTPS(r)
			if keepPrefix && cleanPrefix != internalProxyPrefix {
				if cookies := resp.Header.Values("Set-Cookie"); len(cookies) > 0 {
					resp.Header.Del("Set-Cookie")
					for _, c := range cookies {
						resp.Header.Add("Set-Cookie", sanitizeCookieAttrs(strings.ReplaceAll(c, internalProxyPrefix, cleanPrefix), httpsClient))
					}
				}
				ct := strings.ToLower(resp.Header.Get("Content-Type"))
				if resp.Header.Get("Content-Encoding") == "" && resp.Body != nil {
					isHTML := strings.Contains(ct, "text/html")
					isJS := strings.Contains(ct, "javascript")
					if isHTML || isJS {
						raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
						_ = resp.Body.Close()
						if readErr == nil {
							updated := bytes.ReplaceAll(raw, []byte(internalProxyPrefix), []byte(cleanPrefix))
							resp.Body = io.NopCloser(bytes.NewReader(updated))
							resp.ContentLength = int64(len(updated))
							resp.Header.Set("Content-Length", strconv.Itoa(len(updated)))
						}
					}
				}
			}

			if !keepPrefix {
				if cookies := resp.Header.Values("Set-Cookie"); len(cookies) > 0 {
					resp.Header.Del("Set-Cookie")
					for _, c := range cookies {
						resp.Header.Add("Set-Cookie", rewriteCookiePath(c, cleanPrefix, httpsClient))
					}
				}
				ct := strings.ToLower(resp.Header.Get("Content-Type"))
				if resp.Header.Get("Content-Encoding") == "" && resp.Body != nil {
					isHTML := strings.Contains(ct, "text/html")
					isCSS := strings.Contains(ct, "text/css")
					if isHTML && u != nil && app != nil && app.ID > 0 {
						ctxVal := strconv.FormatInt(app.ID, 10)
						resp.Header.Add("Set-Cookie", "reneo_app_ctx="+ctxVal+"; Path=/; HttpOnly; SameSite=Lax")
					}
					if isHTML || isCSS {
						raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
						_ = resp.Body.Close()
						if readErr == nil {
							var updated []byte
							if isHTML {
								updated = rewriteProxyHTML(raw, cleanPrefix)
							} else {
								updated = rewriteProxyCSS(raw, cleanPrefix)
							}
							resp.Body = io.NopCloser(bytes.NewReader(updated))
							resp.ContentLength = int64(len(updated))
							resp.Header.Set("Content-Length", strconv.Itoa(len(updated)))
						}
					}
				}
			}
			return nil
		},
		ErrorHandler: func(rw http.ResponseWriter, req *http.Request, _ error) {
			rw.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
			rw.Header().Set("X-Reneo-Proxy-State", "waiting")
			rw.Header().Set("Content-Type", "text/html; charset=utf-8")
			if req.Method == http.MethodGet || req.Method == http.MethodHead {
				rw.WriteHeader(http.StatusOK)
			} else {
				rw.WriteHeader(http.StatusBadGateway)
			}
			portLabel := strconv.Itoa(app.HostPort)
			if app.Kind == "custom-url" {
				portLabel = app.TargetURL
			}
			diagHTML := ""
			if u != nil && app.Kind != "custom-url" {
				if _, matched := s.collectAppCandidateHosts(u, app); matched != nil {
					statusLine := strings.TrimSpace(matched.Status)
					if statusLine == "" {
						statusLine = matched.State
					}
					logSnippet := ""
					if logs, logErr := docker.ReadContainerLogs(matched.ID, 8); logErr == nil && len(logs.Lines) > 0 {
						logSnippet = strings.TrimSpace(strings.Join(logs.Lines, "\n"))
					}
					if statusLine != "" || logSnippet != "" {
						diagHTML = `<div class="diag"><div class="diag-hd">Status Container: <code>` + htmlEscapeMinimal(statusLine) + `</code></div>`
						if logSnippet != "" {
							diagHTML += `<pre class="diag-pre">` + htmlEscapeMinimal(logSnippet) + `</pre>`
						}
						diagHTML += `</div>`
					}
				}
			}
			_, _ = io.WriteString(rw, `<!doctype html><html><head><meta charset="utf-8"><style>:root{color-scheme:light dark;--bg:#f8fafc;--card:#ffffff;--bd:#e2e8f0;--tx:#0f172a;--sub:#475569;--btn:#2563eb;--btx:#ffffff;--pre:#f1f5f9}@media(prefers-color-scheme:dark){:root{--bg:#0f172a;--card:#182132;--bd:#273549;--tx:#f1f5f9;--sub:#94a3b8;--btn:#3b82f6;--btx:#ffffff;--pre:#0b1120}}*{box-sizing:border-box}body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;padding:24px;background:var(--bg);color:var(--tx);font:13px/1.55 system-ui,-apple-system,sans-serif}.box{max-width:460px;width:100%;padding:20px;border-radius:12px;border:1px solid var(--bd);background:var(--card)}.ttl{margin:0 0 6px;font-size:15px;font-weight:600}.dsc{margin:0 0 14px;color:var(--sub)}.diag{margin:0 0 14px;padding:10px 12px;border-radius:8px;border:1px solid var(--bd);background:var(--pre);font-size:12px}.diag-hd{margin-bottom:6px;color:var(--sub)}.diag-pre{margin:0;max-height:130px;overflow:auto;white-space:pre-wrap;word-break:break-word;font:11.5px/1.45 ui-monospace,monospace;color:var(--tx)}.btn{border:0;border-radius:8px;padding:8px 14px;background:var(--btn);color:var(--btx);font:600 12.5px inherit;cursor:pointer}.btn:hover{opacity:.92}</style></head><body><div class="box"><h3 class="ttl">Aplikasi sedang memulai atau belum merespons</h3><p class="dsc">Menunggu layanan aktif di <code style="font-family:ui-monospace,monospace">`+htmlEscapeMinimal(portLabel)+`</code>. Halaman ini akan terbuka otomatis begitu layanan siap.</p>`+diagHTML+`<button class="btn" onclick="location.reload()">Muat Ulang</button></div><script>(function(){var tries=0;function poll(){if(tries>=24)return;tries++;fetch(location.href,{headers:{"X-Reneo-Probe":"1"},cache:"no-store"}).then(function(r){if(r.headers.get("X-Reneo-Proxy-State")==="ready"){location.reload();return}setTimeout(poll,2500)}).catch(function(){setTimeout(poll,3000)})}setTimeout(poll,2000)})()</script></body></html>`)
		},
	}

	proxy.ServeHTTP(w, r)
}

// handleRootAppWebSocketProxy forwards root-level /websockify and /websockify-audio connections
// opened by Web Workers (e.g. jlesage/firefox WEB_AUDIO=1 audio streams) back to the active proxied app.
func (s *Server) handleRootAppWebSocketProxy(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r)
	if u == nil || s.isDemoUser(u) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	loadOwned := func(id int64) *database.InstalledApp {
		if id <= 0 {
			return nil
		}
		cand, err := s.database.GetInstalledApp(id)
		if err != nil || cand == nil {
			return nil
		}
		if cand.UserID != u.ID && !auth.HasRole(u.Role, auth.SuperadminRole) {
			return nil
		}
		return cand
	}
	var app *database.InstalledApp
	if ref := strings.TrimSpace(r.Header.Get("Referer")); ref != "" {
		if refURL, err := url.Parse(ref); err == nil {
			if slug, _, _ := appGatewaySplitPath(refURL.Path); slug != "" {
				app, _ = s.database.GetInstalledAppBySlug(u.ID, slug)
			} else if strings.HasPrefix(refURL.Path, appCatalogProxyPrefix) {
				rest := strings.TrimPrefix(refURL.Path, appCatalogProxyPrefix)
				idPart, _, _ := strings.Cut(rest, "/")
				if appID, pErr := strconv.ParseInt(idPart, 10, 64); pErr == nil {
					app = loadOwned(appID)
				}
			}
		}
	}
	if app == nil {
		if c, err := r.Cookie("reneo_app_ctx"); err == nil {
			if appID, pErr := strconv.ParseInt(strings.TrimSpace(c.Value), 10, 64); pErr == nil {
				app = loadOwned(appID)
			}
		}
	}
	if app == nil {
		http.NotFound(w, r)
		return
	}
	prefix := fmt.Sprintf("%s%d", appCatalogProxyPrefix, app.ID)
	if strings.TrimSpace(app.Slug) != "" {
		prefix = "/app/" + strings.TrimSpace(app.Slug)
	}
	rest := strings.TrimPrefix(r.URL.Path, "/")
	s.serveAppProxy(w, r, u, app, prefix, rest)
}

func isPublicReneoCrmPath(rest string) bool {
	p := "/" + strings.TrimPrefix(strings.TrimSpace(rest), "/")
	return p == "/" ||
		p == "/landing" ||
		strings.HasPrefix(p, "/landing/") ||
		p == "/robots.txt" ||
		p == "/sitemap.xml" ||
		p == "/llms.txt" ||
		p == "/llms-full.txt" ||
		p == "/csat" ||
		strings.HasPrefix(p, "/csat/") ||
		p == "/connect-channel" ||
		strings.HasPrefix(p, "/connect-channel/") ||
		strings.HasPrefix(p, "/api/") ||
		strings.HasPrefix(p, "/assets/") ||
		strings.HasPrefix(p, "/icons/") ||
		p == "/logo.svg" ||
		p == "/manifest.webmanifest" ||
		p == "/favicon.ico" ||
		p == "/favicon.png" ||
		p == "/favicon.svg" ||
		p == "/og-image.png" ||
		p == "/og-image.svg"
}

func (s *Server) enforceAppLicenseNotSuspended(w http.ResponseWriter, r *http.Request, app *database.InstalledApp, rest string) bool {
	if app == nil || s.database == nil || !s.database.IsConnected() {
		return true
	}
	if app.UserID > 0 {
		if owner, err := s.database.GetUserByID(app.UserID); err == nil && (owner == nil || strings.EqualFold(owner.Status, "suspended")) {
			if strings.HasPrefix(rest, "/api/") || strings.HasPrefix(rest, "api/") || strings.Contains(r.Header.Get("Accept"), "application/json") {
				s.writeJSON(w, http.StatusForbidden, jsonResponse{
					"error": "Akun pemilik aplikasi sedang disuspend.",
					"code":  "ACCOUNT_SUSPENDED",
				})
				return false
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`<!doctype html><html lang="id"><head><meta charset="utf-8"><title>Akses Disuspend</title><style>body{font-family:system-ui,-apple-system,sans-serif;background:#f8fafc;color:#0f172a;display:flex;align-items:center;justify-content:center;min-height:100vh;margin:0;padding:24px}main{max-width:440px;background:#fff;border:1px solid #e2e8f0;border-radius:14px;padding:28px;text-align:center}h1{font-size:18px;margin:0 0 8px;color:#be123c}p{font-size:14px;line-height:1.6;color:#475569;margin:0}</style></head><body><main><h1>Akses Aplikasi Disuspend</h1><p>Akun pemilik untuk <strong>` + htmlEscapeMinimal(app.Name) + `</strong> sedang disuspend sehingga aplikasi tidak dapat digunakan.</p></main></body></html>`))
			return false
		}
	}
	if app.CatalogID != "" {
		if lic, licErr := s.database.GetAppLicense(app.UserID, app.CatalogID); licErr == nil && lic != nil && strings.EqualFold(lic.Status, "SUSPENDED") {
			if strings.HasPrefix(rest, "/api/") || strings.HasPrefix(rest, "api/") || strings.Contains(r.Header.Get("Accept"), "application/json") {
				s.writeJSON(w, http.StatusForbidden, jsonResponse{
					"error": "Lisensi aplikasi ini sedang disuspend oleh administrator.",
					"code":  "LICENSE_SUSPENDED",
				})
				return false
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`<!doctype html><html lang="id"><head><meta charset="utf-8"><title>Lisensi Disuspend</title><style>body{font-family:system-ui,-apple-system,sans-serif;background:#f8fafc;color:#0f172a;display:flex;align-items:center;justify-content:center;min-height:100vh;margin:0;padding:24px}main{max-width:440px;background:#fff;border:1px solid #e2e8f0;border-radius:14px;padding:28px;text-align:center}h1{font-size:18px;margin:0 0 8px;color:#be123c}p{font-size:14px;line-height:1.6;color:#475569;margin:0}</style></head><body><main><h1>Lisensi Aplikasi Disuspend</h1><p>Lisensi untuk <strong>` + htmlEscapeMinimal(app.Name) + `</strong> sedang disuspend oleh administrator sehingga aplikasi tidak dapat digunakan. Hubungi administrator untuk mengaktifkan kembali.</p></main></body></html>`))
			return false
		}
	}
	return true
}

func (s *Server) appGatewayProxy() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slug, rest, hasSlash := appGatewaySplitPath(r.URL.Path)
		slug = strings.TrimSpace(slug)
		if slug == "" {
			http.NotFound(w, r)
			return
		}
		if !hasSlash {
			target := "/app/" + slug + "/"
			if r.URL.RawQuery != "" {
				target += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, target, http.StatusMovedPermanently)
			return
		}

		hostOwnerID, hostBlocked, _ := s.hostingHostAccess(normalizeHost(r.Host))
		if hostBlocked {
			if strings.HasPrefix(rest, "api/") || strings.HasPrefix(rest, "/api/") || strings.Contains(r.Header.Get("Accept"), "application/json") {
				s.writeJSON(w, http.StatusForbidden, jsonResponse{"error": "domain akses tidak aktif atau disuspend"})
				return
			}
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		u := s.currentUserRecord(r)
		if u == nil {
			// Strict domain scoping: tenant domains only serve that tenant's apps;
			// the main panel only serves superadmin/admin apps.
			var app *database.InstalledApp
			if hostOwnerID > 0 {
				app, _ = s.database.GetInstalledAppBySlug(hostOwnerID, slug)
			} else {
				app, _ = s.database.GetInstalledAppBySlugForAdmin(slug)
			}
			if app == nil {
				http.NotFound(w, r)
				return
			}
			if !s.enforceAppLicenseNotSuspended(w, r, app, rest) {
				return
			}
			// Allow public CSAT rating link and public CRM landing/auth endpoints for Reneo CRM, or public village portal for Reneo SIDesa without panel login
			if (app.CatalogID == "reneo-crm" && isPublicReneoCrmPath(rest)) || app.CatalogID == "reneo-sidesa" {
				s.serveAppProxy(w, r, nil, app, "/app/"+slug, rest)
				return
			}
			// Unauthenticated browser navigation: redirect to login with redirect parameter
			isHTML := strings.Contains(r.Header.Get("Accept"), "text/html") || r.Header.Get("Sec-Fetch-Dest") == "document"
			if (r.Method == http.MethodGet || r.Method == http.MethodHead) && isHTML {
				targetURI := r.URL.RequestURI()
				http.Redirect(w, r, "/login?redirect="+url.QueryEscape(targetURI), http.StatusFound)
				return
			}
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		if s.isDemoUser(u) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		var app *database.InstalledApp
		var err error
		isSharedMultiTenantCrm := false
		if hostOwnerID > 0 {
			app, err = s.database.GetInstalledAppBySlug(hostOwnerID, slug)
		} else {
			app, err = s.database.GetInstalledAppBySlug(u.ID, slug)
			if (app == nil || err != nil) && (auth.IsSuperAdmin(u.Role) || auth.IsAdmin(u.Role)) {
				app, _ = s.database.GetInstalledAppBySlugForAdmin(slug)
			}
		}
		if app == nil {
			if shared := s.resolveSharedReneoCrmApp(); shared != nil && strings.EqualFold(shared.Slug, slug) {
				app = shared
				isSharedMultiTenantCrm = true
			} else if shared := s.resolveSharedReneoSidesaApp(); shared != nil && strings.EqualFold(shared.Slug, slug) {
				app = shared
				isSharedMultiTenantCrm = true
			}
		}
		if app == nil {
			http.NotFound(w, r)
			return
		}
		if !isSharedMultiTenantCrm && app.UserID != u.ID && !s.ownerScopeFor(u).has(app.UserID) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if !s.enforceAppLicenseNotSuspended(w, r, app, rest) {
			return
		}

		s.serveAppProxy(w, r, u, app, "/app/"+slug, rest)
	})
}

func (s *Server) appCatalogProxy() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := userFromCtx(r)
		if u == nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if s.isDemoUser(u) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		idStr, rest := appCatalogSplitPath(r.URL.Path)
		appID, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil || appID <= 0 {
			http.NotFound(w, r)
			return
		}
		app, err := s.database.GetInstalledApp(appID)
		if err != nil || app == nil {
			http.NotFound(w, r)
			return
		}
		if app.UserID != u.ID && !s.ownerScopeFor(u).has(app.UserID) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if !s.enforceAppLicenseNotSuspended(w, r, app, rest) {
			return
		}
		if r.URL.Path == appCatalogProxyPrefix+idStr {
			http.Redirect(w, r, appCatalogProxyPrefix+idStr+"/", http.StatusPermanentRedirect)
			return
		}

		s.serveAppProxy(w, r, u, app, appCatalogProxyPrefix+idStr, rest)
	})
}

func htmlEscapeMinimal(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;", "'", "&#39;")
	return r.Replace(s)
}

func upsertSliceEnvVar(env []docker.EnvVar, key, val string) []docker.EnvVar {
	for i := range env {
		if strings.EqualFold(strings.TrimSpace(env[i].Key), key) {
			env[i].Value = val
			return env
		}
	}
	return append(env, docker.EnvVar{Key: key, Value: val})
}

var composeEnvHeaderRe = regexp.MustCompile(`^([ \t]*)environment[ \t]*:[ \t]*(\{\}|\[\])?[ \t]*(?:#.*)?$`)

func yamlComposeScalar(value string) string {
	escaped := strings.ReplaceAll(value, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	escaped = strings.ReplaceAll(escaped, "\r\n", `\n`)
	escaped = strings.ReplaceAll(escaped, "\n", `\n`)
	return `"` + escaped + `"`
}

func formatListComposeEnvEntry(key, val string) string {
	if val != "" && !strings.ContainsAny(val, " \t\r\n#\"'{}[]&*!|>%@`") {
		return key + "=" + val
	}
	return yamlComposeScalar(key + "=" + val)
}

func parseComposeEnvListEntry(trimmed string) (key, val string, ok bool) {
	if trimmed != "-" && !strings.HasPrefix(trimmed, "- ") && !strings.HasPrefix(trimmed, "-\t") {
		return "", "", false
	}
	raw := strings.TrimSpace(trimmed[1:])
	if len(raw) >= 2 && ((raw[0] == '"' && raw[len(raw)-1] == '"') || (raw[0] == '\'' && raw[len(raw)-1] == '\'')) {
		raw = raw[1 : len(raw)-1]
	}
	eq := strings.IndexByte(raw, '=')
	if eq <= 0 {
		return "", "", false
	}
	k := strings.TrimSpace(raw[:eq])
	if k == "" || strings.ContainsAny(k, " \t") {
		return "", "", false
	}
	v := strings.TrimSpace(raw[eq+1:])
	if len(v) >= 2 && ((v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'')) {
		v = v[1 : len(v)-1]
	}
	return k, v, true
}

func parseComposeEnvMapEntry(trimmed string) (key string, ok bool) {
	if strings.HasPrefix(trimmed, "-") {
		return "", false
	}
	colon := strings.IndexByte(trimmed, ':')
	if colon <= 0 {
		return "", false
	}
	k := strings.Trim(strings.TrimSpace(trimmed[:colon]), `"'`)
	if k == "" || strings.ContainsAny(k, " \t") {
		return "", false
	}
	return k, true
}

func findComposeEnvBlockBounds(lines []string, start int, envIndent string) (end int, mapCount, listCount int, childIndent string) {
	end = start + 1
	for j := start + 1; j < len(lines); j++ {
		t := strings.TrimSpace(lines[j])
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		ind := lines[j][:len(lines[j])-len(strings.TrimLeft(lines[j], " \t"))]
		isList := t == "-" || strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "-\t")
		if len(ind) > len(envIndent) || (len(ind) == len(envIndent) && isList) {
			end = j + 1
			if childIndent == "" {
				childIndent = ind
			}
			if isList {
				listCount++
			} else if _, isMap := parseComposeEnvMapEntry(t); isMap {
				mapCount++
				if mapCount == 1 {
					childIndent = ind
				}
			}
			continue
		}
		break
	}
	if childIndent == "" {
		childIndent = envIndent + "  "
	}
	return end, mapCount, listCount, childIndent
}

// normalizeComposeEnvBlocks repairs mixed YAML mapping + sequence entries inside any `environment:`
// block (such as `- KEY=VAL` lines previously injected into a `KEY: "val"` map block).
func normalizeComposeEnvBlocks(composeYAML string) (string, bool) {
	normalized := strings.ReplaceAll(composeYAML, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	changed := false

	for i := 0; i < len(lines); i++ {
		m := composeEnvHeaderRe.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		envIndent := m[1]
		end, mapCount, listCount, mapIndent := findComposeEnvBlockBounds(lines, i, envIndent)
		if mapCount > 0 && listCount > 0 {
			for j := i + 1; j < end; j++ {
				t := strings.TrimSpace(lines[j])
				if k, v, ok := parseComposeEnvListEntry(t); ok {
					lines[j] = mapIndent + k + ": " + yamlComposeScalar(v)
					changed = true
				}
			}
		}
		i = end - 1
	}

	if !changed {
		return composeYAML, false
	}
	return strings.Join(lines, "\n"), true
}

func upsertComposeEnvVar(composeYAML, key, val string) string {
	normalized := strings.ReplaceAll(composeYAML, "\r\n", "\n")
	if healed, changed := normalizeComposeEnvBlocks(normalized); changed {
		normalized = healed
	}
	lines := strings.Split(normalized, "\n")

	for i := 0; i < len(lines); i++ {
		m := composeEnvHeaderRe.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		envIndent := m[1]
		inlineVal := strings.TrimSpace(m[2])
		end, mapCount, listCount, itemIndent := findComposeEnvBlockBounds(lines, i, envIndent)
		useList := inlineVal == "[]" || (mapCount == 0 && listCount > 0)

		if inlineVal == "{}" || inlineVal == "[]" {
			lines[i] = envIndent + "environment:"
		}

		for j := i + 1; j < end; j++ {
			t := strings.TrimSpace(lines[j])
			if t == "" || strings.HasPrefix(t, "#") {
				continue
			}
			lineInd := lines[j][:len(lines[j])-len(strings.TrimLeft(lines[j], " \t"))]
			if k, _, ok := parseComposeEnvListEntry(t); ok && k == key {
				if useList {
					lines[j] = lineInd + "- " + formatListComposeEnvEntry(key, val)
				} else {
					lines[j] = itemIndent + key + ": " + yamlComposeScalar(val)
				}
				return strings.Join(lines, "\n")
			}
			if k, ok := parseComposeEnvMapEntry(t); ok && k == key {
				if useList {
					lines[j] = itemIndent + "- " + formatListComposeEnvEntry(key, val)
				} else {
					lines[j] = lineInd + key + ": " + yamlComposeScalar(val)
				}
				return strings.Join(lines, "\n")
			}
		}

		newLine := itemIndent + key + ": " + yamlComposeScalar(val)
		if useList {
			newLine = itemIndent + "- " + formatListComposeEnvEntry(key, val)
		}
		updated := make([]string, 0, len(lines)+1)
		updated = append(updated, lines[:end]...)
		updated = append(updated, newLine)
		updated = append(updated, lines[end:]...)
		return strings.Join(updated, "\n")
	}

	// No environment section exists; inject a mapping block right after the first service image line.
	for i, line := range lines {
		if sub := composeImageLineRe.FindStringSubmatch(line); len(sub) == 3 {
			svcIndent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
			envBlock := []string{
				svcIndent + "environment:",
				svcIndent + "  " + key + ": " + yamlComposeScalar(val),
			}
			updated := make([]string, 0, len(lines)+2)
			updated = append(updated, lines[:i+1]...)
			updated = append(updated, envBlock...)
			updated = append(updated, lines[i+1:]...)
			return strings.Join(updated, "\n")
		}
	}
	return normalized
}

func (s *Server) handleAppCatalogLicense(w http.ResponseWriter, r *http.Request) {
	catalogID := r.PathValue("catalogId")
	if catalogID == "" {
		catalogID = "reneo-crm"
	}

	userID, appID, authenticated := s.resolveLicenseAppActor(r, catalogID)
	serverHost, _ := os.Hostname()
	serverHost = strings.TrimSpace(serverHost)

	var publicUrls []string
	var allowedHosts []string
	if authenticated && userID > 0 {
		publicUrls = s.collectAppPublicUrls(userID, catalogID, appID)
		allowedHosts = s.collectAllowedAppHosts(userID, catalogID, appID, normalizeHost(r.Host))
	}

	if authenticated && userID > 0 && s.database != nil && s.database.IsConnected() {
		queryEmail := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("email")))
		isSuperadminBypass := false
		if queryEmail != "" {
			if u, uErr := s.database.GetUserByEmail(queryEmail); uErr == nil && u != nil && strings.EqualFold(u.Role, "superadmin") && !strings.EqualFold(u.Status, "suspended") {
				isSuperadminBypass = true
			}
		} else {
			if u, uErr := s.database.GetUserByID(userID); uErr == nil && u != nil && strings.EqualFold(u.Role, "superadmin") && !strings.EqualFold(u.Status, "suspended") {
				isSuperadminBypass = true
			}
		}

		if isSuperadminBypass {
			now := time.Now()
			exp := now.AddDate(10, 0, 0)
			unlimitedFeatures := json.RawMessage(`{"unlimitedBroadcast":true,"maxBroadcastPerMonth":0,"unlimitedContacts":true,"maxContacts":0,"birthdayBot":true,"liveChat":true,"multiSession":true,"maxSessions":100,"multiAgent":true,"maxAgents":100,"maxUsers":100,"maxTemplates":0,"customRoles":true,"omnichannel":true,"maxChannels":0,"scheduledPosts":true,"autoReply":true,"aiAgent":true,"mcpTools":true,"exportReports":true,"wahaSync":true,"apiAccess":true,"supportPriority":"vip","maxStorageMb":1048576,"maxAttachmentSizeMb":250}`)
			s.writeJSON(w, http.StatusOK, jsonResponse{
				"ok":                 true,
				"authenticated":      true,
				"reneoVerified":      true,
				"isSuperadminBypass": true,
				"serverHostname":     serverHost,
				"catalogId":          catalogID,
				"status":             "ACTIVE",
				"plan":               "Superadmin Hosting",
				"planSlug":           "superadmin-unlimited",
				"period":             "annual",
				"priceAmount":        0,
				"startedAt":          now.Format(time.RFC3339),
				"expiresAt":          exp.Format(time.RFC3339),
				"daysRemaining":      3650,
				"daysLeft":           3650,
				"isExpired":          false,
				"isSuspended":        false,
				"licenseKey":         "RN-SUPERADMIN-HOSTING",
				"billingUrl":         "/hosting",
				"features":           unlimitedFeatures,
				"publicUrls":         publicUrls,
				"allowedHosts":       allowedHosts,
			})
			return
		}

		if queryEmail == "" {
			lic, err := s.database.GetAppLicense(userID, catalogID)
			if err == nil && lic != nil {
				isSuspended := strings.EqualFold(lic.Status, "SUSPENDED")
				isLocked := lic.IsExpired || isSuspended
				features := lic.Features
				if isLocked {
					features = json.RawMessage(`{"unlimitedBroadcast":false,"maxBroadcastPerMonth":0,"birthdayBot":false,"liveChat":false,"multiSession":false,"maxSessions":0,"multiAgent":false,"maxAgents":0,"maxContacts":0,"maxTemplates":0,"customRoles":false,"omnichannel":false,"maxChannels":0,"scheduledPosts":false,"autoReply":false,"aiAgent":false,"mcpTools":false,"exportReports":false,"wahaSync":false,"apiAccess":false}`)
				}
				s.writeJSON(w, http.StatusOK, jsonResponse{
					"ok":             true,
					"authenticated":  true,
					"reneoVerified":  true,
					"serverHostname": serverHost,
					"catalogId":      lic.CatalogID,
					"status":         lic.Status,
					"plan":           lic.PlanName,
					"period":         lic.Period,
					"priceAmount":    lic.PriceAmount,
					"startedAt":      lic.StartedAt,
					"expiresAt":      lic.ExpiresAt,
					"daysRemaining":  lic.DaysLeft,
					"daysLeft":       lic.DaysLeft,
					"isExpired":      isLocked,
					"isSuspended":    isSuspended,
					"licenseKey":     lic.LicenseKey,
					"billingUrl":     "/hosting",
					"features":       features,
					"publicUrls":     publicUrls,
					"allowedHosts":   allowedHosts,
				})
				return
			}
		}
	}

	now := time.Now()
	resp := jsonResponse{
		"ok":            true,
		"authenticated": authenticated,
		"reneoVerified": authenticated,
		"catalogId":     catalogID,
		"status":        "UNLICENSED",
		"plan":          "Belum Diaktivasi",
		"period":        "monthly",
		"expiresAt":     now.Format(time.RFC3339),
		"daysRemaining": 0,
		"daysLeft":      0,
		"isExpired":     true,
		"licenseKey":    "",
		"billingUrl":    "/hosting",
		"features": map[string]any{
			"unlimitedBroadcast":   false,
			"maxBroadcastPerMonth": 0,
			"birthdayBot":          false,
			"liveChat":             false,
			"multiSession":         false,
			"maxSessions":          0,
			"multiAgent":           false,
			"maxAgents":            0,
			"maxContacts":          0,
			"maxTemplates":         0,
			"customRoles":          false,
			"omnichannel":          false,
			"maxChannels":          0,
			"scheduledPosts":       false,
			"autoReply":            false,
			"aiAgent":              false,
			"mcpTools":             false,
			"exportReports":        false,
			"wahaSync":             false,
			"apiAccess":            false,
		},
	}
	if authenticated {
		resp["serverHostname"] = serverHost
		resp["publicUrls"] = publicUrls
		resp["allowedHosts"] = allowedHosts
	}
	s.writeJSON(w, http.StatusOK, resp)
}

func (s *Server) mergeAllowedAppHostCSV(existingCSV string, userID int64, catalogID string, appID int64, extras ...string) string {
	seen := map[string]struct{}{}
	out := make([]string, 0)
	addHost := func(raw string) {
		h := strings.TrimSpace(strings.ToLower(raw))
		h = strings.TrimPrefix(strings.TrimPrefix(h, "https://"), "http://")
		if idx := strings.Index(h, "/"); idx >= 0 {
			h = h[:idx]
		}
		h = normalizeHost(h)
		if h == "" || h == "*" {
			return
		}
		if _, ok := seen[h]; ok {
			return
		}
		seen[h] = struct{}{}
		out = append(out, h)
	}
	for _, part := range strings.Split(existingCSV, ",") {
		addHost(part)
	}
	for _, h := range s.collectAllowedAppHosts(userID, catalogID, appID, extras...) {
		addHost(h)
	}
	return strings.Join(out, ",")
}

func (s *Server) collectAllowedAppHosts(userID int64, catalogID string, appID int64, extras ...string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0)
	add := func(raw string) {
		h := strings.TrimSpace(strings.ToLower(raw))
		if h == "" || h == "*" {
			return
		}
		h = strings.TrimPrefix(strings.TrimPrefix(h, "https://"), "http://")
		if idx := strings.Index(h, "/"); idx >= 0 {
			h = h[:idx]
		}
		h = normalizeHost(h)
		if h == "" || h == "*" {
			return
		}
		if _, ok := seen[h]; ok {
			return
		}
		seen[h] = struct{}{}
		out = append(out, h)
	}

	if hostName, err := os.Hostname(); err == nil {
		add(hostName)
		if dot := strings.Index(hostName, "."); dot > 0 {
			add(hostName[:dot])
		}
	}
	if pubURL := strings.TrimSpace(runtimepath.Getenv("PUBLIC_URL")); pubURL != "" {
		if parsed, err := url.Parse(pubURL); err == nil && parsed.Host != "" {
			add(parsed.Host)
		} else {
			add(pubURL)
		}
	}
	for _, h := range s.allowedHosts() {
		add(h)
	}
	for _, o := range s.allowedOrigins() {
		if parsed, err := url.Parse(strings.TrimSpace(o)); err == nil && parsed.Host != "" {
			add(parsed.Host)
		} else {
			add(o)
		}
	}
	if bd := strings.TrimSpace(strings.ToLower(s.cfg.BaseDomain)); bd != "" {
		add(bd)
		if !strings.HasPrefix(bd, "*.") {
			add("*." + bd)
		}
	}
	for _, ex := range extras {
		add(ex)
	}
	for _, u := range s.collectAppPublicUrls(userID, catalogID, appID) {
		if parsed, err := url.Parse(u); err == nil && parsed.Host != "" {
			add(parsed.Host)
		}
	}
	for host, route := range s.publicRoutesSnapshot() {
		if route.Kind == publicproxy.KindPanel || strings.Contains(host, ".") {
			add(host)
		}
	}
	if s.database != nil && s.database.IsConnected() && userID > 0 {
		if tunnels, _, err := s.database.ListTunnelsFiltered(userID, "", 500, 0); err == nil {
			for _, t := range tunnels {
				add(t.CFHostname)
			}
		}
	}
	return out
}

func (s *Server) collectAppPublicUrls(userID int64, catalogID string, appID int64) []string {
	if s.database == nil || !s.database.IsConnected() || userID <= 0 {
		return nil
	}
	slug := catalogID
	ownerID := userID
	if apps, err := s.database.ListInstalledApps(userID); err == nil {
		for _, app := range apps {
			if appID > 0 && app.ID == appID && strings.TrimSpace(app.Slug) != "" {
				slug = strings.TrimSpace(app.Slug)
				ownerID = app.UserID
				break
			}
			if appID == 0 && app.CatalogID == catalogID && strings.TrimSpace(app.Slug) != "" {
				slug = strings.TrimSpace(app.Slug)
				ownerID = app.UserID
				break
			}
		}
	}
	seen := map[string]struct{}{}
	out := []string{}
	add := func(raw string) {
		raw = strings.TrimRight(strings.TrimSpace(raw), "/")
		if raw == "" {
			return
		}
		if _, ok := seen[raw]; ok {
			return
		}
		seen[raw] = struct{}{}
		out = append(out, raw)
	}
	if subs, err := s.database.ListHostingSubdomains(ownerID); err == nil {
		for _, sub := range subs {
			host := strings.TrimSpace(sub.Hostname)
			if host == "" || strings.EqualFold(sub.Status, "suspended") {
				continue
			}
			add("https://" + host + "/app/" + slug)
		}
	}
	if customDomains, err := s.database.ListHostingCustomDomains(ownerID); err == nil {
		for _, dom := range customDomains {
			host := strings.TrimSpace(dom.Hostname)
			if host == "" || strings.EqualFold(dom.Status, "suspended") || strings.EqualFold(dom.Status, "disabled") {
				continue
			}
			add("https://" + host + "/app/" + slug)
		}
	}
	return out
}
