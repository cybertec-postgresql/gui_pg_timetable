package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
	"golang.org/x/crypto/bcrypt"
)

const cookieName = "pgtt_session"

// Manager is the local authentication provider: bcrypt credentials plus
// server-side sessions stored in timetable_gui.session.
type Manager struct {
	store    *control.Store
	ttl      time.Duration
	secure   bool
	throttle *loginThrottle
}

// NewManager builds the local auth manager. secure sets the Secure cookie flag.
func NewManager(store *control.Store, ttl time.Duration, secure bool) *Manager {
	if ttl <= 0 {
		ttl = 12 * time.Hour
	}
	return &Manager{store: store, ttl: ttl, secure: secure, throttle: newLoginThrottle()}
}

// Manager satisfies Provider.
var _ Provider = (*Manager)(nil)

// Resolve returns the user for the request's session cookie.
func (m *Manager) Resolve(r *http.Request) (User, error) {
	tok := cookieToken(r)
	if tok == "" {
		return User{}, ErrUnauthenticated
	}
	u, err := m.store.SessionUser(r.Context(), hashToken(tok))
	if err != nil {
		return User{}, ErrUnauthenticated
	}
	return toUser(u), nil
}

// Login verifies credentials and starts a session, setting the cookie on w.
func (m *Manager) Login(ctx context.Context, w http.ResponseWriter, r *http.Request, email, password string) (User, error) {
	key := strings.ToLower(strings.TrimSpace(email))
	if m.throttle.blocked(key) {
		return User{}, ErrTooManyAttempts
	}
	u, hash, err := m.store.UserByEmail(ctx, email)
	if err != nil || u.Disabled || hash == "" || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		m.throttle.fail(key)
		return User{}, ErrInvalidCredentials
	}
	m.throttle.clear(key)
	return m.startSession(ctx, w, r, u)
}

// Logout deletes the current session and clears the cookie.
func (m *Manager) Logout(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	if tok := cookieToken(r); tok != "" {
		_ = m.store.DeleteSession(ctx, hashToken(tok))
	}
	m.clearCookie(w)
}

// NeedsSetup reports whether no users exist yet (first-run).
func (m *Manager) NeedsSetup(ctx context.Context) (bool, error) {
	n, err := m.store.CountUsers(ctx)
	return n == 0, err
}

// Setup creates the first admin (only while no users exist) and logs them in.
func (m *Manager) Setup(ctx context.Context, w http.ResponseWriter, r *http.Request, email, displayName, password string) (User, error) {
	n, err := m.store.CountUsers(ctx)
	if err != nil {
		return User{}, err
	}
	if n != 0 {
		return User{}, ErrSetupClosed
	}
	if _, err := m.store.CreateUser(ctx, email, displayName, string(RoleAdmin), password); err != nil {
		return User{}, err
	}
	u, _, err := m.store.UserByEmail(ctx, email)
	if err != nil {
		return User{}, err
	}
	return m.startSession(ctx, w, r, u)
}

func (m *Manager) startSession(ctx context.Context, w http.ResponseWriter, r *http.Request, u control.User) (User, error) {
	tok, hash, err := newToken()
	if err != nil {
		return User{}, err
	}
	exp := time.Now().Add(m.ttl)
	if err := m.store.CreateSession(ctx, hash, u.ID, exp, ClientIP(r), r.UserAgent()); err != nil {
		return User{}, err
	}
	m.setCookie(w, tok, exp)
	return toUser(u), nil
}

func (m *Manager) setCookie(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   m.secure,
		SameSite: http.SameSiteLaxMode,
		Expires:  expires,
		MaxAge:   int(m.ttl.Seconds()),
	})
}

func (m *Manager) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   m.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func newToken() (token string, hash []byte, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, hashToken(token), nil
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func cookieToken(r *http.Request) string {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

// ClientIP best-effort extracts the client IP, honoring X-Forwarded-For.
func ClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if i := strings.IndexByte(xff, ','); i >= 0 {
			return strings.TrimSpace(xff[:i])
		}
		return strings.TrimSpace(xff)
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

func toUser(u control.User) User {
	return User{ID: u.ID, Email: u.Email, DisplayName: u.DisplayName, Role: Role(u.Role)}
}

// loginThrottle limits repeated failed logins per email (in-memory, per process).
type loginThrottle struct {
	mu sync.Mutex
	m  map[string]*loginAttempts
}

type loginAttempts struct {
	count int
	last  time.Time
}

const (
	maxLoginFailures = 5
	loginWindow      = time.Minute
)

func newLoginThrottle() *loginThrottle { return &loginThrottle{m: map[string]*loginAttempts{}} }

func (t *loginThrottle) blocked(key string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	a := t.m[key]
	if a == nil {
		return false
	}
	if time.Since(a.last) > loginWindow {
		delete(t.m, key)
		return false
	}
	return a.count >= maxLoginFailures
}

func (t *loginThrottle) fail(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	a := t.m[key]
	if a == nil || time.Since(a.last) > loginWindow {
		a = &loginAttempts{}
		t.m[key] = a
	}
	a.count++
	a.last = time.Now()
}

func (t *loginThrottle) clear(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.m, key)
}
