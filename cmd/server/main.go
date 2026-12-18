package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/CVWO/sample-go-app/internal/database"
	"github.com/CVWO/sample-go-app/internal/router"
	"github.com/alexedwards/scs/v2"
    "github.com/alexedwards/scs/sqlite3store"
)

func main() {
    db, err := database.GetDB()
    if err != nil {
        log.Fatal(err)
    }
    defer db.Conn.Close()

    sessionManager := scs.New()
    sessionManager.Store = sqlite3store.New(db.Conn)
    sessionManager.Lifetime = 24 * time.Hour
    sessionManager.IdleTimeout = 30 * time.Minute
    sessionManager.Cookie.HttpOnly = true
    sessionManager.Cookie.SameSite = http.SameSiteLaxMode
    sessionManager.Cookie.Path = "/"
    sessionManager.Cookie.Secure = false // local HTTP

	r := router.Setup(db.Conn, sessionManager)
	fmt.Print("Listening on port 8000 at http://localhost:8000!")

	log.Fatalln(http.ListenAndServe(":8000", r))
}
