# Docker and CI/CD Task

| | |
|---|---|
| **Repository** | https://github.com/niranjanavijayk/docker-cicd-task |
| **Submission date** | 17 December 2026 |
| **Assignment** | R&D Task 2: Docker and CI/CD (Backend, API and UI Testing session) |


---

## Table of Contents

1. [Task Completion Summary](#1-task-completion-summary)
2. [Project Overview](#2-project-overview)
3. [Architecture](#3-architecture)
4. [Repository Structure](#4-repository-structure)
5. [Automated Tests](#5-automated-tests)
6. [Setup and Execution](#6-setup-and-execution)
7. [Containerization](#7-containerization)
8. [CI/CD Pipeline](#8-cicd-pipeline)
9. [Evidence](#9-evidence)
10. [Research Findings](#10-research-findings)
11. [Issues Encountered and Resolutions](#11-issues-encountered-and-resolutions)
12. [Production Readiness Gaps](#12-production-readiness-gaps)

---

## 1. Task Completion Summary

Each requirement of the assignment is listed below with its status and supporting evidence.

| Requirement | Status | Evidence |
|---|---|---|
| Application with a `/health` endpoint and at least one additional endpoint | Complete | `/health`, `/discount` and `/history` ([Section 2](#2-project-overview)) |
| Minimum of 3 automated tests, including at least 1 negative test | Complete: 10 tests, 5 of them negative | [Section 5](#5-automated-tests) |
| Dockerfile and application running in a container | Complete | [Section 7](#7-containerization), screenshots 02 to 04 |
| Source published to a personal GitHub repository | Complete | Repository link above |
| GitHub Actions pipeline: run tests on every push, then build the image | Complete | `.github/workflows/ci.yml`, [Section 8](#8-cicd-pipeline) |
| Deliberately failing test, demonstrating that no image is built, followed by a fix | Complete | Runs #1 (passed), #2 (failed), #3 (passed); screenshots 05 to 08 |
| Research answers | Complete | [Section 10](#10-research-findings) |
| Screenshots of a failed and a passed pipeline | Complete | [Section 9](#9-evidence) |

---

## 2. Project Overview

The application is a **discount calculator**. The user enters a price and a discount percentage. The application returns the discount amount and the final price, stores each valid calculation in a database, and exposes the stored history.

Example: a 10% discount on a price of 500 yields a discount of 50 and a final price of **450**.

| Endpoint | Method | Purpose | Example response |
|---|---|---|---|
| `/health` | GET | Reports service availability; used by the container health check | `{"status":"ok"}` |
| `/discount?price=500&percent=10` | GET | Validates input, calculates the result and persists it | `{"discount":50,"final":450}` |
| `/history` | GET | Returns the most recent stored calculations | `[{"price":500,"percent":10,"final":450}]` |

Invalid input is rejected before it reaches the database. Non-numeric values, missing values, negative prices and discounts above 100% return **HTTP 400**, never HTTP 500.

**Technology stack**

| Component | Technology |
|---|---|
| Frontend | Angular, tested with Vitest |
| Backend | Go 1.25 with the Gin framework |
| Database | PostgreSQL 17 (Alpine image) |
| Packaging | Docker and Docker Compose, multi-stage Dockerfile |
| CI/CD | GitHub Actions |

---

## 3. Architecture

A single user action passes through every layer, so each layer is tested separately.

```
Browser (Angular page)
        |
        |  HTTP
        v
Go + Gin backend
+--------------------------------------------------+
|  handler     parses the request, returns JSON     |
|     |                                             |
|  service     applies the business rules           |
|     |                                             |
|  repository  performs database access             |
+--------------------------------------------------+
        |
        |  SQL
        v
PostgreSQL (data persisted in a Docker volume)
```

| Layer | Responsibility |
|---|---|
| handler | HTTP concerns only: query parsing, status codes and JSON output |
| service | Business rules: rejects negative prices and discounts above 100%, and computes the result. Independent of HTTP and SQL. |
| repository | The only component that accesses the database |

Separating these responsibilities allows each layer to be tested in isolation. The handler tests use a fake store (`fakeStore`) in place of PostgreSQL, so they run in milliseconds and require no database.

---

## 4. Repository Structure

```
docker-cicd-task/
├── .github/workflows/ci.yml     GitHub Actions pipeline
├── backend/                     Go + Gin application
│   ├── go.mod, go.sum
│   └── internal/
│       ├── handler/             HTTP layer and handler_test.go
│       ├── service/             business rules and tests
│       └── repository/          database access and tests
├── frontend/                    Angular application
│   └── src/app.spec.ts          UI tests
├── screenshots/                 evidence images (01 to 08)
├── Dockerfile                   multi-stage build
├── docker-compose.yml           application and database services
├── .env.example                 configuration template (copied to .env locally)
└── README.md
```

The `.env` file holds local configuration and is excluded through `.gitignore`. Only `.env.example` is committed.

---

## 5. Automated Tests

The suite contains **10 automated tests**. The assignment required a minimum of 3, including at least 1 negative test.

### Backend (Go): 8 tests

| Package | Test | Type | Verifies |
|---|---|---|---|
| handler | `TestHealth` | Positive | `/health` returns 200 and `{"status":"ok"}` |
| handler | `TestDiscount` | Positive | A 10% discount on 500 returns 200 and `{"discount":50,"final":450}` |
| handler | `TestRejectsText` | Negative | `price=abc` returns 400 |
| handler | `TestRejectsMissingValue` | Negative | A missing `percent` returns 400 |
| handler | `TestRejectsNegativePrice` | Negative | `price=-1` returns 400 |
| handler | `TestRejectsOver100Percent` | Negative | `percent=101` returns 400 |
| repository | `TestSave`, `TestLatest` | Positive | A row can be stored and read back |
| service | `TestApplySavesResult` | Positive | A valid calculation is stored |
| service | `TestApplyDoesNotSaveInvalid` | Negative | An invalid calculation is never stored |

### Frontend (Angular): 2 tests in `app.spec.ts`

| Test | Verifies |
|---|---|
| shows the result | After values are entered, the page displays the final price |
| shows the error for bad input | Invalid input produces an error message instead of a result |

### Testing pyramid

The suite follows the testing pyramid presented in the session. Many fast unit tests cover the service and repository layers. A smaller set of API-level tests exercises the handler through the real router. A few UI tests cover the page. The pipeline also runs a **smoke test** that starts the built container against a real PostgreSQL instance.

### Emphasis on negative testing

The handler suite has four negative tests and two positive tests. Negative cases are weighted more heavily because most defects are found in inputs that should be rejected, not in the happy path.

---

## 6. Setup and Execution

**Prerequisites (Windows):** Go 1.25, Node.js 22 LTS, Git, and Docker Desktop with WSL 2 enabled.

### Running the tests locally

```powershell
cd backend
go mod tidy
go test -v ./...
cd ..

cd frontend
npm ci
npm test
cd ..
```

Expected result: `PASS` and `ok` for the handler, repository and service packages, followed by `2 passed` for the UI tests.

### Running the application in Docker

```powershell
copy .env.example .env
docker compose build
docker compose up -d
docker compose ps
```

After approximately 40 seconds, `docker compose ps` reports both `app` and `db` as **Up (healthy)**.

| Resource | URL |
|---|---|
| Application | http://localhost:5000 |
| History | http://localhost:5000/history |

To stop the services, run `docker compose down`. Adding `-v` also removes the database volume.

---

## 7. Containerization

### Dockerfile: multi-stage build

The image is built in three stages so that build tooling is not included in the final image.

| Stage | Base image | Function |
|---|---|---|
| `frontend` | Node | Runs `npm ci` and `npm run build` to produce the static Angular files |
| `backend` | `golang:1.25-alpine` | Runs `go mod tidy` and compiles a single static binary with `CGO_ENABLED=0` |
| final | `alpine:3.22` | Copies only the binary and the built web files, and runs as a non-root user (`appuser`) |

Benefits: a smaller image, a reduced attack surface (no compilers or source code), and no root privileges at runtime.

### docker-compose.yml: two services

| Service | Image | Configuration |
|---|---|---|
| `app` | `practice-app` (built from the Dockerfile) | Port mapping `5000:5000`; health check on `/health`; starts after the database is healthy |
| `db` | `postgres:17-alpine` | Data stored in the named volume `dbdata`; health check |

Key concepts applied:

- **Port mapping** `5000:5000` forwards host port 5000 to container port 5000.
- **Named volume** `dbdata` preserves database files when the container is removed.
- **Health checks** allow Compose to determine when a service is ready, not merely started.
- **Environment file:** configuration such as the database password is read from `.env` and is never committed.

---

## 8. CI/CD Pipeline

The pipeline is defined in `.github/workflows/ci.yml`. It runs on **every push** as a single job named **Check test cases pass**.

| # | Step | Purpose |
|---|---|---|
| 1 | Set up job, Get the code | Check out the repository |
| 2 | Set up Go | Install the Go toolchain |
| 3 | **Run backend tests** | Execute `go test` for the handler, service and repository packages |
| 4 | Set up Node | Install Node.js |
| 5 | **Run UI tests** | Execute the Angular tests |
| 6 | **Build Docker image** | Reached only if all preceding steps passed |
| 7 | **Smoke test with Postgres** | Start the built image with a real database and verify it responds |
| 8 | Post steps, Complete job | Cleanup |

**Why no image is built when a test fails.** Steps run in sequence, and a failed step stops the job. GitHub marks every later step as skipped. Because the image build follows the tests, a failing test prevents an image from being produced. This ensures that faulty code is never packaged as a deliverable.

### Pipeline history

| Run | Commit message | Result | Outcome |
|---|---|---|---|
| CI #1 | Add app, tests, Docker and pipeline | Passed | All steps succeeded; image built; smoke test passed |
| CI #2 | Break a test on purpose | **Failed** | `TestDiscount` failed; UI tests, image build and smoke test were skipped |
| CI #3 | Fix the test | Passed | All steps succeeded again |

For the intentional failure, the expected value in `TestDiscount` was changed from `450` to `460`. The log identifies the cause directly:

```
handler_test.go:43: body = {"discount":50,"final":450}, want {"discount":50,"final":460}
--- FAIL: TestDiscount
```

The application code was correct and the test expectation was wrong. The pipeline detected the discrepancy within 15 seconds and prevented the image build.

---

## 9. Evidence

### Local tests

**01. Backend tests: PASS lines and `ok` for handler, service and repository**

![Backend tests](screenshots/01-local-tests.png)

**01b. Frontend tests: 2 passed**

![UI tests](screenshots/01b-ui-tests.png)

### Docker

**02. Docker image built without errors**

![Docker build](screenshots/02-docker-build.png)

**03. Containers `app` and `db` running and healthy on port 5000**

![Containers running](screenshots/03-container-running.png)

**04. Application showing a final price of 450, and the stored row on the history page**

![Application and history](screenshots/04-app-and-history.png)

### Pipeline

**05. Pipeline passed (baseline)**

![Pipeline passed before](screenshots/05-pipeline-passed-before.png)

**06. Pipeline failed: backend tests failed, image build skipped**

![Pipeline failed](screenshots/06-pipeline-failed.png)

**07. Failure log: `TestDiscount` FAIL with expected and actual values**

![Failure log](screenshots/07-failed-log.png)

**08. Pipeline passed after the fix**

![Pipeline passed after](screenshots/08-pipeline-passed-after.png)

---

## 10. Research Findings

### 10.1 What problem does Docker solve?

Software depends on more than its own code: the language runtime version, libraries, system packages, environment variables and configuration. The phrase "it works on my machine" typically indicates that the target machine differs in one of these respects.

Docker packages the application **together with all of its dependencies** into a single image that behaves the same on a developer laptop, a test server and production. This provides:

- **Reproducibility:** the same image behaves identically in every environment.
- **Isolation:** applications that require different versions of a tool do not conflict.
- **Fast onboarding:** a new developer runs `docker compose up` instead of installing Go, Node.js and PostgreSQL manually.
- **Disposable test environments:** an environment can be created and discarded within seconds.

In this project, a single `docker compose up -d` command starts the Go application and a PostgreSQL 17 database without any local database installation.

### 10.2 Image, container and virtual machine

| | Image | Container | Virtual machine |
|---|---|---|---|
| Definition | A read-only template containing the application, its libraries and its start command, built in layers | A running instance of an image | A complete computer emulated in software |
| Analogy | A class | An object created from the class | A separate physical machine |
| Own OS kernel | No | No: shares the host kernel | **Yes**: a full guest operating system |
| Start time | Not applicable | Seconds or less | Tens of seconds to minutes |
| Typical size | Tens to hundreds of MB | Image plus a thin writable layer | Often several GB |
| Isolation | Not applicable | Process-level (Linux namespaces and cgroups) | Hardware-level; stronger |

Key points:

- One image can be used to start many containers.
- Images consist of **layers**. Unchanged layers are served from cache, which is why a repeated build is much faster than the first.
- Containers are not lightweight virtual machines. They share the host kernel, which makes them efficient but provides weaker isolation than a VM. For highly untrusted workloads, a VM, or a container running inside a VM, is the safer choice.
- On Windows, Docker Desktop runs Linux containers inside a lightweight WSL 2 virtual machine. For this reason the Virtual Machine Platform feature and WSL 2 must be enabled before Docker starts.

In this project, `practice-app` is the image and `docker-cicd-task-app-1` is the container running it.

### 10.3 Dockerfile, volume and port mapping

**Dockerfile.** A text file containing the instructions for building an image. Each instruction (`FROM`, `WORKDIR`, `COPY`, `RUN`) creates a layer. The Dockerfile in this project is a **multi-stage** build: a Node stage builds the Angular files, a Go stage compiles the backend, and a minimal Alpine stage receives only the results.

Practices applied:

- `package*.json` is copied and `npm ci` is run **before** the remaining source is copied, so the dependency layer stays cached when only application code changes.
- The Go binary is built statically (`CGO_ENABLED=0`) so that it runs on a minimal base image.
- The application runs as a non-root user.

**Volume.** A container's own filesystem is temporary and is removed together with the container. A volume is storage managed by Docker that exists outside the container lifecycle. The `dbdata` volume holds the PostgreSQL files, so the database container can be rebuilt or replaced without losing stored history. Without the volume, every `docker compose down` would erase the data.

**Port mapping.** Each container has its own network namespace. The mapping `5000:5000` has the form `host:container` and forwards traffic from port 5000 on the host to port 5000 in the container, which is why `http://localhost:5000` reaches the application. Port 5432 of the database is intentionally **not** published to the host, so only the application container can reach it. If port 5000 is already in use on the host, only the left-hand value needs to change, for example `8080:5000`.

### 10.4 Continuous integration, delivery and deployment

| Term | Definition | In this project |
|---|---|---|
| **Continuous Integration (CI)** | Changes are merged frequently and each change is built and tested automatically, so defects surface within minutes | Every push runs the backend and UI tests |
| **Continuous Delivery** | Every change that passes is automatically packaged into a release-ready artifact, and a person decides when to release it | The pipeline builds the Docker image after the tests pass and stops there |
| **Continuous Deployment** | Every change that passes is released to production automatically, with no manual approval | Not implemented |

The difference between delivery and deployment is the manual approval step before production.

This project implements **CI and the build stage of delivery**. It does not publish the image to a registry or deploy it. Those would be the next steps.

### 10.5 Pipeline, stage, job and runner

| Term | Definition | Where it appears in this project |
|---|---|---|
| **Pipeline (workflow)** | The complete automated process, defined as code and started by an event such as a push | The workflow named **CI** in `ci.yml` |
| **Stage** | A phase of the process, such as test, build or deploy. GitHub Actions has no formal stage keyword; phases are modeled through jobs and their ordering. GitLab CI has explicit stages. | Tests first, then the image build, then the smoke test |
| **Job** | A group of steps that runs on a single runner. Jobs are independent unless one declares a dependency on another. | One job: **Check test cases pass** |
| **Step** | A single command or action within a job | "Run backend tests", "Build Docker image" |
| **Runner** | The machine that executes a job, either GitHub-hosted (a fresh virtual machine per run) or self-hosted | A GitHub-hosted Linux runner |

**Design decision.** A single job with ordered steps was chosen because the project is small and the image is then built from the code that has just been verified. In a larger project, the work would be split into separate jobs (for example `test` and `build`) connected with `needs:`, so that tests can run in parallel and the build job starts only if the test jobs succeed. The principle is the same in both designs: an early failure stops everything after it.

### 10.6 Where do pipeline secrets belong?

Secrets must **never be stored in the repository**: not in source code, the Dockerfile, `ci.yml` or a committed `.env` file. Git history is permanent, so a secret removed in a later commit can still be recovered from earlier commits, and automated scanners find exposed secrets in public repositories within minutes.

| Location | Intended content |
|---|---|
| **GitHub Actions Secrets** (repository or environment level) | Passwords, API keys and registry tokens used by the pipeline, referenced as `${{ secrets.NAME }}`. Values are masked in logs and are not passed to workflows triggered from forks. |
| **Local `.env` file** (listed in `.gitignore`) | Configuration for local development. Only `.env.example`, containing safe placeholder values, is committed. |
| **Secrets manager** (for example HashiCorp Vault, AWS Secrets Manager or Azure Key Vault) | Production secrets, with rotation and access auditing |

Additional practices:

- Grant each secret the **minimum permission** it needs.
- **Rotate** a secret immediately if it has been exposed.
- Do not print secrets in logs, and do not embed them in image layers, because anyone with access to the image can read them with `docker history`.

In this project, the local database password is read from `.env`, which is not published to GitHub. The pipeline smoke test uses a temporary database with placeholder credentials that exist only for the duration of the run.

---

## 11. Issues Encountered and Resolutions

| Issue | Cause | Resolution |
|---|---|---|
| Docker Desktop reported "Virtual Machine Platform is not enabled" | The Windows features required by WSL 2 were not active | Verified that Virtual Machine Platform and Windows Subsystem for Linux were enabled, confirmed BIOS virtualization was enabled, ran `wsl --update`, confirmed WSL default version 2, and restarted Docker Desktop. The engine then started. |
| Verbose test output exceeded one screenshot | `go test -v` prints many lines | Cleared the terminal, enlarged it and re-ran the tests so a single image shows all `PASS` and `ok` lines |
| Search prompt (`fwd-i-search`) appeared when saving the modified test | Ctrl + S was pressed in the terminal instead of the editor | Exited the prompt, saved the file in the editor, and confirmed the change with `git status` |
| `git diff` opened a pager | Git pages long output by default | Quit the pager and used `git --no-pager diff`. Confirmed in the editor that no test had been removed; the additional diff lines were whitespace alignment applied by `gofmt`. |
| The failure screenshot initially showed only the end of the log | The failing assertion appears earlier in the log than the final exit-code line | Used the log search for `TestDiscount` so the `RUN` line, the expected and actual values, and the `FAIL` line appear together |

---

## 12. Production Readiness Gaps

This project demonstrates a test, package and verify workflow. It is not production-ready. A production release would additionally require:

- **Deployment:** publish the image to a registry (for example GitHub Container Registry) and deploy it to a server or cluster, with a rollback strategy.
- **HTTPS:** TLS certificates, typically terminated by a reverse proxy or load balancer.
- **Authentication and authorization:** the history endpoint is currently open to all callers.
- **Release mode and structured logging:** run Gin in release mode and ship logs to a central system.
- **Load and performance testing:** verify behavior under concurrent requests and with a large history table.
- **Database migrations and backups:** versioned schema changes and a tested restore procedure.
- **Security scanning:** dependency and image vulnerability scans (`npm audit` currently reports warnings) and secret scanning.
- **Branch protection and code review:** require a pull request and a passing **Check test cases pass** check before changes are merged into `main`.
- **Monitoring and alerting:** uptime checks on `/health` and alerts on error rates.