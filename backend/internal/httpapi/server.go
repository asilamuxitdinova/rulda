// Package httpapi is Rulda's HTTP layer: routes, handlers and middleware.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"rulda/backend/internal/signup"
)

// SignupStore is what the handlers need from storage, so tests can swap it.
type SignupStore interface {
	AddSignup(ctx context.Context, contact, kind, userAgent string) (bool, error)
	Ping(ctx context.Context) error
}

type Options struct {
	Store            SignupStore
	Logger           *slog.Logger
	FrontendDir      string // served at "/" when not empty
	TrustProxy       bool
	SignupsPerMinute int
}

type server struct {
	store      SignupStore
	log        *slog.Logger
	trustProxy bool
	limiter    *rateLimiter
}

// NewHandler builds the full HTTP handler with all routes and middleware.
func NewHandler(opts Options) http.Handler {
	s := &server{
		store:      opts.Store,
		log:        opts.Logger,
		trustProxy: opts.TrustProxy,
		limiter:    newRateLimiter(opts.SignupsPerMinute, time.Minute),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("POST /api/signups", s.handleCreateSignup)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})
	if opts.FrontendDir != "" {
		// Registered without a method: "GET /" would conflict with "/api/"
		// in Go's ServeMux, so the method check happens in the handler.
		mux.Handle("/", staticOnly(http.FileServer(http.Dir(opts.FrontendDir))))
	}

	return s.recoverer(s.logRequests(securityHeaders(mux)))
}

func (s *server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		s.log.Error("health check: database unreachable", "err", err)
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type createSignupRequest struct {
	Contact string `json:"contact"`
	// Website is a honeypot: the form hides this field from people, so only
	// bots fill it in.
	Website string `json:"website"`
}

func (s *server) handleCreateSignup(w http.ResponseWriter, r *http.Request) {
	if !s.limiter.Allow(s.clientIP(r)) {
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "too many requests, try again in a minute")
		return
	}

	if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		writeError(w, http.StatusUnsupportedMediaType, "send JSON")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<10)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var req createSignupRequest
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.Website != "" {
		// Answer like a success so the bot learns nothing.
		s.log.Info("signup honeypot triggered", "ip", s.clientIP(r))
		writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
		return
	}

	contact, kind, err := signup.Normalize(req.Contact)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	ua := r.UserAgent()
	if len(ua) > 256 {
		ua = ua[:256]
	}
	created, err := s.store.AddSignup(r.Context(), contact, string(kind), ua)
	if err != nil {
		s.log.Error("save signup", "err", err)
		writeError(w, http.StatusInternalServerError, "could not save, please try again")
		return
	}

	// A repeat sign-up is not an error for the person filling in the form.
	status := http.StatusCreated
	if !created {
		status = http.StatusOK
	}
	writeJSON(w, status, map[string]string{"status": "ok"})
}

// clientIP returns the caller's IP. Behind a trusted proxy it uses the last
// X-Forwarded-For entry, the one the proxy itself appended; earlier entries
// can be forged by the client.
func (s *server) clientIP(r *http.Request) string {
	if s.trustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			return strings.TrimSpace(parts[len(parts)-1])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// --- middleware ---

// staticOnly lets through only the methods a static site needs.
func staticOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (s *server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		// Static files would drown the log; record API and health calls only.
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/healthz" {
			s.log.Info("request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"duration_ms", time.Since(start).Milliseconds(),
			)
		}
	})
}

func (s *server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if err, ok := v.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(v)
				}
				s.log.Error("panic in handler", "panic", v, "path", r.URL.Path)
				writeError(w, http.StatusInternalServerError, "internal error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
