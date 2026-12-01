package main

import (
	"fmt"
	"sort"
	"sync"
)

// Store defines the methods required to store tracks, including
// the addition of tracks, listing, grabbing a track via id, and removing a track from the store
type Store interface {
	Add(t Track) (Track, error)
	List() ([]Track, error)
	Get(id int) (Track, error)
	Delete(id int) error
}

// MemoryStore is a temp db that stores tracks and keys them to ID. Also generates a new ID for the next track
type MemoryStore struct {
	mu     sync.Mutex
	tracks map[int]Track
	nextID int
}

// validation that MemoryStore handles all required store methods
var _ Store = (*MemoryStore)(nil)

// TrackNotFoundError is returned when no track has the given ID.
type TrackNotFoundError struct {
	ID int
}

// Error returns a message that specifies the missing tracks ID.
func (e *TrackNotFoundError) Error() string {
	return fmt.Sprintf("track with ID %d not found", e.ID)
}

// NewMemoryStore creates an empty MemoryStore, with IDs starting at 1.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{tracks: map[int]Track{}, nextID: 1}
}

// Add adds a track to the memory, and increments the ID
func (s *MemoryStore) Add(t Track) (Track, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	t.ID = s.nextID
	s.tracks[t.ID] = t
	s.nextID++
	return t, nil
}

// Delete removes a track from the memory via its ID
func (s *MemoryStore) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tracks[id]; !ok {
		return &TrackNotFoundError{ID: id}
	}

	delete(s.tracks, id)
	return nil
}

// List returns all tracks, ordered by ID.
func (s *MemoryStore) List() ([]Track, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	//intialising the tracks slice to the Capacity of the track map
	tracks := make([]Track, 0, len(s.tracks))

	//adding the tracks in the map to the slice
	for _, track := range s.tracks {
		tracks = append(tracks, track)
	}

	//sorting the slice by ID
	sort.Slice(tracks, func(i, j int) bool {
		return tracks[i].ID < tracks[j].ID
	})

	return tracks, nil
}

// Get returns a track that is stored in memory by its ID
func (s *MemoryStore) Get(id int) (Track, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	t, ok := s.tracks[id]

	if !ok {
		return Track{}, &TrackNotFoundError{ID: id}
	}

	return t, nil
}
