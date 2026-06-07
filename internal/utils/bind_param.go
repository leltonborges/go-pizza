package utils

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetParamID(ctx *gin.Context) (int, error) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		return 0, errors.New("invalid id")
	}
	return id, nil
}
