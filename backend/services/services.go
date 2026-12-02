package services

import (
	"dnd/db/repositories"
	"github.com/jinzhu/gorm"
)

type Services struct {
	db    *gorm.DB
	repos *repositories.Repos

	authService AuthServiceInterface
	userService UserServiceInterface
}

func NewServices(db *gorm.DB, repos *repositories.Repos) *Services {
	return &Services{
		db:    db,
		repos: repos,
	}
}

func (s *Services) GetDB() *gorm.DB {
	return s.db
}

func (s *Services) GetAuthService() AuthServiceInterface {
	if s.authService == nil {
		s.authService = NewAuthService(s.db, s.repos.User, s.repos.Role)
	}

	return s.authService
}

func (s *Services) SetAuthService(authService AuthServiceInterface) {
	s.authService = authService
}

func (s *Services) GetUserService() UserServiceInterface {
	if s.userService == nil {
		s.userService = NewUserService(s.repos.User)
	}

	return s.userService
}

func (s *Services) SetUserService(userService UserServiceInterface) {
	s.userService = userService
}
