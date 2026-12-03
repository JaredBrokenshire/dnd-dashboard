package main

import (
	"dnd/api"
	"dnd/api/routes"
	"dnd/pkg/logging"
	"dnd/pkg/validation"
	"fmt"
	"github.com/go-playground/validator/v10"
	"os"
)

// @title D&D Dashboard
// @version 0.0.5
// @description A Dungeons & Dragons information management dashboard

// @contact.name Jared Brokenshire
// @contact.email jbrokenshire0306@gmail.com

// @BasePath /
func main() {
	logging.NewServerLogger()

	server := api.NewServer()
	server.Echo.Validator = validation.NewCustomValidator(validator.New())

	routes.RegisterRoutes(server)

	logging.Logger.LogInfo().Msg(server.Start(fmt.Sprintf(":%v", os.Getenv("PORT"))).Error())
}
