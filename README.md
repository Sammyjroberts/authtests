# Kratos Quickstart

This is a basic Kratos setup with default configuration for identity management.

## Prerequisites

- Docker and Docker Compose installed
- Enable WSL integration in Docker Desktop if using WSL2

## Quick Start

1. Start the services:
   ```bash
   docker compose up -d
   ```

2. Access the services:
   - Kratos Public API: http://localhost:4433
   - Kratos Admin API: http://localhost:4434
   - Mailslurper (for email testing): http://localhost:4436

## API Endpoints

### Registration
```bash
curl -X GET http://localhost:4433/self-service/registration/api
```

### Login
```bash
curl -X GET http://localhost:4433/self-service/login/api
```

### Create Identity (Admin API)
```bash
curl -X POST http://localhost:4434/admin/identities \
  -H "Content-Type: application/json" \
  -d '{
    "schema_id": "default",
    "traits": {
      "email": "user@example.com",
      "name": {
        "first": "John",
        "last": "Doe"
      }
    }
  }'
```

## Configuration

- `kratos/kratos.yml`: Main Kratos configuration
- `kratos/identity.schema.json`: Identity schema (email/password + optional name)
- `docker-compose.yml`: Docker services configuration

## Features Enabled

- Password authentication
- Email verification
- Account recovery
- TOTP (Time-based One-Time Password)
- WebAuthn
- Lookup secrets
- Link method
- Code method

## Testing

Use Mailslurper at http://localhost:4436 to view emails sent by Kratos for verification and recovery.

## Security Note

This is a development setup with insecure secrets. Change the secrets in `kratos.yml` for production use.