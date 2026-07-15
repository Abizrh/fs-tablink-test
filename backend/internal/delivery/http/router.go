package http

import "github.com/gofiber/fiber/v2"

func RegisterRoutes(app *fiber.App, ingredientHandler *IngredientHandler, itemHandler *ItemHandler) {
	api := app.Group("/api/v1")
	ingredientHandler.RegisterRoutes(api)
	itemHandler.RegisterRoutes(api)
}
