package router_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CVWO/sample-go-app/internal/database"
	"github.com/CVWO/sample-go-app/internal/router"
	"github.com/alexedwards/scs/sqlite3store"
	"github.com/alexedwards/scs/v2"
)

const testPassword = "  a long test passphrase 界  "

func newTestApp(t *testing.T) (*sql.DB, http.Handler) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "auth.db")+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	return db, newTestRouter(db)
}

func newTestRouter(db *sql.DB) http.Handler {
	sm := scs.New()
	sm.Store = sqlite3store.NewWithCleanupInterval(db, 0)
	sm.Lifetime = 24 * time.Hour
	sm.IdleTimeout = 30 * time.Minute
	sm.Cookie.HttpOnly = true
	sm.Cookie.SameSite = http.SameSiteLaxMode
	sm.Cookie.Path = "/"
	return router.Setup(db, sm)
}

func request(app http.Handler, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	return w
}

func credentialsJSON(username, password string) string {
	data, err := json.Marshal(map[string]string{"username": username, "password": password})
	if err != nil {
		panic(err)
	}
	return string(data)
}

func assertStatus(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("status = %d, want %d; body: %s", w.Code, want, w.Body.String())
	}
}

func sessionCookie(t *testing.T, w *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == "session" {
			return cookie
		}
	}
	t.Fatal("response did not set a session cookie")
	return nil
}

func assertPublicUser(t *testing.T, w *httptest.ResponseRecorder, username string) {
	t.Helper()
	var user map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &user); err != nil {
		t.Fatal(err)
	}
	if len(user) != 2 || user["username"] != username || user["id"] != float64(1) {
		t.Fatalf("expected only the user's id and username, got %s", w.Body.String())
	}
	if w.Header().Get("Content-Type") != "application/json" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("auth responses must be JSON and must not be cached")
	}
}

func TestAuthenticationFlow(t *testing.T) {
	db, app := newTestApp(t)
	body := credentialsJSON("  Alice_123  ", testPassword)
	w := request(app, http.MethodPost, "/api/auth/register", body, nil)
	assertStatus(t, w, http.StatusCreated)
	assertPublicUser(t, w, "Alice_123")
	registeredCookie := sessionCookie(t, w)
	if !registeredCookie.HttpOnly || registeredCookie.SameSite != http.SameSiteLaxMode || registeredCookie.Path != "/" {
		t.Fatal("session cookie is missing its configured protections")
	}

	var hash string
	if err := db.QueryRow("SELECT password_hash FROM users WHERE username = ?", "Alice_123").Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if hash == testPassword || !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatal("registration must store an Argon2id hash, never the plaintext password")
	}

	// A new manager backed by the same database must still recognize the session.
	app = newTestRouter(db)
	w = request(app, http.MethodGet, "/api/auth/me", "", registeredCookie)
	assertStatus(t, w, http.StatusOK)
	assertPublicUser(t, w, "Alice_123")

	w = request(app, http.MethodPost, "/api/auth/login", body, registeredCookie)
	assertStatus(t, w, http.StatusOK)
	assertPublicUser(t, w, "Alice_123")
	loggedInCookie := sessionCookie(t, w)
	if loggedInCookie.Value == registeredCookie.Value {
		t.Fatal("login must rotate the session token")
	}
	w = request(app, http.MethodGet, "/api/auth/me", "", registeredCookie)
	assertStatus(t, w, http.StatusUnauthorized)
	w = request(app, http.MethodGet, "/api/auth/me", "", loggedInCookie)
	assertStatus(t, w, http.StatusOK)

	w = request(app, http.MethodPost, "/api/auth/logout", "", loggedInCookie)
	assertStatus(t, w, http.StatusNoContent)
	if w.Body.Len() != 0 || sessionCookie(t, w).MaxAge >= 0 {
		t.Fatal("logout must expire the cookie and return an empty response")
	}
	w = request(app, http.MethodGet, "/api/auth/me", "", loggedInCookie)
	assertStatus(t, w, http.StatusUnauthorized)

	w = request(app, http.MethodPost, "/api/auth/login", body, nil)
	assertStatus(t, w, http.StatusOK)
	w = request(app, http.MethodGet, "/api/auth/me", "", sessionCookie(t, w))
	assertStatus(t, w, http.StatusOK)
}

func TestDuplicateUsernamesAndInvalidLogins(t *testing.T) {
	_, app := newTestApp(t)
	body := credentialsJSON("Alice", testPassword)
	w := request(app, http.MethodPost, "/api/auth/register", body, nil)
	assertStatus(t, w, http.StatusCreated)
	validCookie := sessionCookie(t, w)
	w = request(app, http.MethodPost, "/api/auth/register", body, nil)
	assertStatus(t, w, http.StatusConflict)

	var failureBody string
	for _, c := range []struct{ username, password string }{
		{"Alice", "a wrong long password"},
		{"unknown_user", testPassword},
		{"Alice", strings.TrimSpace(testPassword)},
		{"alice", testPassword},
	} {
		w = request(app, http.MethodPost, "/api/auth/login", credentialsJSON(c.username, c.password), nil)
		assertStatus(t, w, http.StatusUnauthorized)
		if failureBody == "" {
			failureBody = w.Body.String()
		}
		if w.Body.String() != failureBody || len(w.Result().Cookies()) != 0 {
			t.Fatal("invalid logins must return the same error and must not create a session")
		}
	}
	w = request(app, http.MethodGet, "/api/auth/me", "", validCookie)
	assertStatus(t, w, http.StatusOK)

	// Case-sensitive usernames match the database's existing uniqueness rule.
	w = request(app, http.MethodPost, "/api/auth/register", credentialsJSON("alice", testPassword), nil)
	assertStatus(t, w, http.StatusCreated)
}

func TestCredentialRequestValidation(t *testing.T) {
	_, app := newTestApp(t)
	tests := []struct {
		name        string
		body        string
		contentType string
		status      int
	}{
		{"missing content type", `{}`, "", http.StatusUnsupportedMediaType},
		{"form content type", "username=alice", "application/x-www-form-urlencoded", http.StatusUnsupportedMediaType},
		{"broken JSON", `{"username":`, "application/json", http.StatusBadRequest},
		{"null JSON", `null`, "application/json", http.StatusBadRequest},
		{"array JSON", `[]`, "application/json", http.StatusBadRequest},
		{"unknown fields", `{"username":"alice","password":"a long test passphrase","admin":true}`, "application/json", http.StatusBadRequest},
		{"multiple objects", `{} {}`, "application/json", http.StatusBadRequest},
		{"trailing garbage", `{}x`, "application/json", http.StatusBadRequest},
		{"oversized body", `{"password":"` + strings.Repeat("x", 8*1024) + `"}`, "application/json", http.StatusRequestEntityTooLarge},
		{"oversized trailing data", `{}` + strings.Repeat(" ", 8*1024), "application/json", http.StatusRequestEntityTooLarge},
	}
	for _, endpoint := range []string{"register", "login"} {
		for _, tt := range tests {
			t.Run(endpoint+"/"+tt.name, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodPost, "/api/auth/"+endpoint, strings.NewReader(tt.body))
				req.Header.Set("Content-Type", tt.contentType)
				w := httptest.NewRecorder()
				app.ServeHTTP(w, req)
				assertStatus(t, w, tt.status)
			})
		}
	}
	for _, body := range []string{
		`{}`,
		credentialsJSON("ab", testPassword),
		credentialsJSON("bad name", testPassword),
		credentialsJSON("alice", "too short"),
		credentialsJSON("alice", strings.Repeat("x", 129)),
	} {
		w := request(app, http.MethodPost, "/api/auth/register", body, nil)
		assertStatus(t, w, http.StatusBadRequest)
	}
	for _, body := range []string{`{}`, credentialsJSON("alice", strings.Repeat("x", 129))} {
		w := request(app, http.MethodPost, "/api/auth/login", body, nil)
		assertStatus(t, w, http.StatusUnauthorized)
	}
	w := request(app, http.MethodPost, "/api/auth/register", credentialsJSON("alice", testPassword), nil)
	assertStatus(t, w, http.StatusCreated)
}

func TestMissingExpiredAndDeletedUserSessions(t *testing.T) {
	for _, state := range []string{"missing", "expired", "deleted user"} {
		t.Run(state, func(t *testing.T) {
			db, app := newTestApp(t)
			var cookie *http.Cookie
			if state != "missing" {
				w := request(app, http.MethodPost, "/api/auth/register", credentialsJSON("alice", testPassword), nil)
				assertStatus(t, w, http.StatusCreated)
				cookie = sessionCookie(t, w)
				query := "DELETE FROM users"
				if state == "expired" {
					query = "UPDATE sessions SET expiry = julianday('now', '-1 hour')"
				}
				if _, err := db.Exec(query); err != nil {
					t.Fatal(err)
				}
			}
			w := request(app, http.MethodGet, "/api/auth/me", "", cookie)
			assertStatus(t, w, http.StatusUnauthorized)
			if state == "deleted user" && sessionCookie(t, w).MaxAge >= 0 {
				t.Fatal("deleted-user sessions must be destroyed")
			}
			w = request(app, http.MethodPost, "/api/auth/logout", "", cookie)
			assertStatus(t, w, http.StatusNoContent)
		})
	}
}

func TestDatabaseFailuresReturnServerErrors(t *testing.T) {
	db, app := newTestApp(t)
	w := request(app, http.MethodPost, "/api/auth/register", credentialsJSON("alice", testPassword), nil)
	assertStatus(t, w, http.StatusCreated)
	cookie := sessionCookie(t, w)
	if _, err := db.Exec("DROP TABLE users"); err != nil {
		t.Fatal(err)
	}
	for _, endpoint := range []string{"register", "login", "me"} {
		method, body := http.MethodPost, credentialsJSON("alice", testPassword)
		if endpoint == "me" {
			method, body = http.MethodGet, ""
		}
		w := request(app, method, "/api/auth/"+endpoint, body, cookie)
		assertStatus(t, w, http.StatusInternalServerError)
		if w.Body.String() != "{\"error\":\"Something went wrong\"}\n" {
			t.Fatal("database errors must not be exposed to the client")
		}
	}
}

func TestAuthenticationRouteMethods(t *testing.T) {
	_, app := newTestApp(t)
	for _, endpoint := range []string{"register", "login", "logout"} {
		w := request(app, http.MethodGet, "/api/auth/"+endpoint, "", nil)
		assertStatus(t, w, http.StatusMethodNotAllowed)
	}
	w := request(app, http.MethodPost, "/api/auth/me", "", nil)
	assertStatus(t, w, http.StatusMethodNotAllowed)
}
