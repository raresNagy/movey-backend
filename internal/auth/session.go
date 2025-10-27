package auth

import (
	"errors"
	"log"
	"net/http"

	"github.com/raresNagy/movey/internal/data/db"
)

// Handlers holds dependencies for HTTP handlers.
type Session struct {
	Queries *db.Queries
}

var AuthError = errors.New("Unauthorized")

func (s *Session) Authorize(r *http.Request) error {
	email := r.FormValue("email")
	st, err := r.Cookie("session-token")
	if err != nil || st.Value != "" {
		log.Print(err)
		return AuthError
	}

	if err != nil {
		log.Printf("No user with that email %v", err)
	}

	return nil

}
