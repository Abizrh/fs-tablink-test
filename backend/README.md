# Backend: Go / Fiber / gRPC / pgx

Clean Architecture layers, dependency rule points inward:

```
delivery (http, grpc)  →  usecase  →  domain  ←  repository (postgres)
```

`domain` defines entities + interfaces (ports). `usecase` implements business
rules against those interfaces only. `repository/postgres` and
`delivery/*` are the outer, swappable layers.

```
internal/
  domain/               entities + repository/service interfaces (innermost)
  usecase/              business rules (ingredient, item)
  repository/postgres/  pgx implementations (ingredient, item, item_ingredient)
  delivery/http/        Fiber handlers (ingredient, item)
  delivery/grpc/        gRPC server+client for tm_item_ingredient
  pkg/                  database pool, response envelope
  config/               env config loader
cmd/api/main.go         wiring: DI root, starts gRPC server + HTTP server
migrations/             the provided SQL schema
```

## Run

```bash
cp .env.example .env
make db-up      # postgres in docker, migrations/001_init.sql auto-applied
make run        # starts gRPC (127.0.0.1:50051) + HTTP (:3000) in one process
```

Regenerate gRPC stubs after editing the `.proto`:

```bash
make proto
```

## Endpoints

```
GET    /api/v1/ingredients?page=1&page_size=10   (10|20|50)
GET    /api/v1/ingredients/:id
POST   /api/v1/ingredients
PUT    /api/v1/ingredients/:id
DELETE /api/v1/ingredients/:id                    (soft delete)

GET    /api/v1/items?page=1&page_size=10
GET    /api/v1/items/:id
POST   /api/v1/items        { name, price, status, ingredients: [uuid,...] }
PUT    /api/v1/items/:id
DELETE /api/v1/items/:id                          (soft delete tm_item,
                                                     hard delete its
                                                     tm_item_ingredient rows)
```
