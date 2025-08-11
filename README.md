## One Definition, Many Languages: gRPC Polyglot Demo

This project demonstrates how a single Protocol Buffers schema becomes the source of truth for a polyglot gRPC system. We generate language-specific stubs from one `.proto` file and run a Go server with clients in Python, Node.js, and Java — all interoperating over the same API.

### What’s inside
- One schema: `proto/calculator.proto`
- Go server: `servers/go`
- Clients: `clients/python`, `clients/node`, `clients/java`
- Dockerized build and run scripts for a live demo
- Slides with sequence diagrams and talking points: `docs/slides.md`

### Prerequisites
- Docker and Docker Compose
- Make (optional, for convenience)
- Internet access to pull base images and Maven/npm modules

### Quick start: Live demo

```bash
# From the project root
make demo
```

What this does:
- Builds the Go server and all clients
- Starts the server
- Runs Python, Node.js, and Java clients against it
- Shows outputs, then shuts everything down

### Step-by-step

```bash
# 1) Build images and generate stubs (Go via buf, Python via grpcio-tools, Java via Maven)
docker compose build

# 2) Start server in the background
docker compose up -d server-go

# 3) Run clients one by one
docker compose run --rm client-python
docker compose run --rm client-node
docker compose run --rm client-java

# 4) Tear down
docker compose down
```

### Slides

Slides are in Markdown (with Mermaid diagrams) at `docs/slides.md`.

To render static HTML via Marp (Dockerized):

```bash
make slides
# Output: docs/slides.html
```

### Why this matters
- One `.proto` file defines the API once
- Automatic code generation produces strongly-typed client/server stubs across languages
- Compile-time type safety reduces runtime errors and documentation drift

### REST vs gRPC (high level)
- REST typically involves manual route definitions, request/response typing, and docs that can drift
- gRPC centralizes the contract in `.proto`, auto-generates stubs, and enforces compile-time safety across languages

### Repository layout

```
proto/
  calculator.proto
servers/
  go/
    Dockerfile
    main.go
    go.mod
clients/
  python/
    Dockerfile
    client.py
  node/
    Dockerfile
    package.json
    client.js
  java/
    Dockerfile
    pom.xml
    src/main/java/com/example/Client.java
docs/
  slides.md
Makefile
docker-compose.yml
scripts/
  demo.sh
```

### Troubleshooting
- If ports conflict, change `50051` in `servers/go/main.go` and `docker-compose.yml`
- If you’re behind a corporate proxy, configure Docker’s proxy settings accordingly

### License
MIT


