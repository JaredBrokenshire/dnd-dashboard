package services

import (
	"dnd/db/migrations/repositories"
	"github.com/jinzhu/gorm"
)

type Services struct {
	db    *gorm.DB
	repos *repositories.Repos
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
