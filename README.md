# One Definition, Many Languages: gRPC Polyglot

This project demonstrates how a single Protocol Buffers schema becomes the source of truth for a polyglot gRPC system. We generate language-specific stubs from one `.proto` file and run a Go server with clients in Python, Node.js, and Java — all interoperating over the same API.

## 🎯 What's Inside

- **One schema**: `proto/calculator.proto` - The single source of truth
- **Go server**: `servers/go` - gRPC server with health checks
- **Multi-language clients**: 
  - `clients/python` - Python client with grpcio-tools
  - `clients/node` - Node.js client with dynamic proto loading
  - `clients/java` - Java client with Maven codegen
- **Dockerized build and run scripts** for live demo
- **Slides**: `docs/slides.md` with sequence diagrams and talking points

## 🚀 Quick Start: Live Demo

```bash
# From the project root
make demo
```

This command:
- Builds the Go server and all clients
- Starts the server
- Runs Python, Node.js, and Java clients against it
- Shows outputs, then shuts everything down

## 📋 Prerequisites

- Docker and Docker Compose
- Make (optional, for convenience)
- Internet access to pull base images and Maven/npm modules

## 🔧 Step-by-Step Demo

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

## 📊 Demo Output

When you run the demo, you'll see:

```
[PYTHON] Connecting to server-go:50051
[PYTHON] Add(3,5) = 8.0
[PYTHON] Multiply(6,7) = 42.0

[NODE] Connecting to server-go:50051
[NODE] Add(10,20) = 30
[NODE] Multiply(2.5,4) = 10
```

## 🎓 Why This Matters

- **One `.proto` file** defines the API once
- **Automatic code generation** produces strongly-typed client/server stubs across languages
- **Compile-time type safety** reduces runtime errors and documentation drift
- **Zero boilerplate** compared to REST APIs

## 🔄 REST vs gRPC Comparison

| Aspect | REST | gRPC |
|--------|------|------|
| Contract Definition | Manual routes + docs | Single `.proto` file |
| Code Generation | Manual stubs | Auto-generated |
| Type Safety | Runtime validation | Compile-time |
| Documentation | Separate, can drift | Generated from schema |
| Language Support | Per-language libraries | 11+ languages from one schema |

## 🏗️ Repository Layout

```
proto/
  calculator.proto          # Single source of truth
servers/
  go/
    Dockerfile
    main.go                 # Go gRPC server
    go.mod
clients/
  python/
    Dockerfile
    client.py               # Python client
  node/
    Dockerfile
    package.json
    client.js               # Node.js client
  java/
    Dockerfile
    pom.xml
    src/main/java/com/example/Client.java  # Java client
docs/
  slides.md                 # Presentation slides
Makefile                    # Demo orchestration
docker-compose.yml          # Multi-service setup
scripts/
  demo.sh                   # Demo automation
```

## 📖 Slides

Slides are in Markdown (with Mermaid diagrams) at `docs/slides.md`.

To render static HTML via Marp (Dockerized):

```bash
make slides
# Output: docs/slides.html
```

## 🔧 Development

### Local Development (without Docker)

```bash
# Install buf
go install github.com/bufbuild/buf/cmd/buf@v1.34.0

# Generate Go stubs
buf generate

# Run Go server locally
cd servers/go
go mod tidy
go run main.go
```

### Adding New Languages

1. Add a new client directory under `clients/`
2. Create Dockerfile with language-specific codegen
3. Add service to `docker-compose.yml`
4. Update `scripts/demo.sh`

## 🐛 Troubleshooting

- **Port conflicts**: Change `50051` in `servers/go/main.go` and `docker-compose.yml`
- **Corporate proxy**: Configure Docker's proxy settings accordingly
- **Java build issues**: The Java client has known Maven configuration issues

## 📈 Real-World Impact

- **Netflix** reduced integration time from weeks to minutes using this approach
- **Google** uses gRPC internally for all microservices
- **Uber** standardized on gRPC for mobile backends

## 📄 License

MIT

## 👤 Author

**ShivangiRay** - shivangiray1703@gmail.com

---

*This demo showcases the power of contract-first API development with gRPC, demonstrating how one definition can serve multiple languages while maintaining type safety and reducing integration complexity.*


