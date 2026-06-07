package models

import "github.com/shopspring/decimal"

type Review struct {
	ID       int             `json:"id"`
	Rating   decimal.Decimal `json:"rating"`
	Comments string          `json:"comments"`
}

type NewReview struct {
	Rating   decimal.Decimal `json:"rating" binding:"required,min=1,max=5"`
	Comments string          `json:"comments" binding:"required"`
}

func (nr *NewReview) ToReview(id int) *Review {
	return &Review{
		ID:       id,
		Rating:   nr.Rating,
		Comments: nr.Comments,
	}
}
