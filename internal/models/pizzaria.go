package models

import (
	"encoding/json"

	"github.com/shopspring/decimal"
)

type Pizza struct {
	ID            int              `json:"id"`
	Name          string           `json:"name"`
	Price         decimal.Decimal  `json:"price"`
	AverageRating *decimal.Decimal `json:"average_rating,omitempty"`
	Review        []Review         `json:"review,omitempty"`
}

type NewPizza struct {
	Name  string          `json:"name" binding:"required"`
	Price decimal.Decimal `json:"price" binding:"required,greaterThanZero"`
}

type UpdatePizzaDTO struct {
	Name  *string          `json:"name"`
	Price *decimal.Decimal `json:"price" binding:"greaterThanZero"`
}

func (np *NewPizza) ToPizza(id int) *Pizza {
	return &Pizza{
		ID:    id,
		Name:  np.Name,
		Price: np.Price,
	}
}

func (p Pizza) MarshalJSON() ([]byte, error) {
	type Alias Pizza
	a := Alias{
		ID:     p.ID,
		Name:   p.Name,
		Price:  p.Price,
		Review: p.Review,
	}

	if len(p.Review) > 0 {
		sum := decimal.Zero
		for _, review := range p.Review {
			sum = sum.Add(review.Rating)
		}
		a.AverageRating = new(sum.Div(decimal.NewFromInt(int64(len(p.Review)))).Round(2))
	}

	return json.Marshal(a)
}
