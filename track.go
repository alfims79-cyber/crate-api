package main

// Track json struct containing all variables relevant to a Song
type Track struct {
	ID     int     `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	BPM    float64 `json:"bpm"`
	Key    string  `json:"key"`
	Genre  string  `json:"genre"`
}
