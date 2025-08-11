---
title: One Definition, Many Languages — The gRPC Magic That Changes Everything
paginate: true
theme: gaia
marp: true
---

## The Problem: Polyglot Pain

- Separate client libraries per language
- Docs drift from reality
- Runtime type errors
- Onboarding takes weeks

---

## The Idea: One Contract, Many Languages

- Source of truth: a single `.proto`
- Auto-generate client/server stubs
- Enforce compile-time type safety
- Works across 11+ languages

---

## The Contract (`proto/calculator.proto`)

```proto
service Calculator {
  rpc Add(AddRequest) returns (AddResponse) {}
  rpc Multiply(MultiplyRequest) returns (MultiplyResponse) {}
}
```

---

## Cross-language Call (Sequence)

```mermaid
sequenceDiagram
  participant Python Client
  participant Go Server
  Python Client->>Go Server: Add(a=3, b=5)
  Go Server-->>Python Client: result=8
  Python Client->>Go Server: Multiply(a=6, b=7)
  Go Server-->>Python Client: result=42
```

---

## Codegen Overview

- Go: `buf generate` → Go stubs in `servers/go/gen`
- Python: `grpcio-tools` → Python stubs
- Node.js: dynamic load via `@grpc/proto-loader`
- Java: Maven plugin generates Java stubs

---

## REST vs gRPC (Boilerplate)

- REST: manual routes, serializers, and docs
- gRPC: contract-first, auto stubs, type-safe

---

## Results in Practice

- Netflix reported cutting integration time from weeks to minutes
- Compile-time safety reduces runtime failures
- Contract evolution with backward compatibility

---

## Where it Shines

- Microservices across teams and languages
- Mobile backends with strong contracts
- Real-time systems: streaming and low latency

---

## Live Demo

```bash
make demo
```

One server, many clients — all from one `.proto`.


