package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type SessionUser struct {
	Usuario          string `json:"usuario"`
	Nombre           string `json:"nombre"`
	Rol              string `json:"rol"`
	PuedeCobroManual bool   `json:"puedeCobroManual"`
}

type SeededCredential struct {
	Username string
	Nombre   string
	Role     string
	Password string
}

type Admin struct {
	Pool     *pgxpool.Pool
	mu       sync.Mutex
	attempts int
	window   time.Time
}

const cookieName = "lugano_session"

type ctxKey struct{}

func UserFromContext(ctx context.Context) (SessionUser, bool) {
	u, ok := ctx.Value(ctxKey{}).(SessionUser)
	return u, ok
}

func WithUser(ctx context.Context, u SessionUser) context.Context {
	return context.WithValue(ctx, ctxKey{}, u)
}

func (a *Admin) RequireOwner(next http.HandlerFunc) http.HandlerFunc {
	return a.Guard(func(w http.ResponseWriter, r *http.Request) {
		u, _ := UserFromContext(r.Context())
		if u.Rol != "dueno" {
			http.Error(w, "Acceso restringido", http.StatusForbidden)
			return
		}
		next(w, r)
	})
}

func (a *Admin) RequireManualPayment(next http.HandlerFunc) http.HandlerFunc {
	return a.Guard(func(w http.ResponseWriter, r *http.Request) {
		u, _ := UserFromContext(r.Context())
		if u.Rol != "dueno" && !u.PuedeCobroManual {
			http.Error(w, "No tienes permiso para registrar cobros manuales.", http.StatusForbidden)
			return
		}
		next(w, r)
	})
}

func HashPassword(plain string) (string, error) {
	if len(plain) < 8 {
		return "", errors.New("la contraseña debe tener al menos 8 caracteres")
	}
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func VerifyPassword(hash, plain string) bool {
	if hash == "" || plain == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

func randomPassword(length int) (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789"
	buf := make([]byte, length)
	raw := make([]byte, length)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	for i, b := range raw {
		buf[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(buf), nil
}

// EnsureDefaultUsers crea usuarios iniciales con contraseña hasheada si admin_users está vacía.
func (a *Admin) EnsureDefaultUsers(ctx context.Context) ([]SeededCredential, error) {
	var count int
	if err := a.Pool.QueryRow(ctx, "SELECT count(*) FROM admin_users").Scan(&count); err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, nil
	}

	specs := []struct {
		username string
		name     string
		role     string
		manual   bool
	}{
		{username: "admin", name: "Administrador Lugano", role: "dueno", manual: true},
		{username: "gerencia", name: "Gerencia Lugano", role: "dueno", manual: true},
		{username: "recepcion", name: "Recepción Lugano", role: "recepcion", manual: false},
	}

	seeded := make([]SeededCredential, 0, len(specs))
	tx, err := a.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	for _, sp := range specs {
		plain, err := randomPassword(14)
		if err != nil {
			return nil, err
		}
		hash, err := HashPassword(plain)
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec(ctx,
			`INSERT INTO admin_users (username, display_name, role, can_register_manual_payment, password_hash)
			 VALUES ($1, $2, $3, $4, $5)`,
			sp.username, sp.name, sp.role, sp.manual, hash,
		)
		if err != nil {
			return nil, err
		}
		seeded = append(seeded, SeededCredential{
			Username: sp.username,
			Nombre:   sp.name,
			Role:     sp.role,
			Password: plain,
		})
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return seeded, nil
}

// EnsureListedUsers crea o actualiza usuarios del panel a partir de una lista
// "usuario|rol|Nombre visible|hash-bcrypt", separada por ";" (variable
// PANEL_USERS). Solo viajan hashes: ninguna contraseña queda en el código ni
// en las variables del servidor. Devuelve los usuarios aplicados.
func (a *Admin) EnsureListedUsers(ctx context.Context, spec string) ([]string, error) {
	var done []string
	for _, entry := range strings.Split(spec, ";") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		parts := strings.SplitN(entry, "|", 4)
		if len(parts) != 4 {
			return done, fmt.Errorf("PANEL_USERS: se esperaba usuario|rol|nombre|hash en %q", parts[0])
		}
		user := strings.ToLower(strings.TrimSpace(parts[0]))
		role := strings.TrimSpace(parts[1])
		name := strings.TrimSpace(parts[2])
		hash := strings.TrimSpace(parts[3])
		if user == "" || (role != "dueno" && role != "recepcion") || !strings.HasPrefix(hash, "$2") {
			return done, fmt.Errorf("PANEL_USERS: datos no válidos para %q", user)
		}
		if _, err := bcrypt.Cost([]byte(hash)); err != nil {
			return done, fmt.Errorf("PANEL_USERS: hash no válido para %q", user)
		}
		if name == "" {
			name = user
		}
		_, err := a.Pool.Exec(ctx,
			`INSERT INTO admin_users (username, display_name, role, can_register_manual_payment, password_hash, active)
			 VALUES ($1, $2, $3, $4, $5, true)
			 ON CONFLICT (username) DO UPDATE
			   SET display_name = EXCLUDED.display_name, role = EXCLUDED.role,
			       can_register_manual_payment = EXCLUDED.can_register_manual_payment,
			       password_hash = EXCLUDED.password_hash, active = true`,
			user, name, role, role == "dueno", hash)
		if err != nil {
			return done, err
		}
		done = append(done, user)
	}
	return done, nil
}

func isHTTPS(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

func (a *Admin) Guard(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		c, err := r.Cookie(cookieName)
		if err != nil || len(c.Value) != 64 {
			http.Error(w, "Inicia sesión", http.StatusUnauthorized)
			return
		}
		hash := sha256.Sum256([]byte(c.Value))
		var user SessionUser
		err = a.Pool.QueryRow(r.Context(),
			`SELECT s.username,
			        COALESCE(u.display_name, s.username),
			        u.role,
			        COALESCE(u.can_register_manual_payment, s.role = 'dueno')
			 FROM admin_sessions s
			 JOIN admin_users u ON u.username = s.username AND u.active = true
			 WHERE s.token_hash = $1
			   AND s.role IN ('dueno', 'recepcion')
			   AND s.expires_at > now()
			   AND (s.username = '' OR u.username IS NOT NULL)`,
			hash[:],
		).Scan(&user.Usuario, &user.Nombre, &user.Rol, &user.PuedeCobroManual)
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Inicia sesión", http.StatusUnauthorized)
			return
		}
		if err != nil {
			http.Error(w, "Servicio no disponible", http.StatusServiceUnavailable)
			return
		}
		ctx := context.WithValue(r.Context(), ctxKey{}, user)
		next(w, r.WithContext(ctx))
	}
}

func (a *Admin) allow() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if time.Since(a.window) >= time.Minute {
		a.attempts = 0
		a.window = time.Now()
	}
	a.attempts++
	return a.attempts <= 12
}

func (a *Admin) Routes(m *http.ServeMux) {
	m.HandleFunc("POST /api/admin/login", func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			http.Error(w, "Formato inválido", http.StatusUnsupportedMediaType)
			return
		}
		if !a.allow() {
			http.Error(w, "Espera un minuto antes de intentar de nuevo.", http.StatusTooManyRequests)
			return
		}
		var in struct {
			Usuario    string `json:"usuario"`
			Contrasena string `json:"contrasena"`
			Password   string `json:"password"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&in); err != nil {
			http.Error(w, "Solicitud inválida", http.StatusBadRequest)
			return
		}
		username := strings.ToLower(strings.TrimSpace(in.Usuario))
		secret := in.Contrasena
		if secret == "" {
			secret = in.Password
		}
		if username == "" || secret == "" {
			http.Error(w, "Ingresa usuario y contraseña.", http.StatusUnauthorized)
			return
		}

		var (
			user         SessionUser
			passwordHash string
		)
		err := a.Pool.QueryRow(r.Context(),
			`SELECT username, display_name, role, can_register_manual_payment, password_hash
			 FROM admin_users
			 WHERE username = $1 AND active = true`,
			username,
		).Scan(&user.Usuario, &user.Nombre, &user.Rol, &user.PuedeCobroManual, &passwordHash)
		if errors.Is(err, pgx.ErrNoRows) || !VerifyPassword(passwordHash, secret) {
			http.Error(w, "Usuario o contraseña incorrectos.", http.StatusUnauthorized)
			return
		}
		if err != nil {
			http.Error(w, "Servicio no disponible", http.StatusServiceUnavailable)
			return
		}

		var b [32]byte
		if _, err := rand.Read(b[:]); err != nil {
			http.Error(w, "Sesión no disponible", http.StatusInternalServerError)
			return
		}
		token := hex.EncodeToString(b[:])
		hash := sha256.Sum256([]byte(token))
		_, err = a.Pool.Exec(r.Context(),
			`INSERT INTO admin_sessions (token_hash, role, expires_at, username)
			 VALUES ($1, $2, now() + interval '8 hours', $3)`,
			hash[:], user.Rol, user.Usuario,
		)
		if err != nil {
			http.Error(w, "Sesión no disponible", http.StatusServiceUnavailable)
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name:     cookieName,
			Value:    token,
			Path:     "/api/admin",
			HttpOnly: true,
			Secure:   isHTTPS(r),
			SameSite: http.SameSiteLaxMode,
			MaxAge:   28800,
		})
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(user)
	})

	m.HandleFunc("GET /api/admin/me", a.Guard(func(w http.ResponseWriter, r *http.Request) {
		user, _ := UserFromContext(r.Context())
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(user)
	}))

	m.HandleFunc("POST /api/admin/logout", a.Guard(func(w http.ResponseWriter, r *http.Request) {
		c, _ := r.Cookie(cookieName)
		hash := sha256.Sum256([]byte(c.Value))
		if _, err := a.Pool.Exec(r.Context(), "DELETE FROM admin_sessions WHERE token_hash=$1", hash[:]); err != nil {
			http.Error(w, "Sesión no disponible", http.StatusServiceUnavailable)
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name:     cookieName,
			Value:    "",
			Path:     "/api/admin",
			HttpOnly: true,
			Secure:   isHTTPS(r),
			SameSite: http.SameSiteLaxMode,
			MaxAge:   -1,
		})
		w.WriteHeader(http.StatusNoContent)
	}))
}
