package main

import (
	"encoding/json"
	"net/http"
)

// server holds the dependencies of the http handlers
type server struct {
	store Store
}

// listTracks returns all tracks as a JSON array
func (s *server) listTracks(w http.ResponseWriter, r *http.Request) {
	tracks, err := s.store.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(tracks)
}

// AddTrack adds a track to the db
func (s *server) addTrack(w http.ResponseWriter, r *http.Request) {
	var t Track
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	track, err := s.store.Add(t)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(track)

}
