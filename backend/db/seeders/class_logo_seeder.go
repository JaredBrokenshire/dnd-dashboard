package seeders

import (
	"bytes"
	"dnd/db/models"
	"dnd/pkg/file_storage"
	"dnd/pkg/logging"
	"fmt"
	"github.com/jinzhu/gorm"
	"github.com/labstack/gommon/random"
	"os"
	"path/filepath"
)

const ClassLogoSeedDir = "db/seeders/assets/classes/logos"

type ClassLogoSeeder struct {
	directory string
	DB        *gorm.DB
	FileStore file_storage.Store
}

func NewClassLogoSeeder(db *gorm.DB, fileStore file_storage.Store) *ClassLogoSeeder {
	return &ClassLogoSeeder{
		directory: ClassLogoSeedDir,
		DB:        db,
		FileStore: fileStore,
	}
}

func (s *ClassLogoSeeder) GetName() string {
	return "Class Logos"
}

func (s *ClassLogoSeeder) Seed() {
	if s.FileStore == nil {
		logging.Logger.LogWarn().Msg("seeders: skipping SetClassLogos — no file store configured")
		return
	}

	var classes []models.Class
	if err := s.DB.Find(&classes).Error; err != nil {
		logging.Logger.LogWarn().Msg(fmt.Sprintf("Seeder: SetClassLogos could not load classes: %v", err.Error()))
		return
	}

	// Resolve the seed asset directory, walking up from cwd if needed.
	assetDir := resolveDir(s.directory)
	if assetDir == "" {
		logging.Logger.LogWarn().Msg(fmt.Sprintf("Seeder: error finding asset dir %q - skipping", s.directory))
		return
	}

	for _, class := range classes {
		// Skip if this class already has a logo.
		if class.LogoFileID != 0 {
			continue
		}

		filename := fmt.Sprintf("%v.jpeg", class.ID)
		srcPath := filepath.Join(assetDir, filename)

		data, err := os.ReadFile(srcPath)
		if err != nil {
			// No seed image for this class — not an error, just skip.
			logging.Logger.LogInfo().Msg(fmt.Sprintf("Seeder: no seed logo for class %q (%v) - skipping", class.Name, srcPath))
			continue
		}

		storagePath := "/classes/logos"
		newFileName := fmt.Sprintf("%v.jpeg", random.String(16))
		if err := s.FileStore.Save(storagePath, bytes.NewReader(data), newFileName); err != nil {
			logging.Logger.LogWarn().Msg(fmt.Sprintf("Seeder: error saving logo for class %q: %v", class.Name, err.Error()))
			continue
		}

		file := models.File{
			Name:     newFileName,
			Location: fmt.Sprintf("%v/%v", storagePath, newFileName),
		}
		if err := s.DB.Create(&file).Error; err != nil {
			logging.Logger.LogWarn().Msg(fmt.Sprintf("Seeder: error creating file record for class %q: %v", class.Name, err.Error()))
			continue
		}

		if err := s.DB.Model(&class).Update("logo_file_id", file.ID).Error; err != nil {
			logging.Logger.LogWarn().Msg(fmt.Sprintf("Seeder: error updating logo_file_id for class %q: %v", class.Name, err.Error()))
		}
	}
}
