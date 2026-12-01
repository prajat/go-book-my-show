# go-book-my-show

A simple Go-based movie booking API and static frontend for browsing movies, viewing seats, holding seats, confirming booking sessions, and releasing expired or cancelled sessions.

## Features

- Serves a static UI from `static/`
- Lists available movies
- Lists seats for a given movie
- Holds a seat for a booking session
- Confirms a booking session
- Releases a booking session
- Uses Redis-backed storage for booking state

## Tech Stack

- Go
- `net/http`
- Redis
- Modular internal packages for adapters, booking, and movies

## Project Structure

- `internal/adapters/redis` — Redis client adapter
- `internal/booking` — booking service, handler, and store
- `internal/movies` — movie listing handlers
- `static/` — frontend assets served at `/`

## API Routes

| Method   | Route                                   | Description               |
| -------- | --------------------------------------- | ------------------------- |
| `GET`    | `/`                                     | Serve the static frontend |
| `GET`    | `/movies`                               | List movies               |
| `GET`    | `/movies/{movieID}/seats`               | List seats for a movie    |
| `POST`   | `/movies/{movieID}/seats/{seatID}/hold` | Hold a seat               |
| `PUT`    | `/sessions/{sessionID}/confirm`         | Confirm a booking session |
| `DELETE` | `/sessions/{sessionID}`                 | Release a booking session |

## Running the Project

1. Start Redis on `localhost:6379`
2. Run the application:

```bash
go run .
```

3. Open the app in your browser at:

```text
http://localhost:8080
```

## Notes

- The app listens on port `8080`
- Redis is required for booking operations
- The main entrypoint wires the HTTP server, booking service, and routes together
