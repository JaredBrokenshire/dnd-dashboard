package api

import (
	database "dnd/db"
	"dnd/db/repositories"
	"dnd/services"
	"github.com/jinzhu/gorm"
	"github.com/labstack/echo/v4"
	"time"
)

type Server struct {
	Echo         *echo.Echo
	DB           *gorm.DB
	Repos        *repositories.Repos
	Dependencies *services.Dependencies
}

func NewServer() *Server {
	utc, err := time.LoadLocation("UTC")
	if err != nil {
		panic(err)
	}
	time.Local = utc

	db, err := database.Init()
	if err != nil {
		panic(err)
	}

	s := &Server{
		Echo: echo.New(),
		DB:   db,
	}

	s.Repos = repositories.NewRepos(s.DB)
	s.Dependencies = services.NewDependencies(s.DB, s.Repos)

	return s
}

func (s *Server) Start(address string) error {
	return s.Echo.Start(address)
}
