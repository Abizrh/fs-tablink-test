package http

import (
	"errors"

	"tablelink-fstest/backend/internal/domain"
	"tablelink-fstest/backend/internal/pkg/response"
	"tablelink-fstest/backend/internal/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ItemHandler struct {
	usecase *usecase.ItemUsecase
}

func NewItemHandler(u *usecase.ItemUsecase) *ItemHandler {
	return &ItemHandler{usecase: u}
}

func (h *ItemHandler) RegisterRoutes(r fiber.Router) {
	g := r.Group("/items")
	g.Get("/", h.List)
	g.Get("/:id", h.Get)
	g.Post("/", h.Create)
	g.Put("/:id", h.Update)
	g.Delete("/:id", h.Delete)
}

type itemRequest struct {
	Name        string   `json:"name"`
	Price       float64  `json:"price"`
	Status      int      `json:"status"`
	Ingredients []string `json:"ingredients"`
}

type itemResponse struct {
	UUID        string               `json:"uuid"`
	Name        string               `json:"name"`
	Price       float64              `json:"price"`
	Status      int                  `json:"status"`
	Ingredients []ingredientResponse `json:"ingredients"`
}

func toItemResponse(i domain.Item) itemResponse {
	ingredients := make([]ingredientResponse, 0, len(i.Ingredients))
	for _, ing := range i.Ingredients {
		ingredients = append(ingredients, toIngredientResponse(ing))
	}
	return itemResponse{
		UUID:        i.UUID.String(),
		Name:        i.Name,
		Price:       i.Price,
		Status:      int(i.Status),
		Ingredients: ingredients,
	}
}

func (h *ItemHandler) List(c *fiber.Ctx) error {
	p, err := parsePagination(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	result, err := h.usecase.List(c.Context(), p)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	data := make([]itemResponse, 0, len(result.Data))
	for _, i := range result.Data {
		data = append(data, toItemResponse(i))
	}
	return response.OK(c, fiber.Map{
		"items":       data,
		"page":        result.Page,
		"page_size":   result.PageSize,
		"total_items": result.TotalItems,
		"total_pages": result.TotalPages,
	})
}

func (h *ItemHandler) Get(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	i, err := h.usecase.Get(c.Context(), id)
	if errors.Is(err, domain.ErrNotFound) {
		return response.Error(c, fiber.StatusNotFound, err.Error())
	}
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, toItemResponse(i))
}

func (h *ItemHandler) Create(c *fiber.Ctx) error {
	var req itemRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid body")
	}
	if req.Name == "" || req.Price <= 0 || len(req.Ingredients) == 0 {
		return response.Error(c, fiber.StatusBadRequest, "name, price and ingredients are required")
	}

	ingredientUUIDs, err := parseUUIDs(req.Ingredients)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid ingredient id")
	}

	created, err := h.usecase.Create(c.Context(), domain.Item{
		Name:   req.Name,
		Price:  req.Price,
		Status: domain.Status(req.Status),
	}, ingredientUUIDs)
	if errors.Is(err, domain.ErrDuplicateName) {
		return response.Error(c, fiber.StatusConflict, err.Error())
	}
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Created(c, toItemResponse(created))
}

func (h *ItemHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	var req itemRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid body")
	}
	if req.Name == "" || req.Price <= 0 {
		return response.Error(c, fiber.StatusBadRequest, "name and price are required")
	}

	ingredientUUIDs, err := parseUUIDs(req.Ingredients)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid ingredient id")
	}

	updated, err := h.usecase.Update(c.Context(), domain.Item{
		UUID:   id,
		Name:   req.Name,
		Price:  req.Price,
		Status: domain.Status(req.Status),
	}, ingredientUUIDs)
	if errors.Is(err, domain.ErrDuplicateName) {
		return response.Error(c, fiber.StatusConflict, err.Error())
	}
	if errors.Is(err, domain.ErrNotFound) {
		return response.Error(c, fiber.StatusNotFound, err.Error())
	}
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, toItemResponse(updated))
}

func (h *ItemHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	err = h.usecase.Delete(c.Context(), id)
	if errors.Is(err, domain.ErrNotFound) {
		return response.Error(c, fiber.StatusNotFound, err.Error())
	}
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func parseUUIDs(raw []string) ([]uuid.UUID, error) {
	out := make([]uuid.UUID, 0, len(raw))
	for _, s := range raw {
		id, err := uuid.Parse(s)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}
