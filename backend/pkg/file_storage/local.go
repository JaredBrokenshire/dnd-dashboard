package file_storage

import (
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrDirectoryNotEmpty = errors.New("directory is not empty")
	ErrFileNotExist      = errors.New("file does not exist")
	ErrPathNotExist      = errors.New("path does not exist")
	ErrIsDirectory       = errors.New("path is a directory, not a file")
)

type FileContext interface {
	File(file string) error
}

type LocalStorage struct {
	Storage string
}

var folderLocations = []string{"../", "../../"}

func NewLocalStorage(localStoragePath string) *LocalStorage {

	// Let's find the main folder
	locationParts := strings.Split(localStoragePath, "/")

	if _, err := os.Stat(locationParts[0]); os.IsNotExist(err) {
		// Loop through spossible folder locations checking for the folder
		for _, folderLocation := range folderLocations {
			if _, err := os.Stat(folderLocation + locationParts[0]); !os.IsNotExist(err) {
				// If this folder exists then update the localStoragePath
				localStoragePath = folderLocation + localStoragePath
				log.Printf("Found location: updating location storage path to %v\n", localStoragePath)
				break
			}
		}
	}

	// make sure the storage directory exists
	if _, err := os.Stat(localStoragePath); os.IsNotExist(err) {
		err := os.Mkdir(localStoragePath, 0755)
		if err != nil {
			log.Fatalf("FATAL: Error starting local storage service. Unable to create folder for local handler: %v", err)
		}
	}
	return &LocalStorage{
		Storage: localStoragePath,
	}
}

func (s *LocalStorage) Get(c FileContext, path string) error {
	return c.File(s.Storage + path)
}

func (s *LocalStorage) ReadFile(path string) ([]byte, error) {
	fullPath := filepath.Join(s.Storage, path)
	if info, err := os.Stat(fullPath); err == nil && info.IsDir() {
		return nil, ErrIsDirectory
	}
	res, err := os.ReadFile(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			if _, statErr := os.Stat(filepath.Dir(fullPath)); os.IsNotExist(statErr) {
				return nil, ErrPathNotExist
			}
			return nil, ErrFileNotExist
		}
		return nil, err
	}
	return res, nil
}

func (s *LocalStorage) Save(path string, file io.Reader, filename string) error {

	uploadPath := filepath.Join(s.Storage, path)
	err := os.MkdirAll(uploadPath, 0755)
	if err != nil {
		return err
	}

	// Destination
	dst, err := os.Create(filepath.Join(uploadPath, filename))
	if err != nil {
		log.Printf("Error creating file: %v", err)
		return ErrFileNotExist
	}
	defer dst.Close()

	// Copy
	if _, err = io.Copy(dst, file); err != nil {
		return err
	}

	return nil
}

func (s *LocalStorage) Delete(path string) error {
	err := os.Remove(filepath.Join(s.Storage, path))
	if err != nil {
		// os.Remove on a non-empty directory produces different messages across
		// operating systems. Normalise to a single sentinel so callers and tests
		// are OS-independent.
		if info, statErr := os.Stat(filepath.Join(s.Storage, path)); statErr == nil && info.IsDir() {
			return ErrDirectoryNotEmpty
		}
		if os.IsNotExist(err) {
			if _, statErr := os.Stat(filepath.Dir(filepath.Join(s.Storage, path))); os.IsNotExist(statErr) {
				return ErrPathNotExist
			}
			return ErrFileNotExist
		}
		return err
	}
	return nil
}

func (s *LocalStorage) DeleteDir(path string) error {
	err := os.RemoveAll(filepath.Join(s.Storage, path))
	return err
}

func (s *LocalStorage) test() error {
	return nil
}
