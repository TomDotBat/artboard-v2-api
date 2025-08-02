package api

import (
	"artboard-v2/api/requests"
	"artboard-v2/api/responses"
	"artboard-v2/image"
	"artboard-v2/models"
	"errors"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"strconv"
)

var boardCache *models.Board

func activeBoard() (*models.Board, error) {
	if boardCache != nil {
		return boardCache, nil
	}

	boardCache = new(models.Board)

	if result := database.Preload("Palette.Colors").Order("created_at desc").First(boardCache); result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			logger.Warn("No active board exists.")
			return nil, nil
		} else {
			logger.Error("Failed to retrieve the active board:\n%s", result.Error.Error())
			return nil, result.Error
		}
	}

	return boardCache, nil
}

func RegisterActiveBoardRoutes(router fiber.Router) {
	router.Get("", func(ctx *fiber.Ctx) error {
		logger.Debug("Received request for active board.")

		board, err := activeBoard()
		if err != nil {
			return err
		} else if board == nil {
			return responses.SendError(ctx, fiber.StatusNotFound, "No active board exists")
		}

		return ctx.Status(fiber.StatusOK).JSON(responses.ActiveBoardPayload{
			Id:          *board.Id,
			Width:       board.Width,
			Height:      board.Height,
			ChunkWidth:  board.ChunkWidth,
			ChunkHeight: board.ChunkHeight,
			Palette:     board.Palette.ToPayload().(*models.PalettePayload),
			CreatedAt:   board.CreatedAt,
		})
	})

	router.Put("/pixels/:x/:y", func(ctx *fiber.Ctx) error {
		user, err := getUser(ctx)
		if err != nil {
			return err
		} else if user == nil {
			return responses.SendError(ctx, fiber.StatusUnauthorized, "Not authenticated")
		}

		board, err := activeBoard()
		if err != nil {
			return err
		} else if board == nil {
			return responses.SendError(ctx, fiber.StatusNotFound, "No active board exists")
		}

		validationErrors := make(map[string]string)

		x, err := strconv.ParseUint(ctx.Params("x"), 10, 16)
		if err != nil {
			validationErrors["X"] = "Invalid X coordinate"
		}

		y, err := strconv.ParseUint(ctx.Params("y"), 10, 16)
		if err != nil {
			validationErrors["Y"] = "Invalid Y coordinate"
		}

		logger.Debug("Received request to update pixel %dx%d.", x, y)

		payload := new(requests.UpdatePixelPayload)
		if !validateRequest(ctx, payload) {
			return nil
		}

		if x >= uint64(board.Width) {
			validationErrors["X"] = "X coordinate out of bounds"
		}

		if y >= uint64(board.Height) {
			validationErrors["Y"] = "Y coordinate out of bounds"
		}

		if payload.ColorId > uint8(len(board.Palette.Colors)) {
			validationErrors["ColorId"] = "ColorId must exist"
		}

		if len(validationErrors) > 0 {
			return responses.SendValidationError(ctx, &validationErrors)
		}

		locked, err := image.UpdatePixel(board, uint16(x), uint16(y), payload.ColorId)
		if err != nil {
			return err
		} else if locked {
			return responses.SendError(ctx, fiber.StatusLocked, "The board is currently being updated")
		}

		return ctx.SendStatus(fiber.StatusNoContent)
	})

	router.Get("/chunks/:x/:y", func(ctx *fiber.Ctx) error {
		board, err := activeBoard()
		if err != nil {
			return err
		} else if board == nil {
			return responses.SendError(ctx, fiber.StatusNotFound, "No active board exists")
		}

		validationErrors := make(map[string]string)

		x, err := strconv.ParseUint(ctx.Params("x"), 10, 16)
		if err != nil {
			validationErrors["X"] = "Invalid X coordinate"
		}

		y, err := strconv.ParseUint(ctx.Params("y"), 10, 16)
		if err != nil {
			validationErrors["Y"] = "Invalid Y coordinate"
		}

		logger.Debug("Received request for chunk %dx%d.", x, y)

		chunkCountX := board.Width / board.ChunkWidth
		chunkCountY := board.Height / board.ChunkHeight

		if x >= uint64(chunkCountX) {
			validationErrors["X"] = "X coordinate out of bounds"
		}

		if y >= uint64(chunkCountY) {
			validationErrors["Y"] = "Y coordinate out of bounds"
		}

		if len(validationErrors) > 0 {
			return responses.SendValidationError(ctx, &validationErrors)
		}

		bytes, err := image.GetBoardChunkData(board, uint16(x), uint16(y))
		if err != nil {
			return err
		}

		ctx.Response().Header.Set("Content-Type", "image/png")
		return ctx.Send(bytes)
	})
}
