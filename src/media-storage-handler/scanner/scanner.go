// Package scanner provides directory scanning and file listing functionality.
package scanner

import (
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/slacking-eveywhere/media-storage-handler/models"
)

// ScanDirectory scans a directory and returns a list of files and subdirectories.
// It returns only the direct children of the directory, not recursive.
func ScanDirectory(path string) ([]models.FileInfo, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	var files []models.FileInfo
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue // Skip files we can't read
		}

		fullPath := filepath.Join(path, entry.Name())

		var creationTime time.Time
		var modTime time.Time

		if info != nil {
			modTime = info.ModTime()
			creationTime = modTime // Use modTime as creation time (Unix doesn't store creation time easily)
		}

		ext := ""
		if !info.IsDir() {
			ext = filepath.Ext(entry.Name())
		}

		files = append(files, models.FileInfo{
			Name:             entry.Name(),
			Path:             fullPath,
			Size:             info.Size(),
			IsDir:            info.IsDir(),
			CreationDate:     creationTime,
			ModificationDate: modTime,
			Extension:        ext,
			Selected:         false,
		})
	}

	return files, nil
}

// ScanDirectoryRecursive scans a directory recursively and returns all files.
func ScanDirectoryRecursive(rootPath string) ([]models.FileInfo, error) {
	var files []models.FileInfo

	err := filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // Skip files/dirs with errors
		}

		// Skip the root directory itself
		if path == rootPath {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return nil // Skip files we can't read
		}

		var creationTime time.Time
		var modTime time.Time

		if info != nil {
			modTime = info.ModTime()
			creationTime = modTime
		}

		ext := ""
		if !d.IsDir() {
			ext = filepath.Ext(d.Name())
		}

		files = append(files, models.FileInfo{
			Name:             d.Name(),
			Path:             path,
			Size:             info.Size(),
			IsDir:            d.IsDir(),
			CreationDate:     creationTime,
			ModificationDate: modTime,
			Extension:        ext,
			Selected:         false,
		})

		return nil
	})

	if err != nil {
		return nil, err
	}

	return files, nil
}
