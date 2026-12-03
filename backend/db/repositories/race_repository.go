package repositories

import (
	"dnd/db"
	"dnd/db/models"
	"github.com/jinzhu/gorm"
)

type RaceRepository struct {
	*Repository
}

func NewRaceRepository(db *gorm.DB) *RaceRepository {
	return &RaceRepository{
		Repository: &Repository{Db: db},
	}
}

func (r *RaceRepository) GetRaces(page, pageSize int, scopes []func(db *gorm.DB) *gorm.DB) ([]*models.Race, int, int) {
	var races []*models.Race
	pageSize, paginateFunc := db.Paginate(page, pageSize)

	r.Db.
		Preload("CardBackground").
		Preload("Traits").
		Scopes(paginateFunc).
		Scopes(scopes...).
		Find(&races)

	return races, page, pageSize
}

func (r *RaceRepository) Count(scopes []func(db *gorm.DB) *gorm.DB) int {
	var count int64
	r.Db.
		Model(&models.Race{}).
		Scopes(scopes...).
		Count(&count)

	return int(count)
}
