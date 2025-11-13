package main

import (
	"crypto/md5"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/lib/pq"
	models "lambda.com/mediaStorageHandlers/models"
	"lambda.com/mediaStorageHandlers/ui"
)

type listContentResult struct {
	index    int
	path     string
	fileInfo fs.FileInfo
	isDir    bool
}

func getSerie(path string, fileInfo fs.FileInfo, isDir bool) models.Serie {
	if !isDir {
		log.Fatal("Movie should be a directory")
	}
	serie := models.Serie{
		Path: path,
	}

	serieContentPaths := listContentFolders(path)

	for serieContentPath := range serieContentPaths {
		var extension string

		if fileInfo.IsDir() {
			extension = "dir"
		} else {
			extension = filepath.Ext(path)
		}

		serie.Files = append(serie.Files, models.MediaFile{
			Path:             serieContentPath.path,
			Size:             int(serieContentPath.fileInfo.Size()),
			CreationDate:     serieContentPath.fileInfo.ModTime().Format("2006-01-02T15:04:05"),
			ModificationDate: serieContentPath.fileInfo.ModTime().Format("2006-01-02T15:04:05"),
			Extension:        extension,
		})
	}

	return serie
}

func getMovie(path string, fileInfo fs.FileInfo, isDir bool) models.Movie {
	if !isDir {
		log.Fatal("Movie should be a directory")
	}
	movie := models.Movie{
		Path: path,
	}

	movieContentPaths := listContentFolders(path)

	for movieContentPath := range movieContentPaths {
		var extension string

		if fileInfo.IsDir() {
			extension = "dir"
		} else {
			extension = filepath.Ext(path)
		}

		movie.Files = append(movie.Files, models.MediaFile{
			Path:             movieContentPath.path,
			Size:             int(movieContentPath.fileInfo.Size()),
			CreationDate:     movieContentPath.fileInfo.ModTime().Format("2006-01-02T15:04:05"),
			ModificationDate: movieContentPath.fileInfo.ModTime().Format("2006-01-02T15:04:05"),
			Extension:        extension,
		})
	}

	return movie
}

func listContentFolders(rootPath string) <-chan listContentResult {
	ch := make(chan listContentResult)
	go func() {
		defer close(ch)

		entries, err := os.ReadDir(rootPath)
		if err != nil {
			log.Fatal(err)
		}

		for index, entry := range entries {
			info, err := entry.Info()
			if err != nil {
				log.Fatal(err)
			}
			ch <- listContentResult{index, filepath.Join(rootPath, entry.Name()), info, entry.IsDir()}
		}
	}()
	return ch
}

func Md5HashFile(path string) string {

	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	hasher := md5.New()

	if _, err := io.Copy(hasher, file); err != nil {
		log.Fatal(err)
	}

	return fmt.Sprintf("%x", hasher.Sum(nil))
}

// func contentList(table *tview.Table, rootPath string) {
// 	contentPaths := listContentFolders(rootPath)

// 	for contentPath := range contentPaths {
// 		movie := getMovie(contentPath.path, contentPath.fileInfo, contentPath.isDir)
// 		values := reflect.ValueOf(movie)
// 		types := values.Type()

// 		for i := 0; i < values.NumField(); i++ {
// 			var tableCell *tview.TableCell
// 			var color tcell.Color

// 			if contentPath.index < 1 {
// 				t := types.Field(i).Name
// 				color = tcell.ColorYellow
// 				tableCell = tview.NewTableCell(t).SetTextColor(color).SetAlign(tview.AlignCenter)
// 				table.SetCell(contentPath.index, i, tableCell)
// 			} else {
// 				color = tcell.ColorWhite
// 				value := values.Field(i).String()
// 				tableCell = tview.NewTableCell(value).SetTextColor(color).SetAlign(tview.AlignCenter)
// 				table.SetCell(contentPath.index, i, tableCell)
// 			}
// 		}

// 	}
// 	// app.SetFocus(table)
// }

func main() {

	if len(os.Args) <= 3 {
		log.Fatal("Missing arguments")
		panic("Missing arguments")
	}

	_type := os.Args[1]
	rootPath := os.Args[2]
	mediaType := os.Args[3]

	var pqErr *pq.Error

	driver := "postgres"
	dbConfigString := "host=postgres port=5432 user=user password=password dbname=media_storage sslmode=disable"

	switch _type {
	case "term":

		// open database
		db := models.OpenSqlDb(driver, dbConfigString)
		// end open database

		contentPaths := listContentFolders(rootPath)

		for contentPath := range contentPaths {
			if mediaType == "movie" {
				movie := getMovie(contentPath.path, contentPath.fileInfo, contentPath.isDir)
				fmt.Println("movie", movie.Path)

				err := db.CreateMovie(movie)

				// Check if movie already exists and ignore the error because it is not a real issue.
				if errors.As(err, &pqErr) {
					switch pqErr.Code {
					case "23505": // unique_violation
						fmt.Printf("Movie already exists with path %s\n", movie.Path)
						err = nil
					default:
						log.Panicf("SQL error (%s) : %v\n", pqErr.Code, pqErr.Message)
					}
				}

				if err != nil {
					log.Println(err)
				}
				// for file := range movie.Files {
				// 	// db.CreateMediaFile(movie.Files[file])
				// }

			} else if mediaType == "serie" {
				serie := getSerie(contentPath.path, contentPath.fileInfo, contentPath.isDir)
				fmt.Println("serie", serie)
			} else {
				log.Fatal("Unknown media type")
			}
		}
	case "gui":
		ui.StartSshServer()
	case "tui":
		ui.StartDirectTUI()
	default:
		log.Fatal("Launch with gui, tui, or term as first argument")
	}
}
