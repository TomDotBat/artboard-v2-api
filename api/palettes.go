package api

import (
	"artboard-v2/api/requests"
	"artboard-v2/models"
	"github.com/gofiber/fiber/v2"
)

func RegisterPaletteRoutes(router fiber.Router) {
	router.Get("", func(ctx *fiber.Ctx) error {
		logger.Debug("Received request for paginated palettes.")
		return paginateModel(ctx, &models.Palette{}, []string{"Colors"})
	})

	router.Get("/:id", func(ctx *fiber.Ctx) error {
		id := validateIdParameter(ctx)
		if id == 0 {
			return nil
		}

		logger.Debug("Received request for palette ID %d.", id)
		return modelById(ctx, &models.Palette{}, id, []string{"Colors"})
	})

	router.Post("", func(ctx *fiber.Ctx) error {
		logger.Debug("Received request for palette creation.")

		payload := new(requests.CreatePalettePayload)
		if !validateRequest(ctx, payload) {
			return nil
		}

		model := models.NewPalette(nil, payload.Name, payload.Colors)
		return saveModel(ctx, model)
	})

	router.Delete("/:id", func(ctx *fiber.Ctx) error {
		id := validateIdParameter(ctx)
		if id == 0 {
			return nil
		}

		logger.Debug("Received request to delete palette ID %d.", id)
		return deleteModel(ctx, &models.Palette{}, id)
	})
}
