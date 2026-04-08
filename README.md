# go-ms — Task Manager Microservices

Projet d'apprentissage Go microservices avec **Fiber**, **gRPC**, **Kafka**, **PostgreSQL** et **MongoDB**.

## Architecture

```
                          ┌─────────────────┐
           HTTP :8000     │   api-gateway   │  Rate limiting · CORS · JWT validation
           ─────────────► │   (Fiber)       │  Reverse proxy vers les services
                          └────────┬────────┘
                                   │ HTTP (fasthttp)
              ┌────────────────────┼────────────────────┐
              ▼                    ▼                    ▼
   ┌──────────────────┐ ┌──────────────────┐ ┌──────────────────┐
   │  user-service    │ │ project-service  │ │   task-service   │
   │  HTTP :3001      │ │ HTTP :3002       │ │ HTTP :3003       │
   │  gRPC :50051     │ │                  │ │                  │
   │  PostgreSQL      │ │ PostgreSQL       │ │ MongoDB          │
   └──────────────────┘ └──────┬───────────┘ └────────┬─────────┘
            ▲                  │ gRPC (UserExists)     │ Kafka publish
            └──────────────────┘                       │ (task.created / task.updated)
                                                       ▼
                                          ┌──────────────────────┐
                                          │ notification-service │
                                          │ Kafka consumer       │
                                          │ MongoDB              │
                                          └──────────────────────┘
```

## Services

| Service              | Port  | Base de données | Communication         |
|----------------------|-------|-----------------|----------------------|
| `api-gateway`        | 8000  | —               | HTTP reverse proxy   |
| `user-service`       | 3001  | PostgreSQL      | HTTP REST + gRPC     |
| `project-service`    | 3002  | PostgreSQL      | HTTP REST + gRPC client |
| `task-service`       | 3003  | MongoDB         | HTTP REST + Kafka    |
| `notification-service` | —  | MongoDB         | Kafka consumer       |

## Stack technique

- **Go 1.25** — Go Workspace (`go.work`) pour le monorepo
- **Fiber v2** — Framework HTTP (routing, middlewares, graceful shutdown)
- **gRPC** — Communication inter-services (user → project)
- **Kafka** (kafka-go) — Événements asynchrones (task.created, task.updated)
- **PostgreSQL** (pgx v5) — user-service, project-service
- **MongoDB** (mongo-driver v2) — task-service, notification-service
- **JWT RS256** — Authentification (clé privée dans user-service, clé publique dans api-gateway)
- **zerolog** — Logs JSON structurés
- **Docker Compose** — Orchestration locale

## Architecture interne (Clean Architecture)

Chaque service suit la même structure en couches :

```
Handler (Fiber/gRPC)
    ↓ appelle
UseCase (interfaces — logique métier)
    ↓ appelle
Repository (interfaces — accès base de données)
    ↓
Base de données (PostgreSQL / MongoDB)
```

Les dépendances vont toujours vers l'intérieur. Le **domaine** n'a aucune dépendance externe.

## Routes API (via api-gateway :8000)

### Auth (public — sans JWT)
| Méthode | Route                        | Description              |
|---------|------------------------------|--------------------------|
| POST    | `/api/v1/auth/register`      | Créer un compte          |
| POST    | `/api/v1/auth/login`         | Se connecter (→ JWT)     |

### Users (protégé)
| Méthode | Route                        | Description              |
|---------|------------------------------|--------------------------|
| GET     | `/api/v1/users/:id`          | Obtenir un profil        |
| PUT     | `/api/v1/users/:id`          | Mettre à jour un profil  |

### Projects (protégé)
| Méthode | Route                        | Description              |
|---------|------------------------------|--------------------------|
| POST    | `/api/v1/projects`           | Créer un projet          |
| GET     | `/api/v1/projects`           | Lister ses projets       |
| GET     | `/api/v1/projects/:id`       | Obtenir un projet        |
| PUT     | `/api/v1/projects/:id`       | Modifier un projet       |
| DELETE  | `/api/v1/projects/:id`       | Supprimer un projet      |

### Tasks (protégé)
| Méthode | Route                        | Description              |
|---------|------------------------------|--------------------------|
| POST    | `/api/v1/tasks`              | Créer une tâche          |
| GET     | `/api/v1/tasks?project_id=X` | Lister les tâches        |
| GET     | `/api/v1/tasks/:id`          | Obtenir une tâche        |
| PUT     | `/api/v1/tasks/:id`          | Modifier une tâche       |
| PATCH   | `/api/v1/tasks/:id/status`   | Changer le statut        |
| DELETE  | `/api/v1/tasks/:id`          | Supprimer une tâche      |

## Lancer le projet

### Prérequis
- Go 1.25+
- Docker & Docker Compose
- `openssl` (pour générer les clés JWT)

### 1. Générer les clés JWT RS256

```bash
make gen-keys    # → user-service/keys/private.pem + public.pem
make copy-keys   # → copie la clé publique vers api-gateway/keys/
```

### 2. Démarrer l'infrastructure et les services

```bash
make up
```

Docker Compose démarre dans l'ordre :
1. PostgreSQL, MongoDB, Zookeeper, Kafka (avec health checks)
2. user-service (attend PostgreSQL)
3. project-service (attend PostgreSQL + user-service)
4. task-service (attend MongoDB + Kafka)
5. notification-service (attend MongoDB + Kafka)
6. api-gateway (attend les 3 services HTTP)

### 3. Vérifier que tout tourne

```bash
make ps
curl http://localhost:8000/health
```

### 4. Arrêter

```bash
make down   # stoppe et supprime les volumes
```

## Développement

```bash
# Compiler tous les services localement
make build

# Lancer tous les tests
make test

# Lancer les tests avec verbose
make test-verbose

# Régénérer les fichiers protobuf
make proto

# Voir les logs des services
make logs
```

## Bonnes pratiques illustrées

| Pratique | Où |
|---|---|
| **Clean Architecture** | Chaque service : Handler → UseCase → Repository |
| **Interfaces pour tout** | Repository, UseCase, Publisher, UserClient, Notifier → testables avec mocks |
| **JWT sans appel réseau** | api-gateway valide le token avec la clé publique locale |
| **Header X-User-ID** | Gateway extrait le `user_id` du JWT et l'injecte en header |
| **gRPC inter-service** | project-service vérifie l'existence d'un user via gRPC (pas HTTP) |
| **Kafka non-bloquant** | task-service publie les événements dans une goroutine (fire-and-forget) |
| **At-least-once delivery** | notification-service commit l'offset Kafka après traitement |
| **Graceful shutdown** | Tous les services : SIGTERM → flush + fermeture propre |
| **Health checks** | `/health` sur chaque service HTTP + Docker healthcheck |
| **Logs structurés** | zerolog avec JSON en production, console en dev |
| **Rate limiting** | api-gateway : 100 req/min par IP |
| **Monorepo Go Workspace** | `go.work` — imports locaux sans publication de modules |
| **Multi-stage Docker** | Builder Alpine + runtime distroless (image minimale) |

## Structure du projet

```
go-ms/
├── go.work                    # Go workspace (lie tous les modules)
├── docker-compose.yml
├── Makefile
├── shared/                    # Bibliothèque partagée
│   ├── proto/                 # Définitions protobuf + code généré
│   ├── pkg/logger/            # zerolog wrapper
│   ├── pkg/errors/            # AppError avec codes HTTP
│   ├── pkg/validator/         # go-playground/validator wrapper
│   └── middleware/jwt.go      # Middleware JWT Fiber
├── api-gateway/               # Reverse proxy, JWT, rate limit
├── user-service/              # Comptes, auth JWT RS256
├── project-service/           # Projets (ownership via gRPC)
├── task-service/              # Tâches + publication Kafka
└── notification-service/      # Consommateur Kafka + persistance
```
