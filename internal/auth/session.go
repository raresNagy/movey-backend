package auth

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/raresNagy/movey/internal/data/db"
)

// Handlers holds dependencies for HTTP handlers.
type Session struct {
	Queries *db.Queries
}

var AuthError = errors.New("Unauthorized")

func (s *Session) ValidateSession(r *http.Request) (int64, error) {
	st, err := r.Cookie("session-token")
	if err != nil || st.Value != "" {
		log.Print(err)
		return 0, errors.New("User does not have a login session")
	}

	session, err := s.Queries.GetSessionByToken(r.Context(), st.Value)
	if err != nil {
		log.Printf("No session with that token exists %v", err)
	}

	if time.Now().After(session.ExpiresAt) {
		log.Printf("Session expired")
		return 0, errors.New("Session Expired")
	}

	return session.UserID, nil

}
