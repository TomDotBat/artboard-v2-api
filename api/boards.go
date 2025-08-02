package api

import (
	"artboard-v2/api/requests"
	"artboard-v2/api/responses"
	"artboard-v2/image"
	"artboard-v2/models"
	"artboard-v2/socket"
	"errors"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RegisterBoardRoutes(router fiber.Router) {
	router.Get("", func(ctx *fiber.Ctx) error {
		logger.Debug("Received request for paginated boards.")
		return paginateModel(ctx, &models.Board{}, nil)
	})

	router.Get("/:id", func(ctx *fiber.Ctx) error {
		id := validateIdParameter(ctx)
		if id == 0 {
			return nil
		}

		logger.Debug("Received request for board ID %d.", id)
		return modelById(ctx, &models.Board{}, id, nil)
	})

	router.Get("/:id/palette", func(ctx *fiber.Ctx) error {
		id := validateIdParameter(ctx)
		if id == 0 {
			return nil
		}

		logger.Debug("Received request for palette of board ID %d.", id)

		board := new(models.Board)
		if result := database.Preload("Palette.Colors").First(board, id); result.Error != nil {
			if errors.Is(result.Error, gorm.ErrRecordNotFound) {
				return responses.SendError(ctx, fiber.StatusNotFound,
					fmt.Sprintf("No board exists with the ID %d", id))
			} else {
				logger.Error("Failed to retrieve board with ID %s:\n%s", id, result.Error.Error())
				return result.Error
			}
		}

		return ctx.Status(fiber.StatusOK).JSON(board.Palette.ToPayload())
	})

	router.Post("", func(ctx *fiber.Ctx) error {
		logger.Debug("Received request for board creation.")

		payload := new(requests.CreateBoardPayload)
		if !validateRequest(ctx, payload) {
			return nil
		}

		palette := new(models.Palette)
		if result := database.Preload("Colors").First(palette, payload.PaletteId); result.Error != nil {
			if errors.Is(result.Error, gorm.ErrRecordNotFound) {
				return responses.SendValidationError(ctx, &map[string]string{
					"PaletteId": "PaletteId must exist",
				})
			} else {
				logger.Error("Failed to retrieve palette with ID %s:\n%s", payload.PaletteId, result.Error.Error())
				return result.Error
			}
		}

		previousBoard, err := activeBoard()
		if err != nil {
			return err
		}

		board := models.NewBoard(nil, payload.Width, payload.Height, payload.PaletteId)
		if err := saveModel(ctx, board); err != nil {
			return err
		}

		go func() {
			image.FinaliseChunkUpdates()

			if err := image.CreateBoard(board, palette); err != nil {
				logger.Error("Failed to create board images:\n%s", err.Error())
			}

			boardCache = board
			boardCache.Palette = palette
			socket.UpdateBoard(board, palette)

			if previousBoard != nil {
				if err := image.ArchiveBoard(previousBoard, previousBoard.Palette); err != nil {
					logger.Error("Failed to archive the previous board:\n%s", err.Error())
				}
			}
		}()

		return nil
	})
}
