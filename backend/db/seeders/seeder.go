package seeders

import (
	"dnd/pkg/file_storage"
	"fmt"
	"github.com/jinzhu/gorm"
	"os"
	"path/filepath"
)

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

func (s *Seeder) Seed() {
	fmt.Println("Seeding roles")
	s.SetRoles()
	fmt.Println("Seeded roles")

	fmt.Println("Seeding users")
	s.SetUsers()
	fmt.Println("Seeded users")

	// Classes
	fmt.Println("Seeding classes")
	s.SetClasses()
	fmt.Println("Seeded classes")
	fmt.Println("Seeding class logos")
	s.SetClassLogos()
	fmt.Println("Seeded class logos")
	fmt.Println("Seeding class card backgrounds")
	s.SetClassCardBackgrounds()
	fmt.Println("Seeded class card backgrounds")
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
