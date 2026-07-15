package http

import (
	"errors"

	"tablelink-fstest/backend/internal/domain"
	"tablelink-fstest/backend/internal/pkg/response"
	"tablelink-fstest/backend/internal/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type IngredientHandler struct {
	usecase *usecase.IngredientUsecase
}

func NewIngredientHandler(u *usecase.IngredientUsecase) *IngredientHandler {
	return &IngredientHandler{usecase: u}
}

func (h *IngredientHandler) RegisterRoutes(r fiber.Router) {
	g := r.Group("/ingredients")
	g.Get("/", h.List)
	g.Get("/:id", h.Get)
	g.Post("/", h.Create)
	g.Put("/:id", h.Update)
	g.Delete("/:id", h.Delete)
}

type ingredientRequest struct {
	Name        string `json:"name"`
	CauseAlergy bool   `json:"cause_alergy"`
	Type        int    `json:"type"`
	Status      int    `json:"status"`
}

type ingredientResponse struct {
	UUID        string `json:"uuid"`
	Name        string `json:"name"`
	CauseAlergy bool   `json:"cause_alergy"`
	Type        int    `json:"type"`
	Status      int    `json:"status"`
}

func toIngredientResponse(i domain.Ingredient) ingredientResponse {
	return ingredientResponse{
		UUID:        i.UUID.String(),
		Name:        i.Name,
		CauseAlergy: i.CauseAlergy,
		Type:        int(i.Type),
		Status:      int(i.Status),
	}
}

func (h *IngredientHandler) List(c *fiber.Ctx) error {
	p, err := parsePagination(c)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}

	result, err := h.usecase.List(c.Context(), p)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}

	data := make([]ingredientResponse, 0, len(result.Data))
	for _, i := range result.Data {
		data = append(data, toIngredientResponse(i))
	}
	return response.OK(c, fiber.Map{
		"items":       data,
		"page":        result.Page,
		"page_size":   result.PageSize,
		"total_items": result.TotalItems,
		"total_pages": result.TotalPages,
	})
}

func (h *IngredientHandler) Get(c *fiber.Ctx) error {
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
	return response.OK(c, toIngredientResponse(i))
}

func (h *IngredientHandler) Create(c *fiber.Ctx) error {
	var req ingredientRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid body")
	}
	if req.Name == "" {
		return response.Error(c, fiber.StatusBadRequest, "name is required")
	}

	created, err := h.usecase.Create(c.Context(), domain.Ingredient{
		Name:        req.Name,
		CauseAlergy: req.CauseAlergy,
		Type:        domain.IngredientType(req.Type),
		Status:      domain.Status(req.Status),
	})
	if errors.Is(err, domain.ErrDuplicateName) {
		return response.Error(c, fiber.StatusConflict, err.Error())
	}
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.Created(c, toIngredientResponse(created))
}

func (h *IngredientHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	var req ingredientRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid body")
	}
	if req.Name == "" {
		return response.Error(c, fiber.StatusBadRequest, "name is required")
	}

	updated, err := h.usecase.Update(c.Context(), domain.Ingredient{
		UUID:        id,
		Name:        req.Name,
		CauseAlergy: req.CauseAlergy,
		Type:        domain.IngredientType(req.Type),
		Status:      domain.Status(req.Status),
	})
	if errors.Is(err, domain.ErrDuplicateName) {
		return response.Error(c, fiber.StatusConflict, err.Error())
	}
	if errors.Is(err, domain.ErrNotFound) {
		return response.Error(c, fiber.StatusNotFound, err.Error())
	}
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, toIngredientResponse(updated))
}

func (h *IngredientHandler) Delete(c *fiber.Ctx) error {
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
