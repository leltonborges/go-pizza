package service

import (
	"errors"
	"pizzaria/internal/models"

	"github.com/shopspring/decimal"
)

func ValidPrice(pizza *models.NewPizza) error {
	if pizza.Price.LessThanOrEqual(decimal.Zero) {
		return errors.New("pizza price must be greater than zero")
	}
	return nil
}
