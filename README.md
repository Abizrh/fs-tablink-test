# TableLink FS Test

```
backend/   Go + Fiber + gRPC + pgx, Clean Architecture   -> backend/README.md
frontend/  React + TailwindCSS, Clean Architecture        -> frontend/README.md
```

## Quick start

```bash
cd backend && cp .env.example .env && make db-up && make run   # :3000 (HTTP) + :50051 (gRPC)
cd frontend && cp .env.example .env && npm install && npm run dev   # :5173
```
