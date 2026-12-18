package router

import (

    "database/sql"

	"github.com/CVWO/sample-go-app/internal/routes"
	"github.com/go-chi/chi/v5"
	"github.com/alexedwards/scs/v2"
)

func Setup(db *sql.DB, sm *scs.SessionManager) chi.Router {
	r := chi.NewRouter()
	r.Use(sm.LoadAndSave)
	setUpRoutes(r, db, sm)
	return r
}

func setUpRoutes(r chi.Router, db *sql.DB, sm *scs.SessionManager) {
	r.Group(routes.GetRoutes(db, sm))
}
