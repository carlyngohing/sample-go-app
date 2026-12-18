package auth

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/CVWO/sample-go-app/internal/api"
	"github.com/CVWO/sample-go-app/internal/dataaccess"
	"github.com/CVWO/sample-go-app/internal/middleware"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/alexedwards/scs/v2"
)

const sessionUserID = middleware.SessionUserID

type Handler struct {
	DB       *sql.DB
	Sessions *scs.SessionManager
}

func (h Handler) Register(w http.ResponseWriter, r *http.Request) {
	c, ok := readCredentials(w, r)
	if !ok {
		return
	}
	if err := validateRegistration(c); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	hash, err := hashPassword(c.Password)
	if err != nil {
		serverError(w, err)
		return
	}

	id, err := dataaccess.CreateUser(h.DB, c.Username, hash)
	if errors.Is(err, dataaccess.ErrUsernameTaken) {
		writeError(w, http.StatusConflict, "Username already taken")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}

	// Automatically sign in after registration.
	h.signIn(w, r, &models.AuthUser{
		ID:       id,
		Username: c.Username,
	}, http.StatusCreated)
}

func (h Handler) Login(w http.ResponseWriter, r *http.Request) {
	c, ok := readCredentials(w, r)
	if !ok {
		return
	}
	if c.Username == "" || len(c.Username) > 30 ||
		c.Password == "" || utf8.RuneCountInString(c.Password) > maxPasswordLength {
		writeError(w, http.StatusUnauthorized, "Invalid username or password")
		return
	}

	user, err := dataaccess.FindByUsername(h.DB, c.Username)
	if errors.Is(err, sql.ErrNoRows) {
		// Do comparable hashing work for an unknown username.
		if _, hashErr := hashPassword(c.Password); hashErr != nil {
			serverError(w, hashErr)
			return
		}
		writeError(w, http.StatusUnauthorized, "Invalid username or password")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}

	match, err := verifyPassword(c.Password, user.PasswordHash)
	if err != nil {
		serverError(w, err)
		return
	}
	if !match {
		writeError(w, http.StatusUnauthorized, "Invalid username or password")
		return
	}

	h.signIn(w, r, user, http.StatusOK)
}

func (h Handler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "Not signed in")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (h Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if err := h.Sessions.Destroy(r.Context()); err != nil {
		serverError(w, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) signIn(w http.ResponseWriter, r *http.Request, user *models.AuthUser, status int) {
	// Renew the token before changing the authenticated user.
	if err := h.Sessions.RenewToken(r.Context()); err != nil {
		serverError(w, err)
		return
	}
	h.Sessions.Put(r.Context(), sessionUserID, user.ID)
	writeJSON(w, status, user)
}

func readCredentials(w http.ResponseWriter, r *http.Request) (credentials, bool) {
	var c credentials
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return c, false
	}

	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	// A pointer also lets us reject JSON null instead of accepting empty credentials.
	var input *credentials
	if err := decoder.Decode(&input); err != nil {
		writeDecodeError(w, err)
		return c, false
	}
	if input == nil {
		writeError(w, http.StatusBadRequest, "body must contain a JSON object")
		return c, false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		writeDecodeError(w, err)
		return c, false
	}

	c = *input
	c.Username = strings.TrimSpace(c.Username)
	// Preserve the password exactly as entered, including whitespace and case.
	return c, true
}

func writeDecodeError(w http.ResponseWriter, err error) {
	var sizeErr *http.MaxBytesError
	if errors.As(err, &sizeErr) {
		writeError(w, http.StatusRequestEntityTooLarge, "request body is too large")
		return
	}
	writeError(w, http.StatusBadRequest, "body must contain exactly one valid JSON credentials object")
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	api.WriteJSON(w, status, value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func serverError(w http.ResponseWriter, err error) {
	api.ServerError(w, err)
}
