package handlers

import (
	"log"
	"net/http"
	"strings"

	"github.com/raresNagy/movey/internal/auth"
	"github.com/raresNagy/movey/internal/components"
	"github.com/raresNagy/movey/internal/data/db"
)

// Handlers holds dependencies for HTTP handlers.
type Handlers struct {
	Queries *db.Queries
	Session *auth.Session
}

// New constructs a Handlers instance.
func New(q *db.Queries) *Handlers {
	return &Handlers{
		Queries: q,
		Session: &auth.Session{Queries: q},
	}
}

// RegisterRoutes registers all routes onto the provided ServeMux.
func (h *Handlers) RegisterRoutes(mux *http.ServeMux) {

	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	mux.HandleFunc("/", h.handleIndex)
	mux.HandleFunc("/signup", h.handleSignup)
	mux.HandleFunc("/login", h.handleLogin)
	mux.HandleFunc("/feed", h.handleFeed)
	mux.HandleFunc("/create-event", h.handleCreateEventPage)

	mux.HandleFunc("/api/new-user", h.handleNewUser)
	mux.HandleFunc("/api/new-event", h.handleNewEvent)
	mux.HandleFunc("/api/join-event", h.handleJoinEvent)
	mux.HandleFunc("/api/events/", h.handleEventAPIRoutes)
	mux.HandleFunc("/api/users", h.getUsers)
	mux.HandleFunc("/api/check-login", h.checkLogin)
	mux.HandleFunc("/api/logout", h.handleLogout)
}

func (h *Handlers) handleIndex(w http.ResponseWriter, r *http.Request) {
	// Check if user has valid session
	_, err := h.Session.ValidateSession(r)
	if err == nil {
		// Valid session exists, redirect to feed
		http.Redirect(w, r, "/feed", http.StatusSeeOther)
		return
	}
	
	// No valid session, show landing page
	username := h.Session.GetUsername(r)
	component := components.Home(username)
	component.Render(r.Context(), w)
}

func (h *Handlers) handleLogin(w http.ResponseWriter, r *http.Request) {
	// Check if already logged in
	_, err := h.Session.ValidateSession(r)
	if err == nil {
		http.Redirect(w, r, "/feed", http.StatusSeeOther)
		return
	}
	
	// Get error message from query parameter if present
	errorMsg := r.URL.Query().Get("error")
	components.Login(errorMsg).Render(r.Context(), w)
}

func (h *Handlers) handleSignup(w http.ResponseWriter, r *http.Request) {
	// Check if user already has a valid session
	_, err := h.Session.ValidateSession(r)
	if err == nil {
		// User is already logged in, redirect to feed
		http.Redirect(w, r, "/feed", http.StatusSeeOther)
		return
	}

	// Get error message from query parameter if present
	errorMsg := r.URL.Query().Get("error")
	components.Signup(errorMsg).Render(r.Context(), w)
}

func (h *Handlers) handleFeed(w http.ResponseWriter, r *http.Request) {
	// Require valid session to view feed
	_, err := h.Session.ValidateSession(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	events, err := h.Queries.GetEvents(r.Context())
	if err != nil {
		log.Printf("Failed querying events\n %v", err)
	}

	username := h.Session.GetUsername(r)
	component := components.Feed(events, username)
	component.Render(r.Context(), w)
}

func (h *Handlers) handleCreateEventPage(w http.ResponseWriter, r *http.Request) {
	// Require valid session to create events
	_, err := h.Session.ValidateSession(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Get error message from query parameter if present
	errorMsg := r.URL.Query().Get("error")
	username := h.Session.GetUsername(r)
	components.CreateEvent(errorMsg, username).Render(r.Context(), w)
}

func (h *Handlers) handleLogout(w http.ResponseWriter, r *http.Request) {
	h.Session.LogoutUser(w, r)
}

func (h *Handlers) handleEventAPIRoutes(w http.ResponseWriter, r *http.Request) {
	// Route based on the path
	path := r.URL.Path
	
	log.Printf("Event API route: %s %s", r.Method, path)
	
	// Check if it's a participant count request
	// Pattern: /api/events/{id}/participants/count
	if r.Method == http.MethodGet {
		if strings.HasSuffix(path, "/participants/count") {
			log.Printf("Routing to getEventParticipantCount")
			h.getEventParticipantCount(w, r)
			return
		}
		
		// Check if it's a creator request
		// Pattern: /api/events/{id}/creator
		if strings.HasSuffix(path, "/creator") {
			log.Printf("Routing to getEventCreator")
			h.getEventCreator(w, r)
			return
		}
	}
	
	// Pattern: /api/events/{id}/join
	if r.Method == http.MethodPost {
		if strings.HasSuffix(path, "/join") {
			log.Printf("Routing to handleJoinEventFromCard")
			h.handleJoinEventFromCard(w, r)
			return
		}
	}
	
	// Default: get all events
	if r.Method == http.MethodGet {
		log.Printf("Routing to getEvents (default)")
		h.getEvents(w, r)
		return
	}
	
	http.Error(w, "not found", http.StatusNotFound)
}
