package router_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/CVWO/sample-go-app/internal/dataaccess"
	"github.com/CVWO/sample-go-app/internal/middleware"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/alexedwards/scs/sqlite3store"
	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
)

func register(t *testing.T, app http.Handler, username string) *http.Cookie {
	t.Helper()
	w := request(app, http.MethodPost, "/api/auth/register", credentialsJSON(username, testPassword), nil)
	assertStatus(t, w, http.StatusCreated)
	return sessionCookie(t, w)
}

func topicJSON(title, description string) string {
	data, err := json.Marshal(map[string]string{"title": title, "description": description})
	if err != nil {
		panic(err)
	}
	return string(data)
}

func TestTopicOwnershipFlow(t *testing.T) {
	db, app := newTestApp(t)
	alice := register(t, app, "alice")
	bob := register(t, app, "bob")
	body := topicJSON("First topic", "Topic description")
	for _, path := range []string{"/topics", "/api/topics"} {
		w := request(app, http.MethodGet, path, "", nil)
		assertStatus(t, w, http.StatusOK)
		if strings.TrimSpace(w.Body.String()) != "[]" {
			t.Fatal("anonymous topic reads must remain available")
		}
	}
	w := request(app, http.MethodPost, "/api/topics", body, alice)
	assertStatus(t, w, http.StatusCreated)
	var topic models.Topic
	if err := json.Unmarshal(w.Body.Bytes(), &topic); err != nil {
		t.Fatal(err)
	}
	if topic.AuthorID != 1 || topic.Author != "alice" || topic.ID <= 0 || topic.DateCreated == "" {
		t.Fatalf("unexpected topic author or metadata: %+v", topic)
	}
	path := "/api/topics/" + strconv.FormatInt(topic.ID, 10)
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		w = request(app, method, path, body, bob)
		assertStatus(t, w, http.StatusForbidden)
	}
	var savedTitle string
	if err := db.QueryRow("SELECT title FROM topics WHERE id = ?", topic.ID).Scan(&savedTitle); err != nil || savedTitle != "First topic" {
		t.Fatal("another user modified or deleted the topic")
	}
	forged := `{"title":"forged","description":"description","author_id":2}`
	w = request(app, http.MethodPost, "/api/topics", forged, alice)
	assertStatus(t, w, http.StatusBadRequest)
	w = request(app, http.MethodPut, path, forged, alice)
	assertStatus(t, w, http.StatusBadRequest)

	w = request(app, http.MethodPut, path, topicJSON("Updated topic", "Updated description"), alice)
	assertStatus(t, w, http.StatusOK)
	var updated models.Topic
	if err := json.Unmarshal(w.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if updated.Title != "Updated topic" || updated.AuthorID != topic.AuthorID || updated.DateCreated != topic.DateCreated {
		t.Fatal("updates must preserve authorship and creation time")
	}
	w = request(app, http.MethodGet, "/api/topics", "", nil)
	assertStatus(t, w, http.StatusOK)
	var topics []models.Topic
	if err := json.Unmarshal(w.Body.Bytes(), &topics); err != nil || len(topics) != 1 || topics[0] != updated {
		t.Fatalf("public listing did not return the updated topic: %s", w.Body.String())
	}
	w = request(app, http.MethodDelete, path, "", alice)
	assertStatus(t, w, http.StatusNoContent)
	if w.Body.Len() != 0 {
		t.Fatal("deletion must return an empty body")
	}
	w = request(app, http.MethodDelete, path, "", alice)
	assertStatus(t, w, http.StatusNotFound)
}

func TestTopicWritesRejectInvalidSessions(t *testing.T) {
	for _, state := range []string{"missing", "forged", "expired", "deleted user", "logged out"} {
		t.Run(state, func(t *testing.T) {
			db, app := newTestApp(t)
			cookie := register(t, app, "alice")
			// Keep the target resource owned by a separate, existing user.
			if _, err := db.Exec(`
				INSERT INTO users (id, username, password_hash) VALUES (2, 'bob', 'unused');
				INSERT INTO topics (id, author_id, title, description) VALUES (1, 2, 'saved', 'saved');
			`); err != nil {
				t.Fatal(err)
			}
			switch state {
			case "missing":
				cookie = nil
			case "forged":
				cookie.Value = "not-a-real-session"
			case "expired":
				if _, err := db.Exec("UPDATE sessions SET expiry = julianday('now', '-1 hour')"); err != nil {
					t.Fatal(err)
				}
			case "deleted user":
				if _, err := db.Exec("DELETE FROM users WHERE id = 1"); err != nil {
					t.Fatal(err)
				}
			case "logged out":
				w := request(app, http.MethodPost, "/api/auth/logout", "", cookie)
				assertStatus(t, w, http.StatusNoContent)
			}
			for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
				path := "/api/topics"
				if method != http.MethodPost {
					path += "/1"
				}
				w := request(app, method, path, topicJSON("changed", "changed"), cookie)
				assertStatus(t, w, http.StatusUnauthorized)
			}
			var count int
			if err := db.QueryRow("SELECT COUNT(*) FROM topics WHERE title = 'saved'").Scan(&count); err != nil || count != 1 {
				t.Fatal("a rejected request changed saved content")
			}
		})
	}
}

func TestTopicWriteValidation(t *testing.T) {
	_, app := newTestApp(t)
	cookie := register(t, app, "alice")
	w := request(app, http.MethodPost, "/api/topics", topicJSON("saved", "saved"), cookie)
	assertStatus(t, w, http.StatusCreated)
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		for _, id := range []string{"0", "-1", "abc", "99999999999999999999"} {
			w := request(app, method, "/api/topics/"+id, topicJSON("changed", "changed"), cookie)
			assertStatus(t, w, http.StatusBadRequest)
		}
		w := request(app, method, "/api/topics/999", topicJSON("changed", "changed"), cookie)
		assertStatus(t, w, http.StatusNotFound)
	}
	for _, endpoint := range []struct{ method, path string }{
		{http.MethodPost, "/api/topics"},
		{http.MethodPut, "/api/topics/1"},
	} {
		for _, body := range []string{
			`null`, `[]`, `{}`, `{} {}`, `{}x`,
			topicJSON("   ", "description"),
			topicJSON(strings.Repeat("x", 201), "description"),
			topicJSON("title", "   "),
			topicJSON("title", strings.Repeat("界", 10001)),
			`{"title":"title","description":"desc","author":"bob"}`,
		} {
			w := request(app, endpoint.method, endpoint.path, body, cookie)
			assertStatus(t, w, http.StatusBadRequest)
		}
		w := request(app, endpoint.method, endpoint.path, "", cookie)
		assertStatus(t, w, http.StatusUnsupportedMediaType)
		w = request(app, endpoint.method, endpoint.path, topicJSON("title", strings.Repeat("x", 64*1024)), cookie)
		assertStatus(t, w, http.StatusRequestEntityTooLarge)
	}
}

func TestTopicWritesEnforceOwnershipInSQL(t *testing.T) {
	db, app := newTestApp(t)
	cookie := register(t, app, "alice")
	register(t, app, "bob")
	w := request(app, http.MethodPost, "/api/topics", topicJSON("saved", "saved"), cookie)
	assertStatus(t, w, http.StatusCreated)
	if _, err := dataaccess.UpdateTopic(context.Background(), db, 1, 2, "forged", "forged"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("another author updated the topic: %v", err)
	}
	if err := dataaccess.DeleteTopic(context.Background(), db, 1, 2); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("another author deleted the topic: %v", err)
	}
	topic, err := dataaccess.FindTopicByID(context.Background(), db, 1)
	if err != nil || topic.Title != "saved" || topic.AuthorID != 1 {
		t.Fatal("database write checks failed to protect the resource")
	}
}

func TestReusableOwnershipMiddleware(t *testing.T) {
	db, app := newTestApp(t)
	alice := register(t, app, "alice")
	bob := register(t, app, "bob")
	if _, err := db.Exec(`
		INSERT INTO topics (id, author_id, title, description) VALUES (1, 1, 'topic', 'description');
		INSERT INTO posts (id, topic_id, author_id, title, body) VALUES (1, 1, 2, 'post', 'body');
		INSERT INTO comments (id, post_id, author_id, body) VALUES (1, 1, 1, 'comment');
	`); err != nil {
		t.Fatal(err)
	}
	sm := scs.New()
	sm.Store = sqlite3store.NewWithCleanupInterval(db, 0)
	m := middleware.Auth{DB: db, Sessions: sm}
	r := chi.NewRouter()
	r.Use(sm.LoadAndSave)
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		user, ok := middleware.CurrentUser(r.Context())
		if !ok || user.PasswordHash != "" {
			t.Fatal("request context must contain the authenticated public user")
		}
		w.WriteHeader(http.StatusNoContent)
	})
	for _, resource := range []dataaccess.Resource{dataaccess.TopicResource, dataaccess.PostResource, dataaccess.CommentResource} {
		r.With(m.RequireAuthentication, m.RequireOwnership(resource, "id")).Method(http.MethodDelete, "/"+string(resource)+"/{id}", next)
	}
	// Even if a route forgets authentication, ownership middleware fails closed.
	r.With(m.RequireOwnership(dataaccess.PostResource, "id")).Method(http.MethodDelete, "/unguarded/{id}", next)
	for _, tt := range []struct {
		path   string
		cookie *http.Cookie
		status int
	}{
		{"/topic/1", alice, http.StatusNoContent},
		{"/topic/1", bob, http.StatusForbidden},
		{"/post/1", bob, http.StatusNoContent},
		{"/post/1", alice, http.StatusForbidden},
		{"/comment/1", alice, http.StatusNoContent},
		{"/comment/1", bob, http.StatusForbidden},
		{"/post/999", bob, http.StatusNotFound},
		{"/comment/nope", alice, http.StatusBadRequest},
		{"/post/1", nil, http.StatusUnauthorized},
		{"/unguarded/1", bob, http.StatusUnauthorized},
	} {
		called = false
		w := request(r, http.MethodDelete, tt.path, "", tt.cookie)
		assertStatus(t, w, tt.status)
		if called != (tt.status == http.StatusNoContent) {
			t.Fatal("ownership middleware invoked a handler without authorization")
		}
	}
	if _, err := db.Exec("DROP TABLE comments"); err != nil {
		t.Fatal(err)
	}
	called = false
	w := request(r, http.MethodDelete, "/comment/1", "", alice)
	assertStatus(t, w, http.StatusInternalServerError)
	if called || strings.TrimSpace(w.Body.String()) != `{"error":"Something went wrong"}` {
		t.Fatal("database failures must deny access without exposing internals")
	}
}
