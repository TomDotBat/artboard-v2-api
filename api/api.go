package api

import (
	"artboard-v2/api/responses"
	"artboard-v2/config"
	"artboard-v2/log"
	"artboard-v2/models"
	"errors"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt"
	"github.com/morkid/paginate"
	"gorm.io/gorm"
	"strings"
)

var (
	logger    *log.Logger
	database  *gorm.DB
	paginator *paginate.Pagination
)

type Model interface {
	ToString() string
	ToPayload() interface{}
}

func applyPreloads(db *gorm.DB, preloads []string) *gorm.DB {
	if preloads != nil {
		for _, relation := range preloads {
			db.Preload(relation)
		}
	}
	return db
}

func paginateModel[M Model](ctx *fiber.Ctx, model M, preloads []string) error {
	db := applyPreloads(database.Model(&model), preloads)
	page := paginator.With(db).Request(ctx.Request()).Response(&[]M{})

	results := make([]interface{}, len(*page.Items.(*[]M)))
	for i, item := range *page.Items.(*[]M) {
		results[i] = item.ToPayload()
	}

	page.Items = results
	return ctx.Status(fiber.StatusOK).JSON(page)
}

func modelById[M Model](ctx *fiber.Ctx, model M, id interface{}, preloads []string) error {
	db := applyPreloads(database.Model(&model), preloads)

	if result := db.First(&model, id); result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return responses.SendError(ctx, fiber.StatusNotFound,
				fmt.Sprintf("No model exists with the ID %v", id))
		} else {
			logger.Error("Failed to retrieve model with ID %v:\n%s", id, result.Error.Error())
			return result.Error
		}
	}

	return ctx.Status(fiber.StatusOK).JSON(model.ToPayload())
}

func saveModel[M Model](ctx *fiber.Ctx, model M) error {
	if result := database.Create(model); result.Error != nil {
		logger.Error("Failed to create %s:\n%s", model.ToString(), result.Error.Error())
		return result.Error
	}

	logger.Debug("Created %s.", model.ToString())
	return ctx.Status(fiber.StatusCreated).JSON(model.ToPayload())
}

func deleteModel[M Model](ctx *fiber.Ctx, model M, id interface{}) error {
	result := database.Delete(model, id)
	if result.Error != nil {
		logger.Error("Failed to delete model with ID %v:\n%s", id, result.Error.Error())
		return result.Error
	} else if result.RowsAffected == 0 {
		return responses.SendError(ctx, fiber.StatusNotFound,
			fmt.Sprintf("No model exists with the ID %v", id))
	}

	logger.Debug("Deleted ID %v.", id)
	return ctx.SendStatus(fiber.StatusNoContent)
}

func getUser(ctx *fiber.Ctx) (*models.User, error) {
	var tokenString string
	authorization := ctx.Get("Authorization")

	if strings.HasPrefix(authorization, "Bearer ") {
		tokenString = strings.TrimPrefix(authorization, "Bearer ")
	} else {
		return nil, responses.SendError(ctx, fiber.StatusUnauthorized, "No token provided")
	}

	token, err := jwt.Parse(tokenString, func(tok *jwt.Token) (interface{}, error) {
		return []byte(*config.GetString("JWT_SECRET", "")), nil
	})

	if err != nil {
		return nil, responses.SendError(ctx, fiber.StatusBadRequest, "Invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, responses.SendError(ctx, fiber.StatusBadRequest, "Invalid token claims")
	}

	id := uint64(claims["sub"].(float64))

	user := &models.User{
		Id:        &id,
		Name:      claims["name"].(string),
		Email:     claims["email"].(string),
		DiscordId: claims["discord_id"].(string),
	}

	return user, nil
}

func RegisterRoutes(app *fiber.App, parentLogger *log.Logger, db *gorm.DB) {
	logger = parentLogger.CreateChild("API")
	database = db

	paginator = paginate.New(&paginate.Config{
		DefaultSize:        10,
		CustomParamEnabled: true,
	})
	createValidator()

	RegisterPaletteRoutes(app.Group("/palettes"))
	RegisterActiveBoardRoutes(app.Group("/boards/active"))
	RegisterBoardRoutes(app.Group("/boards"))
	RegisterAuthRoutes(app.Group("/auth"))
}
