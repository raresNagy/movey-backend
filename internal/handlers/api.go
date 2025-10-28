package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/raresNagy/movey/internal/auth"
	"github.com/raresNagy/movey/internal/data/db"
)

func (h *Handlers) checkLogin(w http.ResponseWriter, r *http.Request) {
	h.Session.LoginUser(w, r)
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

	// Parse form data
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/signup?error=Failed+to+parse+form", http.StatusSeeOther)
		log.Printf("failed to parse form: %v", err)
		return
	}

	// Get form values
	username := r.FormValue("username")
	email := r.FormValue("email")
	password := r.FormValue("password")
	passwordConfirm := r.FormValue("password-confirm")

	// Validate required fields
	if username == "" || email == "" || password == "" {
		http.Redirect(w, r, "/signup?error=All+fields+are+required", http.StatusSeeOther)
		return
	}

	// Password validation checks
	if len(password) < 8 {
		http.Redirect(w, r, "/signup?error=Password+must+be+at+least+8+characters+long", http.StatusSeeOther)
		return
	}

	if password != passwordConfirm {
		http.Redirect(w, r, "/signup?error=Passwords+do+not+match", http.StatusSeeOther)
		return
	}

	// Check if username already exists
	_, err := h.Queries.GetUserByName(r.Context(), username)
	if err == nil {
		http.Redirect(w, r, "/signup?error=Username+already+exists", http.StatusSeeOther)
		return
	} else if err != pgx.ErrNoRows {
		http.Redirect(w, r, "/signup?error=Failed+to+check+username", http.StatusSeeOther)
		log.Printf("Failed to query for existing users: %v", err)
		return
	}

	// Check if email already exists
	_, err = h.Queries.GetUserByEmail(r.Context(), email)
	if err == nil {
		http.Redirect(w, r, "/signup?error=Email+already+exists", http.StatusSeeOther)
		return
	} else if err != pgx.ErrNoRows {
		http.Redirect(w, r, "/signup?error=Failed+to+check+email", http.StatusSeeOther)
		log.Printf("Failed to query for existing email: %v", err)
		return
	}

	// Hash password
	hashedPassword, err := auth.HashPassword(password)
	if err != nil {
		http.Redirect(w, r, "/signup?error=Failed+to+process+password", http.StatusSeeOther)
		log.Printf("HashPassword error: %v", err)
		return
	}

	// Create user
	params := db.CreateUserParams{
		Name:     username,
		Email:    email,
		Password: hashedPassword,
	}

	user, err := h.Queries.CreateUser(r.Context(), params)
	if err != nil {
		http.Redirect(w, r, "/signup?error=Failed+to+create+user", http.StatusSeeOther)
		log.Printf("CreateUser error: %v", err)
		return
	}

	log.Printf("New user created: %s (ID: %d)", user.Name, user.ID)

	// Redirect to login page after successful signup
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *Handlers) handleNewEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get user ID from session (event creator)
	userID, err := h.Session.ValidateSession(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Parse form data
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/create-event?error=Failed+to+parse+form", http.StatusSeeOther)
		log.Printf("failed to parse form: %v", err)
		return
	}

	// Get form values
	name := r.FormValue("name")
	description := r.FormValue("description")
	startDate := r.FormValue("start_date")

	if name == "" || startDate == "" {
		http.Redirect(w, r, "/create-event?error=Name+and+start+date+are+required", http.StatusSeeOther)
		return
	}

	// Create event with creator_id
	paramsEvent := db.CreateEventParams{
		Name:        name,
		Description: pgtype.Text{String: description, Valid: description != ""},
		CreatorID:   pgtype.Int8{Int64: userID, Valid: true},
		// StartDate:   pgtype.Date{Time: parseDate(startDate), Valid: true},
	}

	event, err := h.Queries.CreateEvent(r.Context(), paramsEvent)
	if err != nil {
		http.Redirect(w, r, "/create-event?error=Failed+to+create+event", http.StatusSeeOther)
		log.Printf("CreateEvent error: %v", err)
		return
	}
	log.Printf("New event created by user %d: %s (ID: %d)", userID, event.Name, event.ID)

	// Automatically join the creator to their own event
	joinParams := db.JoinEventParams{
		AntendeeID: userID,
		EventID:    event.ID,
	}

	_, err = h.Queries.JoinEvent(r.Context(), joinParams)
	if err != nil {
		log.Printf("Failed to auto-join creator to event: %v", err)
		// Don't fail the whole operation, just log the error
	} else {
		log.Printf("Creator (user %d) automatically joined event %d", userID, event.ID)
	}

	// Redirect to feed after successful event creation
	http.Redirect(w, r, "/feed", http.StatusSeeOther)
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

	// Validate session (keep for future use if needed)
	_, err := h.Session.ValidateSession(r)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`<button class="joined-btn" disabled>Login Required</button>`))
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

func (h *Handlers) handleJoinEventFromCard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Printf("handleJoinEventFromCard called: %s", r.URL.Path)

	// Get user ID from session
	userID, err := h.Session.ValidateSession(r)
	if err != nil {
		log.Printf("Session validation failed: %v", err)
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`<button class="joined-btn" disabled>Login Required</button>`))
		return
	}
	log.Printf("User ID from session: %d", userID)

	// Extract event ID from URL path
	eventIDStr := r.URL.Path[len("/api/events/"):]
	if idx := len(eventIDStr) - len("/join"); idx > 0 {
		eventIDStr = eventIDStr[:idx]
	}

	log.Printf("Extracted event ID string: '%s'", eventIDStr)

	var eventID int64
	if _, err := fmt.Sscanf(eventIDStr, "%d", &eventID); err != nil {
		log.Printf("Failed to parse event ID: %v", err)
		http.Error(w, "invalid event ID", http.StatusBadRequest)
		return
	}
	log.Printf("Parsed event ID: %d", eventID)

	// Check if user already joined
	isAttending, err := h.Queries.IsUserAttendingEvent(r.Context(), db.IsUserAttendingEventParams{
		AntendeeID: userID,
		EventID:    eventID,
	})
	if err != nil {
		log.Printf("Error checking attendance: %v", err)
		http.Error(w, "failed to check attendance", http.StatusInternalServerError)
		return
	}

	log.Printf("Is user %d already attending event %d? %v", userID, eventID, isAttending)

	if isAttending {
		w.Write([]byte(`<button class="joined-btn" disabled>Already Joined</button>`))
		return
	}

	// Join the event
	params := db.JoinEventParams{
		AntendeeID: userID,
		EventID:    eventID,
	}

	log.Printf("Attempting to join event with params: %+v", params)

	result, err := h.Queries.JoinEvent(r.Context(), params)
	if err != nil {
		log.Printf("JoinEvent error: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`<button class="join-btn">Join Failed</button>`))
		return
	}

	log.Printf("Successfully joined event. Result: %+v", result)
	log.Printf("User %d joined event %d", userID, eventID)
	w.Write([]byte(`<button class="joined-btn" disabled>Joined ✓</button>`))
}

func (h *Handlers) getEventParticipantCount(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract event ID from URL path
	eventIDStr := r.URL.Path[len("/api/events/"):]
	if idx := len(eventIDStr) - len("/participants/count"); idx > 0 {
		eventIDStr = eventIDStr[:idx]
	}

	var eventID int64
	if _, err := fmt.Sscanf(eventIDStr, "%d", &eventID); err != nil {
		http.Error(w, "invalid event ID", http.StatusBadRequest)
		return
	}

	count, err := h.Queries.CountEventAttendees(r.Context(), eventID)
	if err != nil {
		log.Printf("Error counting attendees: %v", err)
		http.Error(w, "failed to count attendees", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	switch count {
	case 0:
		fmt.Fprint(w, "No participants yet")
	case 1:
		fmt.Fprint(w, "👥 1 participant")
	default:
		fmt.Fprintf(w, "👥 %d participants", count)
	}
}

func (h *Handlers) getEventCreator(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract event ID from URL path
	eventIDStr := r.URL.Path[len("/api/events/"):]
	if idx := len(eventIDStr) - len("/creator"); idx > 0 {
		eventIDStr = eventIDStr[:idx]
	}

	var eventID int64
	if _, err := fmt.Sscanf(eventIDStr, "%d", &eventID); err != nil {
		http.Error(w, "invalid event ID", http.StatusBadRequest)
		return
	}

	creator, err := h.Queries.GetEventCreator(r.Context(), eventID)
	if err != nil {
		log.Printf("Error getting event creator: %v", err)
		http.Error(w, "failed to get event creator", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, "by %s", creator)
}
