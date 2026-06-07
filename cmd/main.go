package main

import (
	"pizzaria/internal/data"
	"pizzaria/internal/handler"
	"pizzaria/internal/validation"

	"github.com/gin-gonic/gin"
)

func main() {
	validation.InitValidate()
	data.LoadPizzas()
	router := gin.Default()
	handler.RouterPizza(router)
	handler.RouterReview(router)

	_ = router.Run(":8090")
}
