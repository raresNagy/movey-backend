package auth

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/raresNagy/movey/internal/data/db"
)

type Session struct {
	Queries *db.Queries
}

func (s *Session) ValidateSession(r *http.Request) (int64, error) {
	st, err := r.Cookie("session-token")
	if err != nil || st.Value == "" {
		log.Printf("Cookie error on path %s: %v", r.URL.Path, err)
		return 0, errors.New("user does not have a login session")
	}

	log.Printf("Validating session token: %s", st.Value)
	session, err := s.Queries.GetSessionByToken(r.Context(), st.Value)
	if err != nil {
		log.Printf("GetSessionByToken failed for token '%s': %v", st.Value, err)
		// Let's also check if ANY sessions exist
		return 0, err
	}

	log.Printf("Found session: ID=%d, UserID=%d, ExpiresAt=%v", session.ID, session.UserID, session.ExpiresAt)

	if time.Now().After(session.ExpiresAt) {
		log.Printf("Session expired")
		return 0, errors.New("session expired")
	}

	log.Printf("Session validated for user ID: %d", session.UserID)
	return session.UserID, nil
}

// GetUsername returns the username for a valid session, or empty string if no session
func (s *Session) GetUsername(r *http.Request) string {
	userID, err := s.ValidateSession(r)
	if err != nil {
		return ""
	}

	user, err := s.Queries.GetUserById(r.Context(), userID)
	if err != nil {
		log.Printf("Failed to get user by ID %d: %v", userID, err)
		return ""
	}

	return user.Name
}

// LoginUser authenticates a user and creates a session
func (s *Session) LoginUser(w http.ResponseWriter, r *http.Request) error {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return errors.New("method not allowed")
	}

	// Parse form data
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/login?error=Failed+to+parse+form", http.StatusSeeOther)
		log.Printf("failed to parse form: %v", err)
		return err
	}

	// Get form values
	email := r.FormValue("email")
	password := r.FormValue("password")

	log.Printf("Login attempt - email: '%s', password length: %d", email, len(password))

	if email == "" || password == "" {
		http.Redirect(w, r, "/login?error=Email+and+password+are+required", http.StatusSeeOther)
		return errors.New("email and password are required")
	}

	user, err := s.Queries.GetUserByEmail(r.Context(), email)
	if err != nil {
		http.Redirect(w, r, "/login?error=Invalid+email+or+password", http.StatusSeeOther)
		log.Printf("GetUserByEmail failed for email '%s': %v", email, err)
		return err
	}

	match, err := ComparePassword(user.Password, password)
	if err != nil {
		http.Redirect(w, r, "/login?error=Authentication+failed", http.StatusSeeOther)
		log.Printf("Error checking password")
		return err
	}

	if !match {
		http.Redirect(w, r, "/login?error=Invalid+email+or+password", http.StatusSeeOther)
		log.Println("Passwords don't match")
		return errors.New("passwords don't match")
	}

	tokenUUID := uuid.NewString()

	clientCookie := http.Cookie{
		Name:     "session-token",
		Value:    tokenUUID,
		Path:     "/",
		Expires:  time.Now().Add(time.Hour * 24 * 30), // expires after 30 days
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}

	dbCookie := db.CreateSessionParams{
		UserID:    user.ID,
		Token:     clientCookie.Value,
		ExpiresAt: clientCookie.Expires,
	}

	_, err = s.Queries.CreateSession(r.Context(), dbCookie)
	if err != nil {
		log.Printf("Error inserting Session %v", err)
		http.Redirect(w, r, "/login?error=Failed+to+create+session", http.StatusSeeOther)
		return err
	}

	log.Printf("Session created successfully for user %s (ID: %d), token: %s", user.Name, user.ID, tokenUUID)
	http.SetCookie(w, &clientCookie)
	log.Printf("Cookie set: %+v", clientCookie)
	http.Redirect(w, r, "/feed", http.StatusSeeOther)
	
	return nil
}

// LogoutUser invalidates the session and clears the cookie
func (s *Session) LogoutUser(w http.ResponseWriter, r *http.Request) error {
	st, err := r.Cookie("session-token")
	if err != nil {
		// No cookie present, just redirect
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return nil
	}

	// Delete session from database
	err = s.Queries.DeleteSession(r.Context(), st.Value)
	if err != nil {
		log.Printf("Error deleting session: %v", err)
	}

	// Clear the cookie
	clearCookie := http.Cookie{
		Name:     "session-token",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(w, &clearCookie)
	http.Redirect(w, r, "/", http.StatusSeeOther)
	
	return nil
}

