package handlers

import (
	"log"
	"net/http"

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
	mux.HandleFunc("/feed", h.handleFeed)

	mux.HandleFunc("/api/new-user", h.handleNewUser)
	mux.HandleFunc("/api/new-event", h.handleNewEvent)
	mux.HandleFunc("/api/join-event", h.handleJoinEvent)
	mux.HandleFunc("/api/users", h.getUsers)
	mux.HandleFunc("/api/events", h.getEvents)
	mux.HandleFunc("/api/check-login", h.checkLogin)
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

func (h *Handlers) handleFeed(w http.ResponseWriter, r *http.Request) {

	events, err := h.Queries.GetEvents(r.Context())
	if err != nil {
		log.Printf("Failed querying events\n %v", err)
	}

	component := components.Feed(events)
	component.Render(r.Context(), w)
}
