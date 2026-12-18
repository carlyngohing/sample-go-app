package routes

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/CVWO/sample-go-app/internal/dataaccess"
	"github.com/CVWO/sample-go-app/internal/database"
	"github.com/CVWO/sample-go-app/internal/handlers/auth"
	"github.com/CVWO/sample-go-app/internal/handlers/topics"
	"github.com/CVWO/sample-go-app/internal/handlers/users"
	"github.com/CVWO/sample-go-app/internal/middleware"
	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
)

func GetRoutes(db *sql.DB, sm *scs.SessionManager) func(r chi.Router) {
	return func(r chi.Router) {
		authHandler := auth.Handler{DB: db, Sessions: sm}
		authMiddleware := middleware.Auth{DB: db, Sessions: sm}
		r.Post("/api/auth/register", authHandler.Register)
		r.Post("/api/auth/login", authHandler.Login)
		r.With(authMiddleware.RequireAuthentication).Get("/api/auth/me", authHandler.Me)
		r.Post("/api/auth/logout", authHandler.Logout)

		topicHandler := topics.TopicHandler{
			DB: &database.Database{Conn: db},
		}
		r.Get("/topics", topicHandler.List)
		r.Get("/api/topics", topicHandler.List)
		r.Get("/api/topics/{topicID}", topicHandler.GetByID)
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware.RequireAuthentication)
			r.Post("/api/topics", topicHandler.Create)
			r.With(authMiddleware.RequireOwnership(dataaccess.TopicResource, "topicID")).Put("/api/topics/{topicID}", topicHandler.Update)
			r.With(authMiddleware.RequireOwnership(dataaccess.TopicResource, "topicID")).Delete("/api/topics/{topicID}", topicHandler.Delete)
		})
		r.Get("/users", func(w http.ResponseWriter, req *http.Request) {
			response, _ := users.HandleList(w, req, db)

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		})
	}
}
