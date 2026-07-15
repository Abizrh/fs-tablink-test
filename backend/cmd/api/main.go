package main

import (
	"context"
	"log"
	"net"

	"tablelink-fstest/backend/internal/config"
	appgrpc "tablelink-fstest/backend/internal/delivery/grpc"
	"tablelink-fstest/backend/internal/delivery/grpc/proto"
	apphttp "tablelink-fstest/backend/internal/delivery/http"
	"tablelink-fstest/backend/internal/pkg/database"
	"tablelink-fstest/backend/internal/repository/postgres"
	"tablelink-fstest/backend/internal/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()

	ctx := context.Background()
	pool, err := database.NewPostgresPool(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("postgres connect: %v", err)
	}
	defer pool.Close()

	ingredientRepo := postgres.NewIngredientRepo(pool)
	itemRepo := postgres.NewItemRepo(pool)
	itemIngredientRepo := postgres.NewItemIngredientRepo(pool)

	grpcServer := grpc.NewServer()
	proto.RegisterItemIngredientServiceServer(grpcServer, appgrpc.NewServer(itemIngredientRepo))
	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		log.Fatalf("grpc listen: %v", err)
	}
	go func() {
		log.Printf("gRPC server listening on %s", cfg.GRPCAddr)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("grpc serve: %v", err)
		}
	}()

	grpcClient, err := appgrpc.NewClient(cfg.GRPCAddr)
	if err != nil {
		log.Fatalf("grpc client dial: %v", err)
	}
	defer grpcClient.Close()

	ingredientUsecase := usecase.NewIngredientUsecase(ingredientRepo)
	itemUsecase := usecase.NewItemUsecase(itemRepo, grpcClient, ingredientRepo)

	app := fiber.New()
	app.Use(cors.New())
	apphttp.RegisterRoutes(app,
		apphttp.NewIngredientHandler(ingredientUsecase),
		apphttp.NewItemHandler(itemUsecase),
	)

	log.Printf("HTTP server listening on :%s", cfg.HTTPPort)
	if err := app.Listen(":" + cfg.HTTPPort); err != nil {
		log.Fatalf("http serve: %v", err)
	}
}
