package responses

import "github.com/gofiber/fiber/v2"

type ErrorPayload struct {
	Status           uint16             `json:"status"`
	Message          string             `json:"message"`
	ValidationErrors *map[string]string `json:"validation_errors,omitempty"`
}

func SendError(ctx *fiber.Ctx, status uint16, message string) error {
	return ctx.Status(int(status)).JSON(ErrorPayload{
		Status:  status,
		Message: message,
	})
}

func SendValidationError(ctx *fiber.Ctx, errors *map[string]string) error {
	return ctx.Status(fiber.StatusBadRequest).JSON(ErrorPayload{
		Status:           fiber.StatusBadRequest,
		Message:          "Invalid request",
		ValidationErrors: errors,
	})
}
