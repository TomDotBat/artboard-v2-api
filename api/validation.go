package api

import (
	"artboard-v2/api/responses"
	"artboard-v2/log"
	"fmt"
	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	enTranslations "github.com/go-playground/validator/v10/translations/en"
	"github.com/gofiber/fiber/v2"
	"reflect"
	"strconv"
	"strings"
)

var (
	validate   *validator.Validate
	translator ut.Translator
)

func createValidator() {
	logger := logger.CreateChild("Validation")

	validate = validator.New()
	setupTranslations(logger, validate)

	_ = validate.RegisterValidation("power_of_2", validatePowerOf2)
	_ = validate.RegisterTranslation("power_of_2", translator, func(ut ut.Translator) error {
		return ut.Add("power_of_2", "{0} must be a power of 2", true)
	}, func(ut ut.Translator, fe validator.FieldError) string {
		t, _ := ut.T("power_of_2", fe.Field(), fe.Param())
		return t
	})

	_ = validate.RegisterValidation("unique_field", validateUniqueField)
	_ = validate.RegisterTranslation("unique_field", translator, func(ut ut.Translator) error {
		return ut.Add("unique_field", "{0} must be unique", true)
	}, func(ut ut.Translator, fe validator.FieldError) string {
		t, _ := ut.T("unique_field", fe.Field())
		return t
	})

	_ = validate.RegisterValidation("exists_field", validateExistsField)
	_ = validate.RegisterTranslation("exists_field", translator, func(ut ut.Translator) error {
		return ut.Add("exists_field", "{0} must exist", true)
	}, func(ut ut.Translator, fe validator.FieldError) string {
		t, _ := ut.T("exists_field", fe.Field())
		return t
	})
}

func setupTranslations(logger *log.Logger, validate *validator.Validate) {
	enTranslator := en.New()
	uni := ut.New(enTranslator, enTranslator)
	translator, _ = uni.GetTranslator("translator")

	if err := enTranslations.RegisterDefaultTranslations(validate, translator); err != nil {
		logger.Fatal("Failed to register validator translations:\n%s", err.Error())
	}
}

func validateRequest(ctx *fiber.Ctx, payload interface{}) bool {
	if err := ctx.BodyParser(payload); err != nil {
		_ = responses.SendError(ctx, fiber.StatusBadRequest, "Cannot parse request body")
		logger.Debug("Cannot parse request body:\n%s", err.Error())
		return false
	}

	if errors := validatePayload(payload); errors != nil {
		_ = responses.SendValidationError(ctx, errors)
		return false
	}

	return true
}

func validatePayload(payload interface{}) *map[string]string {
	if err := validate.Struct(payload); err != nil {
		errors := make(map[string]string)
		for _, err := range err.(validator.ValidationErrors) {
			errors[err.StructField()] = err.Translate(translator)
		}
		return &errors
	}

	return nil
}

func validatePowerOf2(fieldLevel validator.FieldLevel) bool {
	value := fieldLevel.Field().Uint()
	return value&(value-1) == 0
}

func parseFieldTag(fieldLevel validator.FieldLevel) (*string, *string, bool) {
	params := strings.Split(fieldLevel.Param(), ";")
	column := fieldLevel.FieldName()

	if length := len(params); length > 2 || length < 1 {
		return nil, nil, true
	}

	if len(params) == 2 {
		column = params[1]
	}

	return &params[0], &column, false
}

func getFieldValueCount(fieldLevel validator.FieldLevel) int64 {
	table, column, err := parseFieldTag(fieldLevel)
	if err {
		return -1
	}

	var count int64
	if fieldLevel.Field().Kind() == reflect.String {
		database.Table(*table).Where(
			fmt.Sprintf("%s = ?", *column),
			fieldLevel.Field().String(),
		).Count(&count)
	} else {
		database.Table(*table).Where(
			fmt.Sprintf("%s = ?", *column),
			fieldLevel.Field().Uint(),
		).Count(&count)
	}

	return count
}

func validateUniqueField(fieldLevel validator.FieldLevel) bool {
	return getFieldValueCount(fieldLevel) == 0
}

func validateExistsField(fieldLevel validator.FieldLevel) bool {
	return getFieldValueCount(fieldLevel) > 0
}

func validateIdParameter(ctx *fiber.Ctx) uint64 {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 64)
	if err != nil {
		_ = responses.SendValidationError(ctx, &map[string]string{
			"Id": "Invalid model ID",
		})
		return 0
	}
	return id
}
