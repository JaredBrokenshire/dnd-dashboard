package seeders

import (
	"fmt"
	"github.com/jinzhu/gorm"
)

type Seeder struct {
	DB *gorm.DB
}

func NewSeeder(db *gorm.DB) *Seeder {
	return &Seeder{
		DB: db,
	}
}

func (s *Seeder) Seed() {
	fmt.Println("Seeding roles")
	s.SetRoles()
	fmt.Println("Seeded roles")

	fmt.Println("Seeding users")
	s.SetUsers()
	fmt.Println("Seeded users")
}
