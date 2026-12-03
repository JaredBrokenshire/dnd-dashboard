package services

import (
	"dnd/db/repositories"
	"dnd/pkg/file_storage"
	"github.com/jinzhu/gorm"
)

type Dependencies struct {
	db    *gorm.DB
	repos *repositories.Repos

	// File Storage
	fileStore file_storage.Store

	// Services
	authService  AuthServiceInterface
	userService  UserServiceInterface
	classService ClassServiceInterface
	raceService  RaceServiceInterface
}

func NewDependencies(db *gorm.DB, repos *repositories.Repos) *Dependencies {
	return &Dependencies{
		db:    db,
		repos: repos,
	}
}

func (s *Dependencies) GetDB() *gorm.DB {
	return s.db
}

func (s *Dependencies) GetFileStore() file_storage.Store {
	if s.fileStore == nil {
		s.fileStore = file_storage.NewLocalStorage("assets/files")
	}

	return s.fileStore
}

func (s *Dependencies) SetFileStore(fileStore file_storage.Store) {
	s.fileStore = fileStore
}

func (s *Dependencies) GetAuthService() AuthServiceInterface {
	if s.authService == nil {
		s.authService = NewAuthService(s.db, s.repos.User, s.repos.Role)
	}

	return s.authService
}

func (s *Dependencies) SetAuthService(authService AuthServiceInterface) {
	s.authService = authService
}

func (s *Dependencies) GetUserService() UserServiceInterface {
	if s.userService == nil {
		s.userService = NewUserService(s.repos.User)
	}

	return s.userService
}

func (s *Dependencies) SetUserService(userService UserServiceInterface) {
	s.userService = userService
}

func (s *Dependencies) GetClassService() ClassServiceInterface {
	if s.classService == nil {
		s.classService = NewClassService(s.repos.Class)
	}

	return s.classService
}

func (s *Dependencies) SetClassService(classService ClassServiceInterface) {
	s.classService = classService
}

func (s *Dependencies) GetRaceService() RaceServiceInterface {
	if s.raceService == nil {
		s.raceService = NewRaceService(s.repos.Race)
	}

	return s.raceService
}

func (s *Dependencies) SetRaceService(raceService RaceServiceInterface) {
	s.raceService = raceService
}
