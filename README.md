# email-sequences

API service for creating and managing automated email sequences with AI-generated content.

## Quick Start

```bash
# Development
make dev

# Docker
make up

# View logs
make logs
```

## Features

- AI-powered email content generation
- Automated email sequence management
- Contact management with Apollo integration
- Sequence scheduling and sending
- RESTful API with OpenAPI documentation

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| GET | `/sequences` | List all sequences |
| GET | `/sequences/{id}` | Get sequence by ID |
| POST | `/sequences` | Create new sequence |
| PUT | `/sequences/{id}` | Update sequence |
| DELETE | `/sequences/{id}` | Delete sequence |
| POST | `/sequences/{id}/send` | Send sequence emails |
| GET | `/contacts` | List contacts |
| POST | `/contacts` | Add contact |
| POST | `/generate` | Generate email content |

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `OPENAI_API_KEY` | OpenAI API key | - |
| `APOLLO_API_KEY` | Apollo.io API key | - |
| `DATABASE_PATH` | SQLite database file path | `./data/sequences.db` |
| `OUTPUT_DIR` | Output directory | `./output` |

## Deployment

```bash
# Build and deploy with Docker Compose
make deploy

# Or manually
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build
```

## API Documentation

Once running, visit:
- Swagger UI: http://localhost:8097/docs
- ReDoc: http://localhost:8097/redoc