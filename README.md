# Chat App

A production-grade 1-to-1 chat app built with:
- **Frontend:** Flutter
- **Backend:** Go + Gin
- **Database:** PostgreSQL
- **Messaging:** Kafka
- **Auth:** Firebase Auth
- **Infra:** AWS EC2 + Docker

## Getting Started

### Prerequisites
- Flutter SDK
- Go 1.22+
- Docker + Docker Compose
- Firebase project

### Local Development
```bash
docker-compose up        # starts PostgreSQL + Kafka
cd backend && go run cmd/server/main.go
cd frontend && flutter run
```
