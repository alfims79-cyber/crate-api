# crate-api

A Go REST API to manage a track library for DJing. Stores Tracks with BPM, key and genre.

Built with the Go standard library only (`net/http`, `encoding/json`), no frameworks.

## Endpoints
 
| Method | Path | Description | Success |
| --- | --- | --- | --- |
| `GET` | `/tracks` | List all tracks, ordered by ID | `200 OK` |
| `POST` | `/tracks` | Add a track | `201 Created` |
| `GET` | `/tracks/{id}` | Get one track | `200 OK` |
| `DELETE` | `/tracks/{id}` | Delete a track | `204 No Content` |
 
Errors: `400 Bad Request` for invalid JSON or a non-numeric ID, `404 Not Found` for an unknown track.

### Track
 
```json
{
  "id": 1,
  "title": "Strobe",
  "artist": "deadmau5",
  "bpm": 128,
  "key": "8A",
  "genre": "progressive"
}
```
 
`key` uses Camelot notation (e.g. `8A`), the system DJs use for harmonic mixing. `id` is assigned by the server.

## Running locally
 
Requires Go 1.22 or later.
 
```bash
git clone git@github.com:alfims79-cyber/crate-api.git
cd crate-api
go run .
```
 
The server listens on `http://localhost:8080`.
 
```bash
# add a track
curl -i -X POST localhost:8080/tracks \
  -d '{"title":"Strobe","artist":"deadmau5","bpm":128,"key":"8A","genre":"progressive"}'
 
# list tracks
curl -i localhost:8080/tracks
 
# get and delete one
curl -i localhost:8080/tracks/1
curl -i -X DELETE localhost:8080/tracks/1
```
## Project structure
 
```
main.go       starts the server and registers routes
handlers.go   HTTP handlers
store.go      Store interface and a thread-safe in-memory implementation
track.go      the Track model
```

Handlers depend on the `Store` interface rather than a concrete type, so the in-memory store can be swapped for a database without changing the HTTP layer.

## Roadmap
 
- [x] CRUD endpoints with an in-memory store
- [ ] Search filters: `?minBpm=&maxBpm=&key=&genre=`
- [ ] Input validation
- [ ] Unit tests for the store and handlers
- [ ] `GET /tracks/{id}/compatible`: tracks that mix well, by Camelot key and BPM range
- [ ] Docker: multi-stage Dockerfile and Docker Compose with PostgreSQL
- [ ] CI/CD with GitHub Actions
- [ ] Metrics with Prometheus and a Grafana dashboard