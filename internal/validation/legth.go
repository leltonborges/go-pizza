package validation

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
)

func InitValidate() {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return
	}

	_ = v.RegisterValidation("greaterThanZero", validationGreaterThanZero)
}

func validationGreaterThanZero(fl validator.FieldLevel) bool {
	field := fl.Field()

	var val decimal.Decimal

	switch v := field.Interface().(type) {
	case decimal.Decimal:
		val = v
	case *decimal.Decimal:
		if v == nil {
			return true
		}
		val = *v
	default:
		return false
	}

	return val.GreaterThan(decimal.Zero)
}

func Errors(err error) map[string]string {
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		return map[string]string{"error": err.Error()}
	}

	out := make(map[string]string, len(ve))
	for _, fe := range ve {
		out[fe.Field()] = msgForTag(fe)
	}
	return out
}

func msgForTag(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "campo obrigatório"
	case "greaterThanZero":
		return "o preço deve ser maior que zero"
	case "min":
		return fmt.Sprintf("valor mínimo: %s", fe.Param())
	case "max":
		return fmt.Sprintf("valor máximo: %s", fe.Param())
	default:
		return fmt.Sprintf("valor inválido (regra: %s)", fe.Tag())
	}
}
