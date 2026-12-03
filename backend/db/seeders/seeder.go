package seeders

import (
	"dnd/pkg/file_storage"
	"fmt"
	"github.com/jinzhu/gorm"
	"os"
	"path/filepath"
)

type SeedCaller interface {
	GetName() string
	Seed()
}

type Seeder struct {
	DB        *gorm.DB
	FileStore file_storage.Store
}

func NewSeeder(db *gorm.DB, fileStore file_storage.Store) *Seeder {
	return &Seeder{
		DB:        db,
		FileStore: fileStore,
	}
}

func (s *Seeder) List() []SeedCaller {
	return []SeedCaller{
		// Auth
		NewRoleSeeder(s.DB),
		NewUserSeeder(s.DB),
		// Classes
		NewClassSeeder(s.DB),
		NewClassLogoSeeder(s.DB, s.FileStore),
		NewClassCardBackgroundSeeder(s.DB, s.FileStore),
		// Races
		NewTraitSeeder(s.DB),
		NewRaceSeeder(s.DB),
		NewRaceCardBackgroundSeeder(s.DB, s.FileStore),
	}
}

func (s *Seeder) Run() {
	for _, seeder := range s.List() {
		fmt.Printf("Seeding %s...\n", seeder.GetName())
		seeder.Seed()
		fmt.Printf("Seeded %s\n", seeder.GetName())
	}
}

// resolveDir returns the first path (trying cwd, then ../cwd, then ../../cwd)
// where the directory exists, or empty string if none found.
func resolveDir(path string) string {
	prefixes := []string{"", "../", "../../"}
	for _, prefix := range prefixes {
		candidate := filepath.Join(prefix, path)
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return ""
}
