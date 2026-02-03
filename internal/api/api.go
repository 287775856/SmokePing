package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"smokeping-go/internal/config"
	"smokeping-go/internal/store"
)

type Server struct {
	Store   store.Store
	Targets []config.Target
}

func (s Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("/health", s.health)
	mux.HandleFunc("/targets", s.targets)
	mux.HandleFunc("/series", s.series)
}

func (s Server) health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (s Server) targets(w http.ResponseWriter, _ *http.Request) {
	data, _ := json.Marshal(s.Targets)
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(data)
}

func (s Server) series(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	target := query.Get("target")
	if target == "" {
		http.Error(w, "target required", http.StatusBadRequest)
		return
	}
	from, err := strconv.ParseInt(query.Get("from"), 10, 64)
	if err != nil {
		http.Error(w, "from required", http.StatusBadRequest)
		return
	}
	to, err := strconv.ParseInt(query.Get("to"), 10, 64)
	if err != nil {
		http.Error(w, "to required", http.StatusBadRequest)
		return
	}
	cf := query.Get("cf")
	if cf == "" {
		cf = "AVERAGE"
	}
	points, err := s.Store.Fetch(target, from, to, cf)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data, _ := json.Marshal(points)
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(data)
}
