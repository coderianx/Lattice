# Lattice

A Go backend that starts as an authentication service and is built to grow into a **massive, scalable social media platform**.

> **Vision:** begin with a single auth service — then user profiles, a social graph, content feeds, notifications and real-time messaging — and evolve into a horizontally scalable social platform. Authentication is the first and most critical stone of that road.

## Tech Stack

| Component | Choice |
|-----------|--------|
| Language | Go 1.27 |
| Router | [chi v5](https://github.com/go-chi/chi) |
| Database | PostgreSQL + [pgx v5](https://github.com/jackc/pgx) |
| Authentication | [golang-jwt v5](https://github.com/golang-jwt/jwt) (access tokens), bcrypt (password hashing) |
| Media | ImageKit.io REST API (avatar uploads) |
| Testing | testify + standard library — unit, integration, fuzz |

## Architecture

```
Lattice/
├── backend/
│   ├── main.go              # entrypoint: .env loading, DB connection, HTTP server
│   └── internal/
│       ├── handlers/        # HTTP layer — auth, users and posts handlers + the router
│       ├── media/           # ImageKit.io client — avatar uploads and deletions
│       ├── middlewares/     # Bearer-token authentication middleware
│       ├── models/          # request types and JWT claims (wire contracts are tested)
│       ├── repository/      # database access layer — all SQL lives here
│       └── store/           # connection pool, schema bootstrap, SQLSTATE helpers
├── LICENSE
└── go.mod
```

## API

The endpoints under `/api/v1/auth` are public; everything under `/api/v1/users` and `/api/v1/posts` requires an `Authorization: Bearer <token>` header. All of them are covered by tests.

| Method | Path | Request | Responses |
|--------|------|---------|-----------|
| POST | `/api/v1/auth/register` | `{name, username, password}` | `201 user_registered` · `400` validation · `409 username_already_taken` |
| POST | `/api/v1/auth/login` | `{username, password}` | `200 {token, refresh_token}` · `401 invalid_credentials` |
| POST | `/api/v1/auth/refresh` | `{refresh_token}` | `200 new pair` · `401 invalid_refresh_token` |
| GET | `/api/v1/users/me` | — | `200 profile` · `401` |
| POST | `/api/v1/users/me/avatar` | multipart `avatar` field | `200 avatar_updated` · `400 invalid_file / file_too_large / unsupported_media_type` · `401` |
| GET | `/api/v1/users/{username}` | — | `200 profile` · `400 invalid_username` · `404 user_not_found` |
| POST | `/api/v1/posts` | `{content, tags?}` | skeleton — validates but does not persist yet · `400 invalid_content / invalid_tag` |
| DELETE | `/api/v1/posts/{id}` | — | `200 post_deleted` · `400 invalid_post_id` · `404 post_not_found` |

## Security Design

- Passwords are hashed with **bcrypt (cost 12)**; plain text is never stored and input above the 72-byte bcrypt limit is rejected outright (bcrypt's silent truncation cannot bite).
- Access tokens are **HS256-signed JWTs** with a 30 minute lifetime, carrying `user_id` and `username` claims; the middleware pins the algorithm, so `none`-algorithm and cross-algorithm confusion attacks fail closed.
- Refresh tokens are 32 bytes of `crypto/rand`; the database stores **only their SHA-256 hash** — a database leak exposes no usable tokens.
- Refresh tokens are **single-use**: every refresh issues a new pair and atomically consumes the old row (`DELETE ... RETURNING`) — replay attacks and double rotation are impossible. Presenting an expired token also removes its row.
- Login failures answer a uniform `401 invalid_credentials` — username enumeration is closed.
- Post deletion enforces ownership in the `WHERE` clause; unknown posts and someone else's posts answer the same `404`, so probing cannot reveal which posts exist.
- Avatar uploads are capped at 5 MB and sniffed by magic bytes (JPEG/PNG/WebP). The WebP signature is checked manually, because `http.DetectContentType` does not recognize WebP.

## Quick Start

Requirements: Go 1.27+, a running PostgreSQL.

```bash
cp backend/.env.example backend/.env
# fill in DB_URL and JWT_SECRET in .env
# generate a strong secret: openssl rand -base64 32

cd backend
go run .
```

The server listens on `:8080` by default and shuts down gracefully on `SIGINT`/`SIGTERM`. Tables are created automatically at startup (`store.CreateTables`).

## Testing

```bash
go test -race ./...                 # unit tests — no database needed
go test -tags=integration ./...     # end-to-end flows — needs DB_URL + a live Postgres
```

Coverage philosophy: every DB-free branch is a unit test; everything that touches SQL is an integration test.

- **Unit** — validation helpers with boundary values (username 3–32, password 8–72, content ≤ 1000, tags ≤ 10 × ≤ 32); token generation with parse-back verification; hash helpers against known SHA-256 vectors; the JSON wire contracts of every request type; the DB-free contract of every handler (malformed JSON, invalid fields, missing/oversized/non-image uploads, malformed ids, missing secrets) — asserted exact: status, content type and body; five fuzz targets for determinism and invariants.
- **Integration** — register → login → refresh with rotation and replay rejection; profile lookup by id and by username; deleted accounts answering 404 under still-valid tokens; post deletion through the real router including ownership (a stranger's delete touches nothing).

The integration suite provides its own `JWT_SECRET`; the only external requirement is `DB_URL` pointing at a live Postgres.

## License

[MIT](LICENSE)
