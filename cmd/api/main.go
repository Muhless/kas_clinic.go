package main

import (
	"fmt"
	"kas_clinic/cmd/internal/handler"
	"kas_clinic/cmd/internal/repository"
	"kas_clinic/cmd/internal/router"
	"kas_clinic/cmd/internal/service"
)

func main() {

	userRepo := repository.NewUserRepository(db)
	userSvc := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userSvc)
	router.Setup(r, userHandler)
	fmt.Println("Hello golang")
}
