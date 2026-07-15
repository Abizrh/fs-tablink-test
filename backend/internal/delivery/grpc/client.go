package grpc

import (
	"context"

	"tablelink-fstest/backend/internal/delivery/grpc/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn *grpc.ClientConn
	rpc  proto.ItemIngredientServiceClient
}

func NewClient(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn, rpc: proto.NewItemIngredientServiceClient(conn)}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) SetIngredients(ctx context.Context, uuidItem string, uuidIngredients []string) error {
	_, err := c.rpc.SetIngredients(ctx, &proto.SetIngredientsRequest{
		UuidItem:        uuidItem,
		UuidIngredients: uuidIngredients,
	})
	return err
}

func (c *Client) ListByItem(ctx context.Context, uuidItem string) ([]string, error) {
	resp, err := c.rpc.ListByItem(ctx, &proto.ListByItemRequest{UuidItem: uuidItem})
	if err != nil {
		return nil, err
	}
	return resp.GetUuidIngredients(), nil
}

func (c *Client) DeleteByItem(ctx context.Context, uuidItem string) error {
	_, err := c.rpc.DeleteByItem(ctx, &proto.DeleteByItemRequest{UuidItem: uuidItem})
	return err
}
