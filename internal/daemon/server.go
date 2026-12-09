package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Abdo30004/agy-discord/internal/config"
	"github.com/Abdo30004/agy-discord/internal/hook"
	"github.com/Abdo30004/agy-discord/internal/ipc"
)

// StatusResponse is returned by GET /status on the daemon.
type StatusResponse struct {
	PID              int           `json:"pid"`
	ListenAddr       string        `json:"listenAddr"`
	Enabled          bool          `json:"enabled"`
	ClientConfigured bool          `json:"clientConfigured"`
	DiscordConnected bool          `json:"discordConnected"`
	DiscordError     string        `json:"discordError,omitempty"`
	ActiveActivity   *ipc.Activity `json:"activeActivity,omitempty"`
	Sessions         []Session     `json:"sessions"`
}

// Server coordinates incoming hook events and Discord Rich Presence updates.
type Server struct {
	cfg        config.Config
	configPath string
	registry   *Registry
	ipc        *ipc.Client
	logger     *log.Logger

	notifyCh chan struct{}
	stopCh   chan struct{}
	stopOnce sync.Once

	mu           sync.Mutex
	lastActivity time.Time
	lastSentAt   time.Time
}

// NewServer constructs a daemon Server.
func NewServer(cfg config.Config, logger *log.Logger) *Server {
	return NewServerWithConfigPath(cfg, "", logger)
}

// NewServerWithConfigPath constructs a daemon Server that reloads config from configPath.
func NewServerWithConfigPath(cfg config.Config, configPath string, logger *log.Logger) *Server {
	if logger == nil {
		logger = log.New(io.Discard, "", 0)
	}
	return &Server{
		cfg:        cfg,
		configPath: configPath,
		registry:   NewRegistry(),
		ipc:        ipc.NewClient(cfg.ClientID),
		logger:     logger,
		notifyCh:   make(chan struct{}, 1),
		stopCh:     make(chan struct{}),
	}
}

// Run starts the HTTP listener and Discord IPC sync loop until ctx is cancelled,
// /shutdown is called, or the daemon idle TTL expires with zero sessions.
func (s *Server) Run(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.cfg.ListenAddr)
	if err != nil {
		return err
	}
	defer ln.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/status", s.handleStatus)
	mux.HandleFunc("/event", s.handleEvent)
	mux.HandleFunc("/reload", s.handleReload)
	mux.HandleFunc("/shutdown", s.handleShutdown)

	httpSrv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 2 * time.Second,
	}

	s.mu.Lock()
	s.lastActivity = time.Now()
	s.mu.Unlock()

	errCh := make(chan error, 1)
	go func() {
		if err := httpSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	go s.syncLoop(ctx)

	select {
	case <-ctx.Done():
	case <-s.stopCh:
	case err := <-errCh:
		if err != nil {
			return err
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)

	// Clear presence with a short bound so a slow Discord pipe cannot delay exit;
	// closing the pipe also clears Rich Presence in Discord.
	cleared := make(chan struct{})
	go func() {
		_ = s.ipc.ClearActivity()
		_ = s.ipc.Close()
		close(cleared)
	}()
	select {
	case <-cleared:
	case <-time.After(500 * time.Millisecond):
	}
	return nil
}

func (s *Server) triggerStop() {
	s.stopOnce.Do(func() {
		close(s.stopCh)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":  true,
		"pid": os.Getpid(),
	})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	cfg := s.cfg
	s.mu.Unlock()

	resp := StatusResponse{
		PID:              os.Getpid(),
		ListenAddr:       cfg.ListenAddr,
		Enabled:          cfg.Enabled,
		ClientConfigured: cfg.ClientID != "",
		DiscordConnected: s.ipc.Connected(),
		DiscordError:     s.ipc.LastError(),
		ActiveActivity:   s.registry.BuildActivity(cfg),
		Sessions:         s.registry.Snapshot(),
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var ev hook.SanitizedEvent
	if err := json.NewDecoder(io.LimitReader(r.Body, 256*1024)).Decode(&ev); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	now := time.Now()
	s.mu.Lock()
	s.lastActivity = now
	s.mu.Unlock()

	immediate := s.registry.Apply(ev, now)
	s.scheduleSync(immediate)

	writeJSON(w, http.StatusAccepted, map[string]any{"accepted": true})
}

func (s *Server) handleReload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cfg, err := config.Load(s.configPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.mu.Lock()
	cfg.ListenAddr = s.cfg.ListenAddr
	s.cfg = cfg
	s.mu.Unlock()

	s.ipc.SetClientID(cfg.ClientID)
	s.scheduleSync(true)

	writeJSON(w, http.StatusOK, map[string]any{
		"reloaded":         true,
		"clientConfigured": cfg.ClientID != "",
	})
}

func (s *Server) handleShutdown(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"stopping": true})
	go s.triggerStop()
}

func (s *Server) scheduleSync(immediate bool) {
	if immediate {
		s.mu.Lock()
		s.lastSentAt = time.Time{}
		s.mu.Unlock()
	}
	select {
	case s.notifyCh <- struct{}{}:
	default:
	}
}

func (s *Server) syncLoop(ctx context.Context) {
	reapTicker := time.NewTicker(5 * time.Second)
	defer reapTicker.Stop()

	var debounceTimer *time.Timer
	var debounceCh <-chan time.Time

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopCh:
			return
		case <-s.notifyCh:
			s.mu.Lock()
			elapsed := time.Since(s.lastSentAt)
			debounce := s.cfg.DebounceWindow()
			s.mu.Unlock()

			if elapsed >= debounce {
				s.flushPresence()
				if debounceTimer != nil {
					debounceTimer.Stop()
					debounceCh = nil
				}
			} else if debounceCh == nil {
				wait := debounce - elapsed
				debounceTimer = time.NewTimer(wait)
				debounceCh = debounceTimer.C
			}
		case <-debounceCh:
			debounceCh = nil
			s.flushPresence()
		case now := <-reapTicker.C:
			s.mu.Lock()
			staleTTL := s.cfg.SessionStaleTTL()
			dropTTL := s.cfg.SessionDropTTL()
			idleTTL := s.cfg.DaemonIdleTTL()
			s.mu.Unlock()

			changed, total := s.registry.Reap(now, staleTTL, dropTTL)
			if changed {
				s.flushPresence()
			}
			if total == 0 {
				s.mu.Lock()
				idleFor := now.Sub(s.lastActivity)
				s.mu.Unlock()
				if idleFor >= idleTTL {
					s.logger.Printf("daemon idle for %s with zero sessions; exiting", idleFor)
					s.triggerStop()
					return
				}
			}
		}
	}
}

func (s *Server) flushPresence() {
	s.mu.Lock()
	cfg := s.cfg
	s.lastSentAt = time.Now()
	s.mu.Unlock()

	act := s.registry.BuildActivity(cfg)
	if cfg.ClientID == "" {
		return
	}
	if !cfg.Enabled || act == nil {
		if err := s.ipc.ClearActivity(); err != nil {
			s.logger.Printf("clear activity: %v", err)
		}
		return
	}
	if err := s.ipc.SetActivity(act); err != nil {
		s.logger.Printf("set activity: %v", err)
	}
}

// OpenLogger opens the daemon's rotating-safe append log inside DataDir.
func OpenLogger() (*log.Logger, func(), error) {
	dataDir, err := config.DataDir()
	if err != nil {
		return log.New(io.Discard, "", 0), func() {}, err
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return log.New(io.Discard, "", 0), func() {}, err
	}
	logPath := filepath.Join(dataDir, "daemon.log")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return log.New(io.Discard, "", 0), func() {}, err
	}
	return log.New(f, "[agy-discord] ", log.LstdFlags), func() { _ = f.Close() }, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
