package seeders

import (
	"dnd/db/models"
	"dnd/pkg/logging"
	"fmt"
	"github.com/jinzhu/gorm"
)

type RoleSeeder struct {
	DB *gorm.DB
}

func NewRoleSeeder(db *gorm.DB) *RoleSeeder {
	return &RoleSeeder{DB: db}
}

func (s *RoleSeeder) GetName() string {
	return "Roles"
}

func (s *RoleSeeder) Seed() {
	roles := []models.Role{
		{
			ID:   1,
			Name: models.RoleAdmin,
		},
		{
			ID:   2,
			Name: models.RoleUser,
		},
	}

	for _, role := range roles {
		err := s.DB.Where("id = ?", role.ID).FirstOrCreate(&role).Error
		if err != nil {
			logging.Logger.LogWarn().Msg(fmt.Sprintf("Error creating role with id `%v` in seeders: %v", role.ID, s.DB.Error))
		}
	}
}
