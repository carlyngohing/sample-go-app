package middleware

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/CVWO/sample-go-app/internal/api"
	"github.com/CVWO/sample-go-app/internal/dataaccess"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
)

const SessionUserID = "userID"

type currentUserKey struct{}

type Auth struct {
	DB       *sql.DB
	Sessions *scs.SessionManager
}

func CurrentUser(ctx context.Context) (models.AuthUser, bool) {
	user, ok := ctx.Value(currentUserKey{}).(models.AuthUser)
	return user, ok
}

// RequireAuthentication must run inside SCS LoadAndSave.
func (a Auth) RequireAuthentication(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := a.Sessions.GetInt64(r.Context(), SessionUserID)
		if id <= 0 {
			api.WriteError(w, http.StatusUnauthorized, "Not signed in")
			return
		}
		user, err := dataaccess.FindById(a.DB, id)
		if errors.Is(err, sql.ErrNoRows) {
			if err := a.Sessions.Destroy(r.Context()); err != nil {
				api.ServerError(w, err)
				return
			}
			api.WriteError(w, http.StatusUnauthorized, "Not signed in")
			return
		}
		if err != nil {
			api.ServerError(w, err)
			return
		}
		ctx := context.WithValue(r.Context(), currentUserKey{}, *user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireOwnership follows RequireAuthentication and checks the resource author,
// rather than ownership of the resource's parent topic or post.
func (a Auth) RequireOwnership(resource dataaccess.Resource, idParam string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := CurrentUser(r.Context())
			if !ok {
				api.WriteError(w, http.StatusUnauthorized, "Not signed in")
				return
			}
			id, err := strconv.ParseInt(chi.URLParam(r, idParam), 10, 64)
			if err != nil || id <= 0 {
				api.WriteError(w, http.StatusBadRequest, "Invalid resource ID")
				return
			}
			ownerID, err := dataaccess.FindOwnerID(r.Context(), a.DB, resource, id)
			if errors.Is(err, sql.ErrNoRows) {
				api.WriteError(w, http.StatusNotFound, "Resource not found")
				return
			}
			if err != nil {
				api.ServerError(w, err)
				return
			}
			if ownerID != user.ID {
				api.WriteError(w, http.StatusForbidden, "You do not own this resource")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
