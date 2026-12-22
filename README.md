# GoGram

A Telegram-style messenger made of two independent parts:

| Folder | Purpose | Stack |
| --- | --- | --- |
| [`backend/`](.) | HTTP API | Go 1.26, `net/http`, pgx v5, PostgreSQL 17 |
| [`frontend/`](https://github.com/OzodhHamzayev/gogram_dev_frontend) | Web app (Mini Telegram) | React 19, TypeScript, Vite 7, Tailwind 4, TanStack Query |

## Features

- Google sign-in (OAuth 2.0 + PKCE)
- Sign-in with a one-time code (OTP) sent by email
- Direct chats: open an existing one or create a new one
- Sending messages, paginated history, and unread counts
- Chat and people search
- Real-time messages over WebSocket
- Profile: name and photo
- Viewing and ending active sessions
- Notification settings, light and dark themes
- Uzbek, English, and Russian

The frontend runs in two modes: `demo` (the default, no backend needed) and `api` (connected to the backend).

## Requirements

- Go 1.26+
- Docker and Docker Compose
- [golang-migrate](https://github.com/golang-migrate/migrate) (`migrate` CLI)
- Node.js 20.19+ (20.x) or 22.12+

## Getting the code

The backend and frontend live in separate repositories:

```sh
mkdir gogram && cd gogram
git clone https://github.com/OzodhHamzayev/gogram_dev.git backend
git clone https://github.com/OzodhHamzayev/gogram_dev_frontend.git frontend
```

## Quick start: demo only

```sh
cd frontend
npm ci
npm run dev
```

Open `http://127.0.0.1:5173` and click the Google button to sign in to the ready-made demo account.

## Full setup

### 1. Backend

```sh
cd backend
cp .env.example .env
make up
make db-up
make run-api
```

Fill in `.env` before running `make up`. PostgreSQL runs on port `5432`, pgAdmin on `5434`, and the API on `8080`.

Check that it works: `curl http://localhost:8080/health` → `{"status": "ok"}`

The app does not read `.env` itself; the Makefile passes the variables in. Use `make run-api` rather than `go run`.

### 2. Google OAuth

1. Create a "Web application" OAuth client in the [Google Cloud Console](https://console.cloud.google.com/apis/credentials).
2. Add `http://127.0.0.1:8080/auth/google/callback` as a redirect URI.
3. Put the client ID and secret in `backend/.env`.

### 3. Connecting the frontend to the backend

Create `frontend/.env.local`:

```sh
VITE_APP_MODE=api
VITE_API_BASE_URL=http://127.0.0.1:8080/api
VITE_WS_URL=ws://127.0.0.1:8080/ws
```

Restart `npm run dev`. Use `127.0.0.1`, not `localhost`: browsers treat them as two different sites, so cookies would stop working.

## Environment variables (`backend/.env`)

| Variable | Default | Notes |
| --- | --- | --- |
| `DB_HOST`, `DB_PORT` | `localhost`, `5432` | Database address |
| `DB_NAME`, `DB_USERNAME`, `DB_PASSWORD` | `postgres`, `user`, empty | Database name and credentials |
| `PGADMIN_DEFAULT_EMAIL`, `PGADMIN_DEFAULT_PASSWORD` | none | pgAdmin login |
| `APP_NAME` | `GoGram` | Application name |
| `APP_ENV` | `development` | In `production`, `COOKIE_SECURE` must be `true` |
| `APP_HOST`, `APP_PORT` | `localhost`, `8080` | Server address |
| `APP_TIME_DURATION` | `30s` | Graceful shutdown timeout |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `COOKIE_SECURE` | depends on `APP_ENV` | When empty, `true` only in `production` |
| `FRONTEND_URL` | `http://127.0.0.1:5173` | Used for CORS, CSRF checks, and the redirect after sign-in |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | empty | Google OAuth credentials |
| `GOOGLE_REDIRECT_URL` | `http://127.0.0.1:8080/auth/google/callback` | Must match the URI registered with Google |
| `SMTP_HOST`, `SMTP_PORT` | `localhost`, `1025` | Mail server that sends OTP emails |
| `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | empty | Mail credentials and sender address |

## API

All paths start with `/api` except `/health`, `/ws`, and `/auth/google/*`. The session is stored in an HttpOnly cookie.

### Authentication

| Method and path | Auth required | Purpose |
| --- | --- | --- |
| `GET /auth/google/login` | no | Redirects to Google |
| `GET /auth/google/callback` | no | Handles the return from Google and creates a session |
| `POST /api/auth/google/start` | no | Returns `{ authorizationUrl }` |
| `POST /api/auth/otp/start` | no | Sends a 6-digit code to `{ email }` |
| `POST /api/auth/otp/verify` | no | Verifies `{ email, code }` and creates a session |
| `GET /api/auth/me` | yes | Current user |
| `POST /api/auth/logout` | no | Signs out |

Each OTP code allows 5 attempts. A new code can be requested after 60 seconds.

### Chats and messages

| Method and path | Auth required | Purpose |
| --- | --- | --- |
| `GET /api/chats` | yes | Lists chats |
| `POST /api/chats/direct` | yes | Opens or creates a chat with `{ userId }` |
| `GET /api/chats/{id}/messages?limit=&cursor=` | yes | Message history |
| `POST /api/chats/{id}/messages` | yes | Sends `{ text, clientId }`; retrying the same `clientId` creates no duplicate |
| `POST /api/chats/{id}/read` | yes | Marks messages as read |
| `GET /api/search?q=` | yes | Searches chats and people |

### Profile, preferences, and sessions

| Method and path | Auth required | Purpose |
| --- | --- | --- |
| `PATCH /api/profile` | yes | Updates the name and photo (`multipart/form-data`) |
| `GET /api/preferences/notifications` | yes | Notification preference |
| `PUT /api/preferences/notifications` | yes | Saves `{ inApp }` |
| `GET /api/sessions` | yes | Active sessions |
| `DELETE /api/sessions/{id}` | yes | Ends another session |
| `GET /health` | no | Server and database status |

### WebSocket

`GET /ws` checks the session cookie and the `Origin` header, then sends JSON events:

| Event | When |
| --- | --- |
| `message.created` | A new message arrives |
| `session.ended` | A session is ended |

Messages are sent over REST. For the JSON shapes, see [`frontend/README.md`](https://github.com/OzodhHamzayev/gogram_dev_frontend#readme).

## Backend structure

| Folder | Purpose |
| --- | --- |
| `cmd/api/` | Entry point |
| `deploy/` | Docker Compose |
| `internal/app/` | Dependency wiring, server, `/health` |
| `internal/auth/` | Google OAuth and sessions |
| `internal/otp/` | One-time codes |
| `internal/user/` | Users, profiles, preferences |
| `internal/chat/` | Chats and members |
| `internal/message/` | Messages and read state |
| `internal/search/` | Search |
| `internal/realtime/` | WebSocket connections and events |
| `internal/middleware/` | CORS, CSRF, `RequireAuth` |
| `internal/platform/` | PostgreSQL and HTTP helpers |
| `internal/config/` | Environment variables |
| `internal/models/` | Shared errors |
| `internal/routes/` | Routes |
| `sql/migrations/` | Database migrations |

Each feature has its own package that holds its handler, service, repository, and models.

## Useful commands

| Where | Command | Purpose |
| --- | --- | --- |
| `backend/` | `go test ./...` | Run the tests |
| `backend/` | `go vet ./...` | Static checks |
| `backend/` | `make db-down` | Roll back all migrations |
| `backend/` | `make down` | ⚠️ Stops the containers and **deletes the database data** |
| `frontend/` | `npm run lint` | ESLint |
| `frontend/` | `npm run build` | Type-check and build into `dist/` |
