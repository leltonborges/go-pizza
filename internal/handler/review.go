package handler

import (
	"net/http"
	"pizzaria/internal/data"
	"pizzaria/internal/models"
	"pizzaria/internal/utils"
	"pizzaria/internal/validation"

	"github.com/gin-gonic/gin"
)

func RouterReview(router *gin.Engine) {
	router.GET("/pizzas/:id/reviews", getReviewByPizzaID)
	router.POST("/pizzas/:id/reviews", newReviewByPizzaID)
}

func newReviewByPizzaID(ctx *gin.Context) {
	id, err := utils.GetParamID(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	var newReview models.NewReview
	if err := ctx.ShouldBindBodyWithJSON(&newReview); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"errors": validation.Errors(err),
		})
		return
	}

	_, pizza, err := FindPizzaByID(id)

	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	review := *newReview.ToReview(data.GetIncrementReview())
	pizza.Review = append(pizza.Review, review)
	data.SavePizza()
	ctx.JSON(http.StatusCreated, review)
}

func getReviewByPizzaID(ctx *gin.Context) {
	id, err := utils.GetParamID(ctx)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	_, pizza, err := FindPizzaByID(id)

	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	if len(pizza.Review) == 0 {
		ctx.JSON(http.StatusOK, gin.H{})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"review": pizza.Review,
	})
}
