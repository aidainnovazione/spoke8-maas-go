# MaaS-Go Microservices Platform

A comprehensive Mobility as a Service (MaaS) platform built with Go, featuring microservices for trip management, notifications, and OpenTripPlanner (OTP) integration.

## Overview

This project implements a scalable microservices architecture for managing public transportation data, trip planning, and user notifications. It leverages modern Go technologies and follows cloud-native best practices.

## Architecture

The platform consists of four main microservices:

### 1. **Trip Manager**
Manages trip planning, trip data, and integrates with external systems for route optimization.

**Key Features:**
- Trip planning and management
- Integration with OTP (OpenTripPlanner) for route calculations
- DSRM (Data Service Resource Manager) client integration
- Real-time trip variation notifications
- gRPC and REST API endpoints
- PostgreSQL with TimescaleDB for time-series data

**Tech Stack:**
- Echo web framework
- gRPC with gRPC Gateway
- PostgreSQL + TimescaleDB
- Protocol Buffers

### 2. **Notification Manager**
Handles push notifications to mobile devices using Firebase Cloud Messaging (FCM).

**Key Features:**
- Firebase Cloud Messaging integration
- User notification preferences management
- Real-time push notifications
- gRPC and REST API endpoints
- PostgreSQL with TimescaleDB for storage

**Tech Stack:**
- Firebase Admin SDK
- Echo web framework
- gRPC with gRPC Gateway
- PostgreSQL + TimescaleDB

### 3. **OTP Builder**
Manages OpenTripPlanner graph building and instance deployment on Kubernetes.

**Key Features:**
- OTP graph building orchestration
- Kubernetes-based OTP instance management
- MQTT-based build status messaging
- MinIO integration for graph storage
- Build job scheduling and monitoring
- PostgreSQL for build metadata

**Tech Stack:**
- Kubernetes client-go
- MinIO for object storage
- MQTT for messaging
- Echo web framework
- gRPC with gRPC Gateway

### 4. **OTP Builder Agent**
A worker agent that performs the actual OTP graph building operations.

**Key Features:**
- NeTEx data processing
- OTP graph building from transit feeds
- MQTT communication with OTP Builder
- MinIO integration for data retrieval
- Standalone executable for distributed builds

**Tech Stack:**
- OTP (OpenTripPlanner) JAR integration
- MQTT client
- MinIO client
- Echo web framework

## Technology Stack

- **Language:** Go 1.24
- **Web Framework:** Echo v4
- **Database:** PostgreSQL 17, TimescaleDB
- **Messaging:** MQTT (Eclipse Paho)
- **Object Storage:** MinIO
- **Container Orchestration:** Kubernetes
- **RPC:** gRPC with gRPC Gateway
- **Authentication:** JWT (JSON Web Tokens), Casbin for authorization
- **Logging:** Zap (uber-go)
- **Configuration:** Viper
- **API Documentation:** Swagger/OpenAPI
- **Firebase:** FCM for push notifications

## Project Structure

```
maas-go/
├── cmd/                          # Application entry points
│   ├── notification-manager/     # Notification service main
│   ├── otp/                      # OTP Builder service main
│   ├── otp-builder-agent/        # OTP Builder Agent main
│   └── trip-manager/             # Trip Manager service main
├── internal/                     # Private application code
│   ├── notification-manager/     # Notification service logic
│   ├── otp/                      # OTP Builder logic
│   ├── otp-builder-agent/        # OTP Builder Agent logic
│   └── trip-manager/             # Trip Manager logic
├── pkg/                          # Shared libraries
│   ├── authz/                    # Authorization utilities
│   ├── configloader/             # Configuration loading
│   ├── dsrm/                     # DSRM client
│   ├── k8s/                      # Kubernetes utilities
│   ├── logger/                   # Logging utilities
│   ├── minio/                    # MinIO configuration
│   ├── mqtt/                     # MQTT client
│   ├── notification-client/      # Notification client library
│   ├── otp/                      # OTP client library
│   └── utils/                    # Common utilities
├── proto/                        # Protocol Buffer definitions
├── docker/                       # Dockerfiles for each service
├── docker-compose.yaml           # Local development setup
├── Makefile                      # Build automation
└── sqlc.yaml                     # SQL code generation config
```

## Prerequisites

- **Go:** 1.24 or higher
- **Docker & Docker Compose:** For local development
- **PostgreSQL:** 17 (handled by docker-compose)
- **Protocol Buffers Compiler:** `protoc` with Go plugins
- **Make:** For build automation
- **MinIO:** Object storage (for OTP services)
- **MQTT Broker:** For messaging between OTP services
- **Kubernetes:** For OTP instance deployment (production)

## Getting Started

### 1. Clone the Repository

```bash
git clone <repository-url>
cd maas-go
```

### 2. Start Local Database Services

```bash
docker-compose up -d
```

This starts three PostgreSQL instances:
- **Trip Manager DB:** `localhost:5438`
- **OTP Builder DB:** `localhost:5439`
- **Notification Manager DB:** `localhost:5441`

### 3. Configure Services

Each service has a configuration file in its `cmd/<service>/res/configuration.yaml`. Update these files with your environment-specific settings:

- Database connection strings
- MQTT broker addresses
- MinIO endpoints
- Firebase credentials (for Notification Manager)
- Kubernetes configuration (for OTP Builder)

**Important for Notification Manager:**

The Notification Manager requires a Firebase service account JSON file to send push notifications via Firebase Cloud Messaging (FCM). You need to:

1. Create a Firebase project at [Firebase Console](https://console.firebase.google.com/)
2. Generate a service account key (Project Settings → Service Accounts → Generate New Private Key)
3. Save the JSON file to `cmd/notification-manager/assets/` with a descriptive name
4. Update the Firebase configuration in `cmd/notification-manager/res/configuration.yaml` to point to your JSON file

**Note:** The Firebase credentials file is not included in this repository for security reasons. You must provide your own credentials file.

### 4. Generate Protocol Buffers

```bash
# Generate all proto files
make proto-otp
make proto-trip-manager
make proto-notification-manager
```

### 5. Generate SQL Code (Optional)

```bash
make sqlc-generate
```

### 6. Build Services

```bash
# Build all services
go build -o bin/trip-manager ./cmd/trip-manager
go build -o bin/notification-manager ./cmd/notification-manager
go build -o bin/otp ./cmd/otp
go build -o bin/otp-builder-agent ./cmd/otp-builder-agent
```

## API Documentation

Each service exposes Swagger/OpenAPI documentation:

- **Trip Manager:** `http://localhost:8080/swagger/`
- **Notification Manager:** `http://localhost:8081/swagger/`
- **OTP Builder:** `http://localhost:8082/swagger/`

## Development

### Building for Production

```bash
# Create production builds
make release
```

### Publishing Releases

```bash
# Publish using goreleaser
make publish
```

## Service Communication

- **gRPC:** Primary inter-service communication protocol
- **REST API:** External client access via gRPC Gateway
- **MQTT:** Asynchronous messaging for OTP build events
- **HTTP/JSON:** Integration with external systems (DSRM, etc.)

## Security

- **JWT Authentication:** All services support JWT-based authentication
- **Casbin Authorization:** Role-based access control
- **TLS/SSL:** Configurable for gRPC and HTTPS endpoints
- **Firebase Credentials:** Service account JSON files should never be committed to version control. Add them to `.gitignore`

## Logging

All services use structured logging via Zap:
- Configurable log levels
- Log rotation via Lumberjack
- JSON and console output formats

## Database Migrations

Migrations are handled automatically at service startup using Goose:
- Migration files in `internal/<service>/repository/migrations/`
- Automatic schema versioning
- Rollback support

## Monitoring & Health Checks

Each service provides:
- Health check endpoints
- Version information endpoints
- Metrics endpoints (when configured)

## Configuration

Services use Viper for configuration management:
- YAML configuration files
- Environment variable overrides
- Command-line flag support