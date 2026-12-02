package main

import (
	"log"
	"net/http"
)

func main() {
	srv := &server{store: NewMemoryStore()}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /tracks", srv.listTracks)
	mux.HandleFunc("POST /tracks", srv.addTrack)
	mux.HandleFunc("GET /tracks/{id}", srv.getTrack)
	mux.HandleFunc("DELETE /tracks/{id}", srv.deleteTrack)

	log.Println("crate-api listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
