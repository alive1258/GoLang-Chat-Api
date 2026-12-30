# Real-Time Chat API

A real-time messaging backend built with **Golang**, **WebSockets**, **PostgreSQL**, and **Redis**. The project focuses on concurrent connections, room-based communication, message persistence, authentication, and scalable real-time messaging.

## Features

### Authentication & Authorization

- User registration and login
- JWT-based authentication
- Secure password hashing
- Protected API endpoints

### Real-Time Communication

- WebSocket connection management
- Real-time message broadcasting
- Private and group messaging
- Room-based communication
- Connection lifecycle management
- Heartbeat and connection health monitoring

### Chat Rooms

- Create chat rooms
- Join and leave rooms
- Manage room participants
- Room-based message distribution

### Messaging

- Send and receive messages
- Persistent message storage
- Retrieve chat history
- Message delivery acknowledgements
- Message read receipts

### Infrastructure

- PostgreSQL for persistent storage
- Redis for caching and Pub/Sub
- Docker and Docker Compose
- Concurrent WebSocket connection handling

## Technology Stack

| Technology        | Purpose                 |
| ----------------- | ----------------------- |
| Go                | Backend development     |
| Echo              | HTTP framework          |
| Gorilla WebSocket | Real-time communication |
| PostgreSQL        | Relational database     |
| GORM              | ORM                     |
| Redis             | Caching and Pub/Sub     |
| JWT               | Authentication          |
| Docker            | Containerization        |

## Project Structure

```text
chat-api/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── auth/
│   │   └── jwt.go
│   ├── config/
│   │   └── config.go
│   ├── handler/
│   │   ├── auth.go
│   │   ├── room.go
│   │   └── ws.go
│   ├── middleware/
│   │   └── auth.go
│   ├── model/
│   │   └── models.go
│   ├── repository/
│   │   ├── postgres.go
│   │   └── redis.go
│   └── ws/
│       ├── client.go
│       ├── hub.go
│       └── message.go
├── migrations/
│   └── 001_init.sql
├── docker-compose.yml
├── .env.example
├── go.mod
├── go.sum
└── README.md
```

## Prerequisites

Make sure you have installed:

- Go 1.23+
- PostgreSQL 15+
- Redis 7+
- Docker and Docker Compose (optional)

## Getting Started

### 1. Clone the Repository

```bash
git clone https://github.com/alive1258/chat-api.git
cd chat-api
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Configure Environment Variables

Create your `.env` file using the example:

```bash
cp .env.example .env
```

For Windows PowerShell:

```powershell
Copy-Item .env.example .env
```

Configure the following variables:

```env
APP_ENV=development
APP_PORT=8080

DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=postgres
DATABASE_PASSWORD=your_password
DATABASE_NAME=chat_db
DATABASE_SSLMODE=disable

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

JWT_SECRET=your_secure_secret
JWT_EXPIRATION=24h
```

### 4. Start PostgreSQL and Redis

Using Docker Compose:

```bash
docker compose up -d
```

### 5. Run Database Migrations

Apply the initial SQL migration using your configured migration workflow.

### 6. Start the Application

```bash
go run cmd/server/main.go
```

The API will be available at:

```text
http://localhost:8080
```

## API Endpoints

Base URL: `/api/v1`

### Authentication

| Method | Endpoint         | Description         |
| ------ | ---------------- | ------------------- |
| POST   | `/auth/register` | Register a new user |
| POST   | `/auth/login`    | Authenticate user   |

### Chat Rooms

| Method | Endpoint           | Description         |
| ------ | ------------------ | ------------------- |
| POST   | `/rooms`           | Create a room       |
| GET    | `/rooms`           | Get available rooms |
| GET    | `/rooms/:id`       | Get room details    |
| POST   | `/rooms/:id/join`  | Join a room         |
| POST   | `/rooms/:id/leave` | Leave a room        |

### Messages

| Method | Endpoint              | Description            |
| ------ | --------------------- | ---------------------- |
| GET    | `/rooms/:id/messages` | Retrieve room messages |
| POST   | `/rooms/:id/messages` | Send a message         |

_Endpoints are part of the planned API and should be updated as implementation progresses._

## WebSocket Communication

Connect to the WebSocket endpoint:

```text
ws://localhost:8080/ws
```

Authentication will be handled using a JWT token.

### Client Events

| Event          | Description              |
| -------------- | ------------------------ |
| `message:send` | Send a message           |
| `room:join`    | Join a chat room         |
| `room:leave`   | Leave a chat room        |
| `typing:start` | Notify typing status     |
| `typing:stop`  | Stop typing notification |
| `message:read` | Mark a message as read   |

### Server Events

| Event               | Description           |
| ------------------- | --------------------- |
| `message:new`       | Receive a new message |
| `user:online`       | User connected        |
| `user:offline`      | User disconnected     |
| `typing:started`    | Someone is typing     |
| `typing:stopped`    | Typing stopped        |
| `message:delivered` | Message delivered     |
| `message:read`      | Message read          |

### Example Message Payload

```json
{
  "event": "message:send",
  "data": {
    "room_id": "room-uuid",
    "content": "Hello everyone!"
  }
}
```

## Architecture

The application follows a layered architecture:

- **Handler:** Processes HTTP and WebSocket requests.
- **Auth:** Handles JWT generation and validation.
- **Middleware:** Provides authentication and request protection.
- **Model:** Defines database entities.
- **Repository:** Manages PostgreSQL and Redis operations.
- **WebSocket:** Manages connections, clients, rooms, and message broadcasting.

## Development Commands

```bash
# Run application
go run cmd/server/main.go

# Download dependencies
go mod download

# Clean dependencies
go mod tidy

# Format Go code
go fmt ./...

# Run tests
go test ./...

# Run tests with race detection
go test -race ./...

# Build application
go build -o bin/chat-api ./cmd/server
```

## Future Improvements

- [ ] Refresh token management
- [ ] Message editing and deletion
- [ ] File and image sharing
- [ ] Redis Pub/Sub for distributed WebSocket servers
- [ ] Online/offline presence tracking
- [ ] Typing indicators
- [ ] Message delivery and read receipts
- [ ] Message search
- [ ] Rate limiting
- [ ] Reconnection and message recovery
- [ ] Swagger API documentation
- [ ] Unit and integration testing
- [ ] Production deployment and monitoring

## Engineering Focus

This project explores practical backend engineering concepts:

- Go concurrency and goroutines
- WebSocket connection lifecycle management
- Channel-based communication
- Real-time event broadcasting
- Database transactions and indexing
- Redis Pub/Sub and distributed messaging
- Authentication and authorization
- Scalable backend architecture

## License

This project is licensed under the MIT License.

---

**Developed by [Zamirul Kabir](https://github.com/alive1258)**

GitHub: [@alive1258](https://github.com/alive1258)
