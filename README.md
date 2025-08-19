# TDSE Lab 01 — Minimal HTTP Server in Go (Static files + REST)

This project implements a small HTTP/1.1 web server written from scratch in Go (no web frameworks). It serves static assets from disk (HTML, JS, CSS, images) and exposes a minimal REST API used asynchronously by the frontend application.

The server intentionally processes multiple requests sequentially (non‑concurrently), matching the assignment’s constraints.


## Contents

- Overview and features
- Project layout
- Prerequisites
- Getting started
	- Run with Make (host)
	- Run with Docker
	- Run with Docker Compose
- Architecture
- REST API
- Frontend app
- Evaluation (tests performed)
- Development notes & limitations


## Overview and features

- Simple TCP server on port 8080 using net.Listener (no Go HTTP server or frameworks)
- Manual HTTP parsing and response building (status line, headers, Content‑Length)
- Static file server for `public/` with MIME type detection and path traversal guard
- Minimal REST backend for a contacts “agenda” used via async fetch() calls
- In‑memory storage (resets on restart)
- Small leveled logger (DEBUG/INFO/ERROR)


## Project layout

```
docker-compose.yml
Dockerfile
Makefile
public/
	index.html
	main.js
	styles.css
	...
server/
	database.go      # in-memory Contact store (Add/Get/Delete)
	endpoints.go     # endpoint registry and dispatcher
	logger.go        # tiny leveled logger
	server.go        # TCP listener, HTTP parsing, static files, endpoint handlers
	go.mod           # Go 1.24
bin/
	<os>/server     # build artifacts (created by Make)
```


## Download / Clone

GitHub repository: https://github.com/T-hash06/minimal-go-http

- Clone with Git:

```bash
git clone https://github.com/T-hash06/minimal-go-http.git
cd minimal-go-http
```

- Or download as ZIP (no Git):
	- https://github.com/T-hash06/minimal-go-http/archive/refs/heads/main.zip
	- Extract the ZIP and open the folder in your terminal/IDE.


## Prerequisites

Choose one of the following setups:

- Host build (Make):
	- Go 1.24+
	- make and bash
- Docker/Compose:
	- Docker Engine and the Compose plugin


## Getting started

The server listens on http://localhost:8080 and serves the SPA from `public/`.

### Option A — Run with Make (host)

Build and run for your host OS/ARCH:

```bash
make build
make run
```

Artifacts are written to `bin/<os>/server`. You can override the target platform if needed:

```bash
# Build a Linux binary (e.g., from macOS/Windows)
make build GOOS=linux GOARCH=amd64

# Convenience targets
make build-linux
make build-windows
```

Open your browser at http://localhost:8080.

### Option B — Run with Docker

Build the image and run the container exposing port 8080:

```bash
docker build -t tdse-lab01 .
docker run --rm -p 8080:8080 tdse-lab01
```

The multi‑stage Dockerfile compiles a static Linux binary and ships a scratch‑based final image.

### Option C — Run with Docker Compose

Use Compose to build and start the service:

```bash
docker compose up --build
```


## Architecture

High‑level components:

- Transport: `server/server.go`
	- Listens on TCP `:8080`, accepts connections, and processes them sequentially (no goroutines per connection).
	- Reads the request into a buffer with a short read deadline, then parses a minimal HTTP/1.1 request.
	- Builds responses manually, always setting `Content-Length` and a `Content-Type` (default `application/octet-stream`).

- Routing: `server/endpoints.go`
	- Tiny registry `map[method]map[path]handler]` with `RegisterEndpoint` and `HandleEndpoint`.
	- If an endpoint matches, its handler generates a complete HTTP response; otherwise the static file server runs.

- Static file server: `server/server.go` (function `servePublicFile`)
	- Serves files under `public/`.
	- Defaults `/` to `/index.html`.
	- Uses `mime.TypeByExtension` and `http.DetectContentType` for correct content types.
	- Guards against path traversal by verifying the resolved path stays within `public/`.

- Data layer: `server/database.go`
	- In‑memory `[]Contact` with `AddContact`, `GetContacts`, `DeleteContact` by `Id`.
	- No persistence; data is reset on restart.

- Logging: `server/logger.go`
	- Simple leveled logger; change the global `logger` level as needed.


## REST API

Base URL: `http://localhost:8080`

- GET `/api/ping`
	- Response: `200 OK`, body `Pong\n` (text/plain)

- GET `/api/contacts`
	- Response: `200 OK`, JSON array of contacts
	- Shape:
		```json
		{
			"Id": "id-...",
			"Name": "Ada Lovelace",
			"Phone": "+54 9 11 5555-5555",
			"Email": "ada@example.com",
			"Tag": "Work"
		}
		```

- POST `/api/contacts`
	- Request: JSON. Accepts title‑case or lower‑case keys (`Name`/`name`, etc.).
		```json
		{ "name": "Ada Lovelace", "phone": "...", "email": "...", "tag": "Work" }
		```
	- Response: `201 Created`, returns the created contact (server generates `Id` if missing).

- DELETE `/api/contacts?id=<Id>`
	- Response: `204 No Content` on success; `400` if `id` is missing.


## Frontend app

The SPA under `public/` provides a small contacts UI:

- `index.html`: layout and form/table
- `styles.css`: clean, responsive styling
- `main.js`: async calls to the REST API (load, add, delete), search filter, safe HTML rendering

Open http://localhost:8080 to use the app. Adding a contact sends a POST; the list is retrieved with GET; deletions call DELETE.


## Evaluation (tests performed)

Manual tests executed to validate the prototype:

1. Static assets
	 - Served `index.html`, `main.js`, `styles.css` with correct content types.
	 - Missing file returns `404 Not Found`.
	 - Path traversal attempts (e.g., `GET /../../etc/passwd`) return `403 Forbidden`.

2. REST API
	 - `GET /api/ping` returns `200` with `Pong`.
	 - `GET /api/contacts` returns `[]` initially; grows after POSTs.
	 - `POST /api/contacts` accepts both `name/phone/email/tag` and `Name/Phone/Email/Tag`; returns `201` with an `Id` when not provided.
	 - `DELETE /api/contacts?id=<Id>` removes the item and returns `204`.

3. Sequential (non‑concurrent) handling
	 - Code review confirms requests are handled one at a time: each accepted connection is processed inline without spawning goroutines.
	 - You can observe sequential behavior by issuing multiple long‑running requests; responses are serialized.

4. Browser UX
	 - Adding/listing/deleting contacts works; search filters by name, phone, email, or tag.


## Development notes & limitations

- Non‑concurrent by design: suitable for the assignment, but not for production load.
- In‑memory data store: no persistence; restart clears all contacts.
- Minimal HTTP parsing: adequate for this lab; no chunked encoding, no advanced keep‑alive handling.
- CORS not required (frontend is same origin). HTTPS/HTTP/2 not implemented.
- Change log level in `server/logger.go` by adjusting `var logger = NewLogger(DEBUG)`.
- Add endpoints via `RegisterEndpoint` calls (see `server/server.go` and `endpoints.go`).


---

If you have any issues running the project on your environment, please check your Go/Docker versions and open an issue with your OS details and steps taken.

