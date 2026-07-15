package grpc

import (
	"context"

	"tablelink-fstest/backend/internal/delivery/grpc/proto"
	"tablelink-fstest/backend/internal/domain"

	"github.com/google/uuid"
)

type Server struct {
	proto.UnimplementedItemIngredientServiceServer
	repo domain.ItemIngredientRepository
}

func NewServer(repo domain.ItemIngredientRepository) *Server {
	return &Server{repo: repo}
}

func (s *Server) SetIngredients(ctx context.Context, req *proto.SetIngredientsRequest) (*proto.SetIngredientsResponse, error) {
	itemUUID, err := uuid.Parse(req.GetUuidItem())
	if err != nil {
		return nil, err
	}
	ingredientUUIDs := make([]uuid.UUID, 0, len(req.GetUuidIngredients()))
	for _, raw := range req.GetUuidIngredients() {
		id, err := uuid.Parse(raw)
		if err != nil {
			return nil, err
		}
		ingredientUUIDs = append(ingredientUUIDs, id)
	}

	if err := s.repo.SetIngredients(ctx, itemUUID, ingredientUUIDs); err != nil {
		return nil, err
	}
	return &proto.SetIngredientsResponse{Success: true}, nil
}

func (s *Server) ListByItem(ctx context.Context, req *proto.ListByItemRequest) (*proto.ListByItemResponse, error) {
	itemUUID, err := uuid.Parse(req.GetUuidItem())
	if err != nil {
		return nil, err
	}
	ids, err := s.repo.ListByItem(ctx, itemUUID)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.String())
	}
	return &proto.ListByItemResponse{UuidIngredients: out}, nil
}

func (s *Server) DeleteByItem(ctx context.Context, req *proto.DeleteByItemRequest) (*proto.DeleteByItemResponse, error) {
	itemUUID, err := uuid.Parse(req.GetUuidItem())
	if err != nil {
		return nil, err
	}
	if err := s.repo.DeleteByItem(ctx, itemUUID); err != nil {
		return nil, err
	}
	return &proto.DeleteByItemResponse{Success: true}, nil
}
