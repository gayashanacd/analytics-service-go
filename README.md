# analytics-service-go

[![Go](https://img.shields.io/badge/Go-1.26-blue?logo=go&logoColor=white)](https://golang.org/)
[![gRPC](https://img.shields.io/badge/gRPC-1.79.3-blue?logo=grpc&logoColor=white)](https://grpc.io/)
[![License](https://img.shields.io/badge/License-MIT-green)](LICENSE)

A minimal **Go + gRPC service** for tracking user events and providing simple analytics.  
Designed as a learning project to practice **Go**, **gRPC**, and **Protocol Buffers** for backend services.

---

## Features

- Track user events via gRPC (`TrackEvent`)  
- Return total tracked events (`GetStats`)  
- Demonstrates:  
  - Go modules & project structure  
  - gRPC service implementation  
  - Protocol Buffers message contracts  
  - In-memory event storage (for simplicity)  

---

## Tech Stack

- **Backend**: Go 1.26  
- **gRPC**: `google.golang.org/grpc`  
- **Protobuf**: `google.golang.org/protobuf`  
- **Testing**: Postman (gRPC requests)  

---

## Folder Structure

```text
analytics-service-go/
│
├── analytics.proto         # Protocol buffer definitions
├── go.mod                  # Go module file
├── server.go               # gRPC server implementation
└── analytics/              # Generated Go files from proto
    ├── analytics.pb.go
    └── analytics_grpc.pb.go