package api

import (
	"artboard-v2/api/responses"
	"artboard-v2/config"
	"artboard-v2/models"
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt"
	"github.com/markbates/goth"
	"github.com/markbates/goth/providers/discord"
	"github.com/shareed2k/goth_fiber"
	"gorm.io/gorm"
	"time"
)

func RegisterAuthRoutes(router fiber.Router) {
	goth.UseProviders(discord.New(
		*config.GetString("DISCORD_CLIENT_ID", ""),
		*config.GetString("DISCORD_CLIENT_SECRET", ""),
		*config.GetString("DISCORD_CALLBACK_URL", ""),
		"identify", "email",
	))

	jwtExpiry := time.Duration(*config.GetInt("JWT_EXPIRY", 3600))
	jwtSecret := []byte(*config.GetString("JWT_SECRET", ""))

	router.Get("/login/:provider", goth_fiber.BeginAuthHandler)

	router.Get("/callback/:provider", func(ctx *fiber.Ctx) error {
		oauthUser, err := goth_fiber.CompleteUserAuth(ctx)
		if err != nil {
			return responses.SendError(ctx, fiber.StatusBadRequest, err.Error())
		}

		user := &models.User{}
		if result := database.Where("discord_id = ?", oauthUser.UserID).First(user); result.Error != nil {
			if errors.Is(result.Error, gorm.ErrRecordNotFound) {
				logger.Debug("Registering user %s.", oauthUser.UserID)

				user.Name = oauthUser.Name
				user.Email = oauthUser.Email
				user.DiscordId = oauthUser.UserID

				if result := database.Create(user); result.Error != nil {
					logger.Error("Failed to create %s:\n%s", user.ToString(), result.Error.Error())
					return result.Error
				}

				logger.Debug("Created %s.", user.ToString())
				ctx.Status(fiber.StatusCreated)
			} else {
				logger.Error("Failed to retrieve the user of %s:\n%s", oauthUser.UserID, result.Error.Error())
				return result.Error
			}
		} else {
			ctx.Status(fiber.StatusOK)
		}

		token := jwt.New(jwt.SigningMethodHS256)

		claims := token.Claims.(jwt.MapClaims)
		claims["sub"] = user.Id
		claims["name"] = user.Name
		claims["email"] = user.Email
		claims["discord_id"] = user.DiscordId

		now := time.Now()
		claims["exp"] = now.Add(time.Second * jwtExpiry).Unix()
		claims["iat"] = now.Unix()
		claims["nbf"] = now.Unix()

		tokenString, err := token.SignedString(jwtSecret)
		if err != nil {
			return err
		}

		return ctx.JSON(&responses.LoginPayload{
			Token: tokenString,
		})
	})

	router.Get("/logout", func(ctx *fiber.Ctx) error {
		if err := goth_fiber.Logout(ctx); err != nil {
			return responses.SendError(ctx, fiber.StatusBadRequest, err.Error())
		}

		return ctx.SendStatus(fiber.StatusNoContent)
	})
}
