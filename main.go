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

	log.Println("crate-api listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
