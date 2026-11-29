package router

import (
	"kas_clinic/cmd/internal/handler"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine, userHandler *handler.UserHandler) {
	v1 := r.Group("/api/v1")
	{
		v1.POST("/users", userHandler.Register)
	}

}
