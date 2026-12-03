# D&D Dashboard

---

## Table of Contents

- [Prerequisites](#prerequisites)
- [Local Hosts Setup](#local-hosts-setup)
- [Getting Started](#getting-started)
  - [1. Copy environment files](#1-copy-environment-files)
  - [2. Start the Docker stack](#2-start-the-docker-stack)
  - [3. Set up the frontend](#3-set-up-the-frontend)
- [Running Backend Tests](#running-backend-tests)
- [API Documentation](#api-documentation)
- [Project Structure](#project-structure)
  - [Root](#root)
  - [Backend](#backend)
  - [Frontend](#frontend)
- [Architecture Overview](#architecture-overview)
  - [Backend](#backend-1)
  - [Frontend](#frontend-1)

---

## Prerequisites

- [Docker Desktop](https://www.docker.com/products/docker-desktop/)
- [Node.js 18+](https://nodejs.org/) and npm (for the frontend)
- [Go 1.26+](https://go.dev/dl/) (only needed to run backend tests locally)

---

## Local Hosts Setup

The frontend dev server and backend CORS are both configured to use `dnd-dashboard.com` as the local hostname. Add the 
following entries to your hosts file so the domain resolves to localhost.

**Windows** — open `C:\Windows\System32\drivers\etc\hosts` as Administrator:

```
127.0.0.1   dnd-dashboard.com api.dnd-dashboard.com
```

---

## Getting Started

### 1. Copy environment files

There are two `.env` files to create — one at the project root (used by Docker Compose and the backend) and one inside the `frontend` directory.

**Root:**
```bash
cp .env.example .env
```

**Frontend:**
```bash
cp frontend/.env.example frontend/.env
```

Review both files and update any values as needed. The defaults work for local development without changes.

<details>
<summary>Root <code>.env</code> reference</summary>

| Variable              | Description                                                        | Default                                             |
|-----------------------|--------------------------------------------------------------------|-----------------------------------------------------|
| `ENVIRONMENT`         | Runtime environment. Set to `production` to enable secure cookies. | `development`                                       |
| `HOST`                | Application hostname                                               | `localhost`                                         |
| `PORT`                | Port the Go server listens on inside the container                 | `7788`                                              |
| `DB_USER`             | MySQL username                                                     | `local_user`                                        |
| `DB_PASSWORD`         | MySQL password                                                     | `password`                                          |
| `DB_DRIVER`           | Database driver                                                    | `mysql`                                             |
| `DB_NAME`             | Database name                                                      | `dnd`                                               |
| `DB_HOST`             | Database host (Docker service name)                                | `dnd_mysql`                                         |
| `DB_PORT`             | Database port                                                      | `3306`                                              |
| `TEST_DB_HOST`        | Host for the test database (accessible from the host machine)      | `0.0.0.0`                                           |
| `EXPOSE_PORT`         | Host port the API is exposed on                                    | `7788`                                              |
| `EXPOSE_DB_PORT`      | Host port the main database is exposed on                          | `56741`                                             |
| `TEST_EXPOSE_DB_PORT` | Host port the test database is exposed on                          | `56742`                                             |
| `JWT_SECRET`          | Secret used to sign JWT tokens. Change this in production.         | `change_this_to_a_long_random_secret_in_production` |
| `ADMIN_USERNAME`      | Username for the seeded admin account                              | `JBrokenshire`                                      |
| `ADMIN_PASSWORD`      | Password for the seeded admin account                              | `password`                                          |

</details>

<details>
<summary>Frontend <code>.env</code> reference</summary>

| Variable               | Description                                 | Default                             |
|------------------------|---------------------------------------------|-------------------------------------|
| `VUE_APP_API_BASE_URL` | Base URL the frontend uses to reach the API | `http://api.dnd-dashboard.com:7788` |

</details>

---

### 2. Start the Docker stack

From the project root, run:

```bash
docker compose up --build
```

This starts two services:

- **`dnd_api`** — the Go backend with live reload via `CompileDaemon`. The API will be available at `http://api.dnd-dashboard.com:7788`.
- **`dnd_mysql`** — MySQL 8.0. The API container waits for a healthy database before starting.

On first run the backend automatically runs all database migrations and seeds the roles and default admin user.

To stop the stack:

```bash
docker compose down
```

---

### 3. Set up the frontend

Install dependencies:

```bash
cd frontend
npm install
```

Start the development server:

```bash
npm run serve
```

The app will be available at `http://dnd-dashboard.com:8080`.

Other available scripts:

| Command         | Description              |
|-----------------|--------------------------|
| `npm run build` | Build for production     |
| `npm run lint`  | Run ESLint with auto-fix |

---

## Running Backend Tests

The test suite connects to a dedicated test database. Start it using the separate test Compose file (from the project root):

```bash
docker compose -f docker-compose-test.yml up -d
```

This starts a single `dnd_mysql_test` container exposed on `TEST_EXPOSE_DB_PORT` (default `56742`). It uses the same `.env` file as the main stack.

Once the container is healthy, run the tests from the backend directory:

```bash
cd backend
go test ./tests... -v
```

To stop the test database when finished:

```bash
docker compose -f docker-compose-test.yml down
```

---

## API Documentation

Swagger documentation is generated automatically at startup using `swag`. Once the Docker stack is running, the docs are available at:

```
http://api.dnd-dashboard.com:7788/swagger/index.html
```

---

## Project Structure

### Root

```
dnd-dashboard/
├── .dockerignore                 # Docker ignore
├── .env.example                  # Example ENV file
├── .gitignore                    # Git ignore
├── CHANGELOG.md                  # Changelog
├── docker-compose.yml            # Docker compose stack (API & MYSQL DB)
├── docker-compose-test.yml       # Test docker compose stack (Test MYSQL DB)
├── README.md                     # Readme
├── .github/
│   ├── workflows/                # GitHub CI Actions
│   └── pull_request_template.md  # PR template
├── backend/                      # Go API
└── frontend/                     # Vue2 Frontend
```

---

### Backend

```
backend/
├── go.mod                        # Module name: "dnd"
├── go.sum
├── api/
│   ├── server.go                 # Server struct: holds Echo, DB, Repos, and Dependencies
│   ├── handlers/                 # API endpoint handlers
│   ├── requests/                 # API endpoint request objects
│   ├── responses/                # API endpoint response objects
│   └── routes/                   # API endpoint routes
├── assets/
│   └── files/                # Local file storage target directory
├── cmd/
│   └── api/
│       └── api.go                # Entry point: initialises logger, server, validator, and routes
├── config/                       # SysConfig singleton loaded from environment variables
├── db/
│   ├── db.go                     # DB init, migration runner, Paginate() scope helper
│   ├── migrations/
│   │   ├── list/                 # Individual migrations
│   │   └── process/              # Migrations runner
│   ├── models/                   # GORM models
│   ├── repositories/             # Database access layer
│   └── seeders/                  # Data seeders (called on start-up)
├── docker/
│   └── Dockerfile                # Alpine-based image with CompileDaemon for live reload
├── docs/                         # swaggo generate documentation
├── pkg/
│   ├── middleware/               # Middleware functions
│   ├── file_storage/             # Storage interface, local implementation
│   ├── logging/                  # Server logger
│   ├── validation/               # Custom echo validator
│   ├── closer/                   # io.Closer helper utilities
│   └── go-migrations/            # Forked migration library
├── services/                     # Application logic later
└── tests/                        # Integration tests
    ├── base_test.go              # TestMain, shared test helpers (RunAuthorisedTestCase, etc.)
    ├── helpers/                  # Test helpers (TestServer/TestCase structs and DB connection)
    ├── dependency_tests/         # Dependency unit tests
    └── mocks/                    # Test mocks
```

---

### Frontend

```
frontend/
├── .env.example
├── .eslintrc.js
├── babel.config.js
├── jsconfig.json
├── package.json
├── postcss.config.js
├── tailwind.config.js            # Custom D&D colour palette (ink, gold, ember) and breakpoints
├── vue.config.js                 # Dev server host (dnd-dashboard.com) and @core alias
├── public/
└── src/
    ├── main.js                   # Vue bootstrap: VeeValidate, plugins, global component registration
    ├── App.vue                   # Root component: layout wrapper, conditional PageHeader, router-view
    ├── global-components.js      # Globally registers FeatherIcon, ValidationObserver, ValidationProvider
    ├── @core/                    # Internal component library
    │   ├── components/
    │   │   └── feather-icon/     # FeatherIcon wrapper component
    │   ├── mixins/
    │   │   └── ui/forms/         # togglePasswordVisibility mixin
    │   └── utils/
    ├── assets/                   # Static images, SVGs and global CSS
    ├── components/               # Reusable Vue components
    ├── layouts/                  # Reusable Vue layouts
    ├── libs/                     # 3rd-party libraries setup
    ├── router/
    │   ├── index.js              # VueRouter with global beforeEach auth guard
    │   └── routes/               # Page route definitions and metadata
    ├── services/                 # Axios interface, API request callers
    ├── store/
    │   ├── index.js              # Vuex root store
    │   └── modules/              # Vuex storage modules
    └── views/                    # Vue pages
```

---

## Architecture Overview

### Backend

The backend is an [Echo](https://echo.labstack.com/) HTTP server written in Go, using [GORM v1](https://v1.gorm.io/) with MySQL 8.0.

**Request lifecycle:**
1. Every request passes through the logging and recovery middleware registered in `routes.go`.
2. Routes that require authentication pass through `JWTAuth`, which validates the `Authorization: Bearer <token>` header and sets `userID` on the Echo context.
3. Handlers bind and validate the request, build a data transfer object, and call the relevant service method.
4. Services contain all business logic and interact with the database through repositories.
5. Responses are wrapped in a consistent JSON envelope via the helpers in `api/responses/`.

**Auth flow:**
- `POST /auth/register` and `POST /auth/login` return a short-lived access token (15 minutes, JWT) in the response body and a long-lived refresh token (7 days, JWT) as an HttpOnly cookie.
- `POST /auth/refresh` reads the cookie and issues a new access token without requiring credentials.
- `POST /auth/logout` overwrites the cookie with an expired value.

**Database:**
Migrations run automatically at startup in order. Seeders run after migrations and are idempotent — they skip records that already exist.

**File storage:**
The `Store` interface (`pkg/file_storage/store.go`) abstracts file operations. The current implementation (`LocalStorage`) serves files from `assets/files/` on disk. The `File` database model exists for future metadata management.

---

### Frontend

The frontend is a Vue 2 SPA using Vuex for state and Vue Router for navigation.

**Auth flow:**
- On login or register, the access token is stored in `sessionStorage`. The HttpOnly refresh token cookie is managed automatically by the browser.
- The Axios instance in `services/api.js` attaches the access token to every request. On a 401 response it attempts a silent token refresh before retrying the failed request.
- The router's `beforeEach` guard checks authentication on every navigation and redirects unauthenticated users to `/login`.
- Route meta flags control access: `requiresAuth` (redirect to `/login`), `requiresAdmin` (redirect to `/404`), and `guestOnly` (redirect to `/` if already authenticated).

**Styling:**
Tailwind CSS with a custom D&D-themed colour palette. Primary colours are `ink` (dark brown), `gold` (warm yellow), and `ember` (rusty red).
