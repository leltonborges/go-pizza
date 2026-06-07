package handler

import (
	"errors"
	"net/http"
	"pizzaria/internal/data"
	"pizzaria/internal/models"
	"pizzaria/internal/service"
	"pizzaria/internal/utils"
	"pizzaria/internal/validation"
	"slices"
	"strconv"

	"github.com/gin-gonic/gin"
)

func RouterPizza(router *gin.Engine) {
	router.GET("/pizzas", getPizzas)
	router.POST("/pizzas", newPizza)
	router.GET("/pizzas/:id", getPizzaByID)
	router.PUT("/pizzas/:id", updatePizza)
	router.DELETE("/pizzas/:id", deletePizza)
}

func getPizzas(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"pizzas": data.Pizzas,
	})
}

func newPizza(ctx *gin.Context) {
	var newPizza models.NewPizza
	if err := ctx.ShouldBindBodyWithJSON(&newPizza); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"errors": validation.Errors(err),
		})
		return
	}

	if err := service.ValidPrice(&newPizza); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pizza := newPizza.ToPizza(data.GetIncrementPizza())
	data.Pizzas = append(data.Pizzas, *pizza)
	data.SavePizza()

	ctx.JSON(http.StatusCreated, newPizza)
}

func getPizzaByID(ctx *gin.Context) {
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

	ctx.JSON(http.StatusOK, pizza)
}

func deletePizza(ctx *gin.Context) {
	id, err := utils.GetParamID(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	index, _, err := FindPizzaByID(id)

	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	//data.Pizzas = append(data.Pizzas[:index], data.Pizzas[index+1:]...)
	data.Pizzas = slices.Delete(data.Pizzas, index, index+1)
	data.SavePizza()
	ctx.JSON(http.StatusNoContent, nil)
}

func updatePizza(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	_, pizza, err := FindPizzaByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	var dto models.UpdatePizzaDTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"errors": validation.Errors(err),
		})
		return
	}

	if dto.Name != nil {
		pizza.Name = *dto.Name
	}

	if dto.Price != nil {
		pizza.Price = *dto.Price
	}

	data.SavePizza()
	ctx.JSON(http.StatusOK, pizza)
}

func FindPizzaByID(id int) (int, *models.Pizza, error) {
	index := slices.IndexFunc(data.Pizzas, func(p models.Pizza) bool {
		return p.ID == id
	})
	if index == -1 {
		return 0, &models.Pizza{}, errors.New("pizza not found")
	}
	return index, &data.Pizzas[index], nil
}
