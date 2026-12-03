package services

import (
	"dnd/db/repositories"
	"dnd/pkg/file_storage"
	"github.com/jinzhu/gorm"
)

type Services struct {
	db    *gorm.DB
	repos *repositories.Repos

	// File Storage
	fileStore file_storage.Store

	// Services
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

func (s *Services) GetFileStore() file_storage.Store {
	if s.fileStore == nil {
		s.fileStore = file_storage.NewLocalStorage("assets/files")
	}

	return s.fileStore
}

func (s *Services) SetFileStore(fileStore file_storage.Store) {
	s.fileStore = fileStore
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
