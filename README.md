# Discount Calculator with Docker and CI/CD

A small full-stack app built to practise testing, containers and continuous integration.

**Task:** Research Docker and CI/CD, then build a pipeline that tests your own app
**Repository link:** `PASTE YOUR REPOSITORY LINK HERE`

## Contents
1. [Tech stack](#tech-stack)
2. [Architecture](#architecture)
3. [Getting started](#getting-started)
4. [API](#api)
5. [Testing](#testing)
6. [CI pipeline](#ci-pipeline)
7. [Design decisions](#design-decisions)
8. [Research](#research)
9. [Screenshots](#screenshots)
10. [Limitations](#limitations)

## Tech stack
| Area | Technology |
|---|---|
| Frontend | Angular, SCSS |
| Backend | Go, Gin |
| Database | PostgreSQL |
| Containers | Docker, Docker Compose |
| CI | GitHub Actions |

## Architecture
```mermaid
flowchart LR
  U[Angular UI] --> H[Handler] --> S[Service] --> R[Repository] --> D[(PostgreSQL)]
```

```
frontend/src/                  Angular component, SCSS and spec file
backend/main.go                connects the layers
backend/internal/handler/      HTTP requests and responses
backend/internal/service/      business rules
backend/internal/repository/   SQL
Dockerfile                     multi-stage build: UI, then API, then a small image
docker-compose.yml             app and database
.github/workflows/ci.yml       pipeline
screenshots/                   evidence
```

## Getting started
You need Docker Desktop. To run the tests outside Docker you also need Go 1.25 and Node.js 22.

```bash
cp .env.example .env            # Windows: copy .env.example .env
docker compose up -d --build
docker compose ps
```

Open http://localhost:5000. Stop with `docker compose down`; the data stays in the volume.

## API
| Endpoint | Purpose | Response |
|---|---|---|
| `GET /health` | Is the app alive? | `200` `{"status":"ok"}` |
| `GET /discount?price=500&percent=10` | Apply a discount and save | `200` `{"discount":50,"final":450}` |
| `GET /discount?price=abc&percent=10` | Invalid input | `400` with an error message |
| `GET /history` | Last 10 calculations | `200` list |

Price must be 0 to 1,000,000 and percent 0 to 100. Results are rounded to 2 decimals.

## Testing
```bash
cd backend && go mod tidy && go test -v ./...
cd ../frontend && npm ci && npm test
```

| File | What it verifies |
|---|---|
| `handler_test.go` | Health and discount work; text, missing values, negative price and over 100% are rejected |
| `service_test.go` | Results are saved; rejected input is not saved |
| `repository_test.go` | SQL save and read, using a mock database |
| `app.spec.ts` | The page shows the result and the error message |

## CI pipeline
Every push runs one job, **Check test cases pass**:

```mermaid
flowchart LR
  A[Push] --> B[Backend tests] --> C[UI tests] --> D[Build image] --> E[Smoke test]
```

If a step fails, the steps after it are skipped, so a failing test means no image is built. The smoke test starts the app with a real database and calls it.

## Design decisions
| Decision | Why | Trade-off |
|---|---|---|
| Layered backend | Each layer can be tested alone | More files for a small app |
| One image for UI and API | One port, no CORS setup | They cannot be scaled separately |
| Multi-stage build | Build tools stay out of the final image | Longer Dockerfile |
| Fake and mock database in tests | Fast and repeatable | Real SQL is checked only by the smoke test |
| One job | Simple, and a failed test stops the build | The build cannot be rerun alone |
| Non-root user, read-only pipeline permission | Limits damage from an attack | Extra setup |
| SQL placeholders and input limit | Prevents injection and unreasonable input | Prices above 1,000,000 are not supported |
| 10-row history, 10 database connections | Keeps load small | No paging |

## Research
### What problem does Docker solve?
An app may work on one computer and fail on another because versions or settings differ. Docker packages the app with what it needs, so it runs the same way everywhere.

### Image, container and virtual machine
| Term | Meaning |
|---|---|
| Image | A read-only template with the app and its libraries |
| Container | A running or stopped instance of an image; it shares the host's kernel, so it is light |
| Virtual machine | A whole virtual computer with its own operating system; heavier and slower to start |

### Dockerfile, volume and port mapping
- **Dockerfile:** instructions for building an image.
- **Volume:** storage that outlives a container. Here `dbdata` keeps the database.
- **Port mapping:** `5000:5000` connects a port on the computer to a port in the container.

### Integration, delivery and deployment
- **Continuous Integration:** changes are merged often and tested automatically.
- **Continuous Delivery:** tested code is always ready to release, and a person approves it.
- **Continuous Deployment:** every passing change is released automatically.

This project does Continuous Integration only.

### Pipeline, stage, job and runner
- **Pipeline:** the whole automated process (a *workflow* in GitHub Actions).
- **Stage:** a phase such as test or build. GitLab has stages; GitHub Actions orders jobs with `needs`.
- **Job:** a group of steps that run on one runner.
- **Runner:** the machine that runs a job.

### Where do pipeline secrets belong?
In the platform's secret store (GitHub: **Settings → Secrets and variables → Actions**), never in code. Locally, the database password is in `.env`, which is not committed. The pipeline uses a temporary value.

## Screenshots
### Local tests
**Backend**
![Backend tests](screenshots/01-local-tests.png)
**Frontend**
![UI tests](screenshots/01b-ui-tests.png)

### Docker
**Image build**
![Docker build](screenshots/02-docker-build.png)
**Running containers**
![Containers](screenshots/03-container-running.png)
**Application**
![Application](screenshots/04-app-and-history.png)

### Pipeline
**1. Passed, before the change**
![Passed before](screenshots/05-pipeline-passed-before.png)
**2. Failed test, no image built**
![Failed](screenshots/06-pipeline-failed.png)
**3. Failure log**
![Failure log](screenshots/07-failed-log.png)
**4. Passed, after the fix**
![Passed after](screenshots/08-pipeline-passed-after.png)

## Limitations
Not included: deployment, HTTPS, login, load testing and vulnerability scanning.
