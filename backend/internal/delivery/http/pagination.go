package http

import (
	"fmt"
	"strconv"

	"tablelink-fstest/backend/internal/domain"

	"github.com/gofiber/fiber/v2"
)

func parsePagination(c *fiber.Ctx) (domain.Pagination, error) {
	page, err := strconv.Atoi(c.Query("page", "1"))
	if err != nil || page < 1 {
		return domain.Pagination{}, fmt.Errorf("invalid page")
	}

	pageSize, err := strconv.Atoi(c.Query("page_size", "10"))
	if err != nil {
		return domain.Pagination{}, fmt.Errorf("invalid page_size")
	}
	switch pageSize {
	case 10, 20, 50:
	default:
		return domain.Pagination{}, fmt.Errorf("page_size must be 10, 20 or 50")
	}

	return domain.Pagination{Page: page, PageSize: pageSize}, nil
}
