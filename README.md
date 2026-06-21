# Go IPTV Backend

A Go (Golang 1.26) backend for managing IPTV customers, profiles, and live HLS streams. It provides JWT authentication, real‑time stream status via Socket.IO, MySQL persistence, and a built‑in setup/migration tool.

## Features

- **User authentication** (JWT) for the admin dashboard.
- **TV profiles** with pricing, duration, and type (basic, standard, premium, ultra).
- **TV customers** – activation, expiry, stream tokens for IPTV clients.
- **Stream management** – create, start, stop streams using FFmpeg (HLS output).
- **HLS proxy** – secure streaming with Basic auth for IPTV players.
- **Real‑time stream status** – Socket.IO broadcasts `stream.status.changed` events.
- **CLI setup** – `go run setup.go` creates the database, runs SQL migrations, and seeds sample data.
- **Seeder** – 1000 test customers, 4 profiles, and an admin user are inserted on demand.

## Technologies

- **Go 1.26**
- **Gin** – HTTP framework
- **JWT** (golang-jwt) – authentication
- **MySQL** – data storage (with raw SQL, no ORM)
- **Socket.IO** (go-socket.io) – real‑time communication
- **FFmpeg** – external binary for HLS streaming
- **bcrypt** – password hashing
- **Faker** – seed data generation

## Prerequisites

- [Go 1.26+](https://go.dev/dl/)
- MySQL 8.0+ (or MariaDB)
- [FFmpeg](https://ffmpeg.org/) installed and accessible in your PATH (or set `FFMPEG_BINARY` in `.env`)
- (Optional) An IPTV client that supports HLS and Basic authentication

## Quick Start

1. **Clone the repository**
   ```bash
   git clone https://github.com/frzfrsfra3/samplebackendcrudgolanguagelistcustomers.git
   cd go_backend
   ```
2. **Configure environment**
    Create a .env file (copy from the example below) in the project root:
    env

    PORT=3000
    JWT_SECRET=your-very-long-random-secret
    DB_HOST=localhost
    DB_USER=root
    DB_PASSWORD=yourpassword
    DB_NAME=goiptv
    HLS_BASE_PATH=/var/www/stream/channels
    FFMPEG_BINARY=ffmpeg

        HLS_BASE_PATH must exist and be writable.

        FFMPEG_BINARY can be an absolute path or just ffmpeg if it’s in your PATH.

3. **Setup database & seed data**
    bash

    go run setup.go

    This will:

        Create the database if it doesn’t exist.

        Run all SQL migrations from database/migrations/.

        Clear existing data and seed:

            Admin user (email: admin@example.com, password: password)

            4 TV profiles

            1000 TV customers with random names and active subscriptions.

    Run the server
    bash

    go run main.go

    The API will be available at http://localhost:3000 (or the port you set in .env).

Project Structure
text

go_backend/
├── config/                # Loads .env into a Config struct
├── database/              # DB connection + SQL migrations
│   └── migrations/        # Ordered .sql files
├── handlers/              # Gin HTTP handlers (auth, profiles, tv, streams, hls proxy)
├── middleware/             # JWT authentication middleware
├── routes/                # (empty, routing is in main.go)
├── seed/                  # Data seeder (runs during setup)
├── services/              # Business logic (auth, profiles, tv, streams, ffmpeg)
├── socket/                # Socket.IO server & broadcasting
├── utils/                 # Pagination helpers
├── main.go                # Entrypoint – configures Gin & Socket.IO
├── setup.go               # Database creation, migrations, and seeding
├── go.mod                 # Module dependencies
└── .env.example           # (you create this) environment variables

API Endpoints

All endpoints under /api are prefixed. Admin endpoints require a JWT token in the Authorization: Bearer <token> header.
Auth

    POST /api/auth/login
    Body: { "email": "...", "password": "..." }
    Returns: { "token": "...", "user": { ... } }

TV Profiles (admin only)

    POST /api/tv_profiles/index – paginated list
    Body: { "page": 1, "per_page": 10, "q": "search term" }

    POST /api/tv_profiles/create – create profile
    Body: { "title": "Basic", "profile_type": "basic", "days": 30, "price_usd": 25.0 }

    GET /api/tv_profiles/get/:id – single profile

    POST /api/tv_profiles/update – update
    Body: { "id": 1, "title": "Updated", ... }

    POST /api/tv_profiles/delete – delete
    Body: { "id": 1 }

TV Customers (admin only)

    POST /api/tvs/index – paginated list (includes computed activate_status_exp)
    Body: { "page": 1, "per_page": 10, "q": "search" }

    POST /api/tvs/pending – customers with activate_status = 'pending'

    GET /api/tvs/get_profiles – profiles for activation (returns profiles array)

    POST /api/tvs/create – create customer
    Body: { "first_name": "John", "last_name": "Doe", "username": "john_doe", "password": "secret", "phone_number": "+123456789", "profile_id": 1 }

    GET /api/tvs/get/:id – customer details + list of profiles

    POST /api/tvs/update – update customer
    Body: { "id": 1, "first_name": "Jane", ... }

    POST /api/tvs/activate – activate/renew subscription
    Body: { "id": 1, "profile_id": 2 }

    POST /api/tvs/delete – delete customer
    Body: { "id": 1 }

    POST /api/tvs/activate_or_cancel – set activate status
    Body: { "id": 1, "status": "active" } (status can be "active", "pending", "cancel", etc.)

Streams (admin only)

    GET /api/streams?page=1&per_page=10 – paginated list

    POST /api/streams – create stream
    Body: { "title": "My Stream", "slug": "my-stream", "source_url": "http://example.com/playlist.m3u8", "source_type": "hls", "profile_id": 1 }

    GET /api/streams/:id – stream details

    PUT /api/streams/:id – update stream

    DELETE /api/streams/:id – delete stream

    POST /api/streams/:id/start – start FFmpeg streaming (asynchronous)

    POST /api/streams/:id/stop – stop streaming

HLS Proxy (for IPTV clients)

    GET /api/stream/auth – validate stream token
    Use X-Token header or ?token=... query param.

    GET /api/stream-auth-check – Basic auth validation (no slug)

    GET /api/stream-auth-check/:slug – Basic auth validation with stream slug check

    GET /api/hls-proxy/:slug/:file?username=...&password=... – serve HLS files (m3u8/ts) with Basic auth.

Socket.IO

    Namespace: /

    Event emitted: stream.status.changed
    Payload: { "stream": { "id": 123, "status": "active" } }

Real‑Time Stream Status

The Socket.IO server broadcasts stream.status.changed whenever a stream’s status changes (starting, active, inactive). Clients can connect to /socket.io/ and listen to this event.
HLS Output & FFmpeg

Streams are restreamed/transcoded using FFmpeg. The output is written to HLS_BASE_PATH/<slug>/. The process is managed asynchronously – when a stream is started, it returns immediately while FFmpeg runs in the background. The stream’s pid and status are updated in the database, and a SignalR‑like event is broadcast to all connected WebSocket clients.
Migration System

SQL files in database/migrations/ are applied alphabetically. The setup.go script handles this automatically. You can add new .sql files following the numbering convention.
Seed Data

The seeder (seed/seed.go) truncates all tables and inserts:

    Admin user – email admin@example.com, password password

    4 TV profiles (Basic, Standard, Premium, Ultra)

    1000 TV customers with random names, phone numbers, and active subscriptions

To re‑seed the database, run go run setup.go again.
Security Notes

    Change the default admin password immediately after first login.

    Use a strong JWT_SECRET in production.

    The .env file is not committed; keep it secure.

    HLS proxy endpoints are publicly accessible – consider restricting them with a reverse proxy or firewall in production.