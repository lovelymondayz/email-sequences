# email-sequences

## System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                      email-sequences                         │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐     │
│  │   Client     │───▶│   FastAPI   │───▶│  Services   │     │
│  │  (HTTP/REST) │    │   (8097)    │    │  (Business) │     │
│  └─────────────┘    └─────────────┘    └─────────────┘     │
│                              │                    │         │
│                              ▼                    ▼         │
│                       ┌─────────────┐    ┌─────────────┐   │
│                       │   SQLite    │    │  External   │   │
│                       │   (db)      │    │   APIs      │   │
│                       └─────────────┘    └─────────────┘   │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

## Tech Stack

| Layer | Technology |
|-------|------------|
| Language | Python 3.11+ |
| Framework | FastAPI |
| Server | Uvicorn |
| Database | SQLite |
| ORM | SQLAlchemy |
| Validation | Pydantic |
| AI | OpenAI API |
| Email Data | Apollo API |
| Testing | pytest |
| Containerization | Docker |

## Design Decisions

- **FastAPI**: Async support, automatic OpenAPI docs, Pydantic validation
- **SQLite**: Lightweight storage for email sequences and contact data
- **OpenAI Integration**: AI-powered email content generation
- **Apollo API**: Email finding and verification
- **Service Layer**: Separates sequence logic from API routes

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