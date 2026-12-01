package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type User struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Protocol string `json:"protocol"`
	Port     int    `json:"port"`
	Secret   string `json:"secret"`
	Enabled  bool   `json:"enabled"`
	Created  string `json:"created"`
}

type App struct {
	mu       sync.Mutex
	users    []User
	dataFile string
	config   string
	cert     string
	key      string
	host     string
	adminU   string
	adminP   string
	base     string
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func randomHex(n int) string {
	b := make([]byte, n)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func uuid() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	h := hex.EncodeToString(b)
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}
func (a *App) load() {
	b, e := os.ReadFile(a.dataFile)
	if e == nil {
		_ = json.Unmarshal(b, &a.users)
	}
	if a.users == nil {
		a.users = []User{}
	}
}
func (a *App) save() error {
	b, e := json.MarshalIndent(a.users, "", "  ")
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(a.dataFile), 0700); e != nil {
		return e
	}
	tmp := a.dataFile + ".tmp"
	if e = os.WriteFile(tmp, b, 0600); e != nil {
		return e
	}
	return os.Rename(tmp, a.dataFile)
}
func (a *App) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, ok := r.BasicAuth()
		if !ok || subtle.ConstantTimeCompare([]byte(u), []byte(a.adminU)) != 1 || subtle.ConstantTimeCompare([]byte(p), []byte(a.adminP)) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="PAYA VPN PANEL"`)
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
func (a *App) rebuild() error {
	type Inbound map[string]any
	inbounds := []Inbound{}
	for _, u := range a.users {
		if !u.Enabled {
			continue
		}
		base := Inbound{"type": u.Protocol, "tag": u.ID, "listen": "::", "listen_port": u.Port}
		switch u.Protocol {
		case "vless":
			base["users"] = []any{map[string]any{"name": u.Name, "uuid": u.Secret, "flow": ""}}
			base["tls"] = map[string]any{"enabled": true, "certificate_path": a.cert, "key_path": a.key}
		case "vmess":
			base["users"] = []any{map[string]any{"name": u.Name, "uuid": u.Secret, "alter_id": 0, "security": "auto"}}
			base["tls"] = map[string]any{"enabled": true, "certificate_path": a.cert, "key_path": a.key}
		case "trojan":
			base["users"] = []any{map[string]any{"name": u.Name, "password": u.Secret}}
			base["tls"] = map[string]any{"enabled": true, "certificate_path": a.cert, "key_path": a.key}
		case "shadowsocks":
			base["method"] = "aes-128-gcm"
			base["password"] = u.Secret
		case "hysteria2":
			base["users"] = []any{map[string]any{"name": u.Name, "password": u.Secret}}
			base["tls"] = map[string]any{"enabled": true, "certificate_path": a.cert, "key_path": a.key}
		case "tuic":
			base["users"] = []any{map[string]any{"name": u.Name, "uuid": u.Secret, "password": u.Secret}}
			base["congestion_control"] = "bbr"
			base["tls"] = map[string]any{"enabled": true, "certificate_path": a.cert, "key_path": a.key}
		case "anytls":
			base["users"] = []any{map[string]any{"name": u.Name, "password": u.Secret}}
			base["tls"] = map[string]any{"enabled": true, "certificate_path": a.cert, "key_path": a.key}
		case "socks", "http":
			base["users"] = []any{map[string]any{"username": u.Name, "password": u.Secret}}
		default:
			return fmt.Errorf("unsupported protocol %q", u.Protocol)
		}
		inbounds = append(inbounds, base)
	}
	cfg := map[string]any{
		"log":       map[string]any{"level": "info", "timestamp": true},
		"inbounds":  inbounds,
		"outbounds": []any{map[string]any{"type": "direct", "tag": "direct"}},
		"route":     map[string]any{"final": "direct"},
	}
	b, e := json.MarshalIndent(cfg, "", "  ")
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(a.config), 0750); e != nil {
		return e
	}
	tmp := a.config + ".tmp"
	if e = os.WriteFile(tmp, b, 0600); e != nil {
		return e
	}
	if e = os.Rename(tmp, a.config); e != nil {
		return e
	}
	if _, e = exec.LookPath("sing-box"); e == nil {
		out, err := exec.Command("sing-box", "check", "-c", a.config).CombinedOutput()
		if err != nil {
			return fmt.Errorf("sing-box config check failed: %s %w", strings.TrimSpace(string(out)), err)
		}
		for _, u := range a.users {
			if !u.Enabled {
				continue
			}
			proto := "tcp"
			if u.Protocol == "hysteria2" || u.Protocol == "tuic" {
				proto = "udp"
			}
			_ = exec.Command("ufw", "allow", fmt.Sprintf("%d/%s", u.Port, proto)).Run()
		}
		_ = exec.Command("systemctl", "restart", "sing-box").Run()
	}
	return nil
}
func (a *App) handleUsers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.mu.Lock()
		defer a.mu.Unlock()
		// Never expose credentials in the list endpoint.
		out := make([]map[string]any, 0, len(a.users))
		for _, u := range a.users {
			out = append(out, map[string]any{"id": u.ID, "name": u.Name, "protocol": u.Protocol, "port": u.Port, "enabled": u.Enabled, "created": u.Created})
		}
		writeJSON(w, out)
	case http.MethodPost:
		var in struct {
			Name, Protocol string
			Port           int
		}
		if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&in); e != nil {
			http.Error(w, "Invalid JSON", 400)
			return
		}
		in.Name = strings.TrimSpace(in.Name)
		allowed := map[string]bool{"vless": true, "vmess": true, "trojan": true, "shadowsocks": true, "hysteria2": true, "tuic": true, "anytls": true, "socks": true, "http": true}
		if in.Name == "" || len(in.Name) > 48 || !allowed[in.Protocol] || in.Port < 1024 || in.Port > 65535 {
			http.Error(w, "Name, supported protocol, or port is invalid", 400)
			return
		}
		if in.Protocol == "vless" || in.Protocol == "vmess" || in.Protocol == "trojan" || in.Protocol == "hysteria2" || in.Protocol == "tuic" || in.Protocol == "anytls" {
			if _, e := os.Stat(a.cert); e != nil {
				http.Error(w, "TLS certificate missing. Configure TLS_CERT and TLS_KEY first.", 400)
				return
			}
			if _, e := os.Stat(a.key); e != nil {
				http.Error(w, "TLS private key missing.", 400)
				return
			}
		}
		if !portAvailable(in.Port, in.Protocol) {
			http.Error(w, "Port is already in use", 409)
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		for _, u := range a.users {
			if u.Port == in.Port {
				http.Error(w, "Port already assigned", 409)
				return
			}
		}
		secret := randomHex(16)
		if in.Protocol == "vless" || in.Protocol == "vmess" || in.Protocol == "tuic" {
			secret = uuid()
		}
		u := User{ID: randomHex(6), Name: in.Name, Protocol: in.Protocol, Port: in.Port, Secret: secret, Enabled: true, Created: time.Now().UTC().Format(time.RFC3339)}
		a.users = append(a.users, u)
		if e := a.save(); e != nil {
			http.Error(w, e.Error(), 500)
			return
		}
		if e := a.rebuild(); e != nil {
			a.users = a.users[:len(a.users)-1]
			_ = a.save()
			http.Error(w, e.Error(), 500)
			return
		}
		writeJSON(w, map[string]any{"user": map[string]any{"id": u.ID, "name": u.Name, "protocol": u.Protocol, "port": u.Port, "enabled": u.Enabled}, "secret": u.Secret, "server": a.host})
	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		a.mu.Lock()
		defer a.mu.Unlock()
		idx := -1
		for i, u := range a.users {
			if u.ID == id {
				idx = i
				break
			}
		}
		if idx < 0 {
			http.NotFound(w, r)
			return
		}
		old := a.users[idx]
		a.users = append(a.users[:idx], a.users[idx+1:]...)
		if e := a.save(); e != nil {
			http.Error(w, e.Error(), 500)
			return
		}
		if e := a.rebuild(); e != nil {
			a.users = append(a.users, old)
			_ = a.save()
			http.Error(w, e.Error(), 500)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	default:
		http.Error(w, "Method not allowed", 405)
	}
}
func portAvailable(p int, protocol string) bool {
	network := "tcp"
	if protocol == "hysteria2" || protocol == "tuic" {
		network = "udp"
	}
	l, e := net.Listen(network, fmt.Sprintf(":%d", p))
	if e != nil {
		return false
	}
	_ = l.Close()
	return true
}
func main() {
	base := strings.TrimRight(env("BASE_PATH", "/paya"), "/")
	if base == "" {
		base = "/paya"
	}
	a := &App{dataFile: env("DATA_FILE", "/var/lib/paya-vpn/users.json"), config: env("SINGBOX_CONFIG", "/etc/sing-box/config.json"), cert: env("TLS_CERT", "/etc/letsencrypt/live/CHANGE_ME/fullchain.pem"), key: env("TLS_KEY", "/etc/letsencrypt/live/CHANGE_ME/privkey.pem"), host: env("PUBLIC_HOST", "YOUR_DOMAIN"), adminU: env("ADMIN_USER", "paya"), adminP: env("ADMIN_PASSWORD", "")}
	if a.adminP == "" {
		log.Fatal("ADMIN_PASSWORD is required")
	}
	a.load()
	mux := http.NewServeMux()
	mux.HandleFunc(base+"/api/users", a.handleUsers)
	mux.HandleFunc(base+"/api/status", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"app": "PAYA VPN PANEL", "singbox": exec.Command("systemctl", "is-active", "sing-box").Run() == nil, "time": time.Now().UTC()})
	})
	mux.Handle(base+"/", http.StripPrefix(base+"/", http.FileServer(http.Dir(env("WEB_DIR", "/opt/paya-vpn/web")))))
	addr := env("LISTEN_ADDR", "0.0.0.0") + ":" + env("PANEL_PORT", "8088")
	s := &http.Server{Addr: addr, Handler: a.auth(mux), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("PAYA VPN PANEL listening on %s%s/", addr, base)
	log.Fatal(s.ListenAndServe())
}
