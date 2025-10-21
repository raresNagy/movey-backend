package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/raresNagy/movey/internal/auth"
	"github.com/raresNagy/movey/internal/components"
	"github.com/raresNagy/movey/internal/data/db"
)

// Handlers holds dependencies for HTTP handlers.
type Handlers struct {
	Queries *db.Queries
}

// New constructs a Handlers instance.
func New(q *db.Queries) *Handlers {
	return &Handlers{Queries: q}
}

// RegisterRoutes registers all routes onto the provided ServeMux.
func (h *Handlers) RegisterRoutes(mux *http.ServeMux) {

	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	mux.HandleFunc("/", h.handleIndex)
	mux.HandleFunc("/signup", h.handleSignup)
	mux.HandleFunc("/login", h.handleLogin)

	mux.HandleFunc("/api/new-user", h.handleNewUser)
	mux.HandleFunc("/api/new-event", h.handleNewEvent)
	mux.HandleFunc("/api/join-event", h.handleJoinEvent)
	mux.HandleFunc("/api/jsers", h.getUsers)
	mux.HandleFunc("/api/events", h.getEvents)
	mux.HandleFunc("/api/check-login", h.checkLogin)
}

func (h *Handlers) checkLogin(w http.ResponseWriter, r *http.Request) {
	var loginReq struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&loginReq); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		log.Printf("failed to decode /api/check-login request: %v", err)
		return
	}

	hash, err := h.Queries.GetPassword(r.Context(), loginReq.Email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		log.Printf("user with email %v does not exit in db", loginReq.Email)
		return
	}

	match, err := auth.ComparePassword(hash, loginReq.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Printf("Error checking password")
		return
	}

	if !match {
		http.Error(w, "Wrong Password", http.StatusUnauthorized)
		log.Println("Passwords don't match")
		return
	}

	log.Println("Passwords match")

}

func (h *Handlers) handleIndex(w http.ResponseWriter, r *http.Request) {
	component := components.Home()
	component.Render(r.Context(), w)
}

func (h *Handlers) handleLogin(w http.ResponseWriter, r *http.Request) {
	component := components.Login()
	component.Render(r.Context(), w)
}

func (h *Handlers) handleSignup(w http.ResponseWriter, r *http.Request) {
	component := components.Signup()
	component.Render(r.Context(), w)
}

func (h *Handlers) getUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	users, err := h.Queries.GetUsers(r.Context())
	if err != nil {
		log.Printf("failed to decode /users request: %v", err)
		http.Error(w, "failed to get users", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(users); err != nil {
		log.Printf("failed to encode response for /users: %v", err)
	}
}

func (h *Handlers) handleNewUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var userReq struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&userReq); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		log.Printf("failed to decode /new-user request: %v", err)
		return
	}
	log.Printf("New User has the following name: %v", userReq.Name)

	if userReq.Name == "" || userReq.Email == "" || userReq.Password == "" {
		http.Error(w, "name, email and password are required", http.StatusBadRequest)
		return
	}

	hashedPassword, err := auth.HashPassword(userReq.Password)
	if err != nil {
		http.Error(w, "failed to hash password", http.StatusInternalServerError)
		log.Printf("HashPassword error: %v", err)
		return
	}

	params := db.CreateUserParams{
		Name:     userReq.Name,
		Email:    userReq.Email,
		Password: hashedPassword,
	}

	user, err := h.Queries.CreateUser(r.Context(), params)
	if err != nil {
		http.Error(w, "failed to create user", http.StatusInternalServerError)
		log.Printf("CreateUser error: %v", err)
		return
	}

	response := struct {
		ID    int64  `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("failed to encode response for /new-user: %v", err)
	}
}

func (h *Handlers) handleNewEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var eventReq struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		StartDate   string `json:"start_date"`
	}
	if err := json.NewDecoder(r.Body).Decode(&eventReq); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		log.Printf("failed to decode /new-event request: %v", err)
		return
	}

	if eventReq.Name == "" || eventReq.StartDate == "" {
		http.Error(w, "name and start date are required", http.StatusBadRequest)
		return
	}

	params := db.CreateEventParams{
		Name:        eventReq.Name,
		Description: pgtype.Text{String: eventReq.Description, Valid: eventReq.Description != ""},
		StartDate:   pgtype.Date{Time: parseDate(eventReq.StartDate), Valid: true},
	}

	event, err := h.Queries.CreateEvent(r.Context(), params)
	if err != nil {
		http.Error(w, "failed to create event", http.StatusInternalServerError)
		log.Printf("CreateEvent error: %v", err)
		return
	}
	log.Printf("New event added with the following name: %v", eventReq.Name)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(event); err != nil {
		log.Printf("failed to encode response for /new-event: %v", err)
	}
}

func (h *Handlers) getEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	events, err := h.Queries.GetEvents(r.Context())
	if err != nil {
		http.Error(w, "failed to get events", http.StatusInternalServerError)
		log.Printf("failed to get events: %v", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(events); err != nil {
		log.Printf("failed to encode response for /events: %v", err)
	}
}

func (h *Handlers) handleJoinEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var joinReq struct {
		UserID  int64 `json:"user_id"`
		EventID int64 `json:"event_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&joinReq); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		log.Printf("failed to decode /join-event request: %v", err)
		return
	}
	log.Printf("User %d joining event %d", joinReq.UserID, joinReq.EventID)

	if joinReq.UserID == 0 || joinReq.EventID == 0 {
		http.Error(w, "user_id and event_id are required", http.StatusBadRequest)
		return
	}

	params := db.JoinEventParams{
		AntendeeID: joinReq.UserID,
		EventID:    joinReq.EventID,
	}

	attendance, err := h.Queries.JoinEvent(r.Context(), params)
	if err != nil {
		http.Error(w, "failed to join event", http.StatusInternalServerError)
		log.Printf("JoinEvent error: %v", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(attendance); err != nil {
		log.Printf("failed to encode response for /join-event: %v", err)
	}
}

// parseDate parses a date string in YYYY-MM-DD format
func parseDate(dateStr string) time.Time {
	parsed, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		log.Printf("failed to parse date %s: %v", dateStr, err)
		return time.Time{}
	}
	return parsed
}
