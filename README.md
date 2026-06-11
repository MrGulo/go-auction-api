# Real-Time Bidding API

A high-performance backend architecture for real-time auctions, built with Go. This API allows users to create lots, place bids, and instantly receive updates via WebSockets without refreshing the page.

Designed with a focus on concurrency, data consistency, and graceful infrastructure handling.

---

## Tech Stack & Architecture

This project is built using modern backend technologies to ensure speed and reliability:

* **Language:** Go (Golang 1.26) - utilizing modern `ServeMux` routing.
* **Database:** PostgreSQL - for persistent, reliable storage of lots and bids. Uses pessimistic locking (`FOR UPDATE`) to prevent race conditions during concurrent bidding.
* **Cache:** Redis - for lightning-fast retrieval of the current maximum bid without hitting the main database.
* **Real-Time Communication:** WebSockets (via `gorilla/websocket`) - for pushing live bid updates and auction end notifications to connected clients.
* **Infrastructure:** Docker & Docker Compose - containerized for consistent development and deployment environments.
* **Concurrency:** Goroutines & Channels - custom background workers handle auction closure logic independently of user requests.

---

## Key Features

* **JWT Authentication:** Secure user registration, login, and protected routes.
* **Live Bidding Engine:** Place bids and instantly broadcast the new price to all connected clients via WebSockets.
* **Anti-Sniper Mechanism:** The database enforces strict end-time rules, rejecting late bids even under heavy load.
* **Autonomous Background Worker:** A dedicated goroutine constantly monitors active lots and automatically closes them when their time expires, notifying users via WebSockets.
* **Graceful Shutdown:** Implemented OS signal trapping (SIGINT/SIGTERM) to ensure all active HTTP connections and database transactions finish cleanly before the server shuts down.
* **Data Enrichment:** The active lots list is fetched from PostgreSQL, but current prices are injected from Redis in memory for maximum speed.

---

## Getting Started (Local Development)

Thanks to Docker Compose, you can spin up the entire ecosystem (Go API, PostgreSQL, and Redis) with a single command.

### Prerequisites
* [Docker](https://www.docker.com/products/docker-desktop/) installed and running.

### Installation

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/MrGulo/go-auction-api.git
    cd go-auction-api
    ```

2.  **Start the infrastructure:**
    ```bash
    docker-compose up --build
    ```
    *The API will automatically wait for the database to become ready (Retry Logic).*

3.  **The API is now running at:** `http://localhost:8080`

---

## 📖 API Endpoints Summary

### Authentication
* `POST /register` - Create a new user account.
* `POST /login` - Authenticate and receive a JWT token.

### Lots (Auctions)
* `GET /lots` - Retrieve all currently active lots (Public).
* `POST /lots` - Create a new lot (Requires JWT).

### Bidding & Real-Time
* `POST /bids` - Place a bid on a specific lot (Requires JWT).
* `GET /ws` - Connect to the WebSocket stream to listen for live updates.

---

## How the Background Worker Operates

Instead of relying on cron jobs or delayed message queues, this system utilizes an **Event-Driven Polling Worker** written in pure Go. 
It wakes up every 10 seconds, queries PostgreSQL for expired active lots, updates their status to `closed`, and broadcasts an `Auction ENDED` event through the global WebSocket channel. This ensures absolute reliability even if the server restarts.
