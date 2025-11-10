package filesoperations

import (
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
)

type Result struct {
	FolderContentList FolderContentList
	Error             error
}

type FolderContentList struct {
	Index            int
	Path             string
	FileInfo         fs.FileInfo
	IsDir            bool
	Extension        string
	CreationDate     string
	ModificationDate string
	Size             int
}

func (l FolderContentList) Name() string {
	return filepath.Base(l.Path)
}
func (l FolderContentList) FormatSize() string {
	size := ""
	sizeRange := []string{"KB", "MB", "GB", "TB", "PB", "EB", "ZB", "YB"}

	if !l.IsDir {
		for index, sizeString := range sizeRange {
			divisor := int(math.Pow(1024, float64(index+1)))
			if l.Size < 1024 && index == 0 {
				size = fmt.Sprintf("%d %s", l.Size, sizeString)
				break
			} else if l.Size < divisor {
				size = fmt.Sprintf("%.2f %s", float64(l.Size)/float64(int(math.Pow(1024, float64(index)))), sizeString)
				break
			} else {
				size = fmt.Sprintf("%d", l.Size)
			}
		}
	}
	return size
}

func ListContentFolders(rootPath string) (<-chan Result, error) {
	var extension string

	entries, err := os.ReadDir(rootPath)
	if err != nil {
		return nil, err
	}

	ch := make(chan Result)
	go func() {
		defer close(ch)

		for index, entry := range entries {
			path := filepath.Join(rootPath, entry.Name())

			info, err := entry.Info()
			if err != nil {
				ch <- Result{FolderContentList{}, err}
				return
			}

			if !entry.IsDir() {
				extension = filepath.Ext(path)
			} else {
				extension = ""
			}

			creationDate := info.ModTime().Format("2006-01-02T15:04:05")
			modificationDate := info.ModTime().Format("2006-01-02T15:04:05")

			size := int(info.Size())

			listContentResult := FolderContentList{
				index,
				path,
				info,
				entry.IsDir(),
				extension,
				creationDate,
				modificationDate,
				size,
			}

			ch <- Result{listContentResult, nil}
		}
	}()
	return ch, nil
}
