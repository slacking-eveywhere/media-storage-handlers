package model

import (
	"database/sql"
	"log"
)

type CurrentDB struct {
	*sql.DB
}

func OpenSqlDb(driver string, dbConfigString string) *CurrentDB {
	db, err := sql.Open(driver, dbConfigString)

	if err != nil {
		log.Fatal(err)
	}

	return &CurrentDB{db}
}

// Create a new MediaFile record in the database
func (db *CurrentDB) CreateMediaFile(mediaFile MediaFile) error {
	stmt, err := db.Prepare("INSERT INTO media_files (path, size, hash, creation_date, modification_date, extension) VALUES ($1, $2, $3, $4, $5, $6)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(mediaFile.Path, mediaFile.Size, mediaFile.Hash, mediaFile.CreationDate, mediaFile.ModificationDate, mediaFile.Extension)
	return err
}

// Read a MediaFile record from the database by ID
func (db *CurrentDB) ReadMediaFile(id int) (MediaFile, error) {
	stmt, err := db.Prepare("SELECT * FROM media_files WHERE id = $1")
	if err != nil {
		return MediaFile{}, err
	}
	defer stmt.Close()

	var mediaFile MediaFile
	err = stmt.QueryRow(id).Scan(&mediaFile.Id, &mediaFile.Path, &mediaFile.Size, &mediaFile.Hash, &mediaFile.CreationDate, &mediaFile.ModificationDate, &mediaFile.Extension)
	return mediaFile, err
}

// Update a MediaFile record in the database
func (db *CurrentDB) UpdateMediaFile(mediaFile MediaFile) error {
	stmt, err := db.Prepare("UPDATE media_files SET path = $1, size = $2, hash = $3, creation_date = $4, modification_date = $5, extension = $6 WHERE id = $7")
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(mediaFile.Path, mediaFile.Size, mediaFile.Hash, mediaFile.CreationDate, mediaFile.ModificationDate, mediaFile.Extension, mediaFile.Id)
	return err
}

// Delete a MediaFile record from the database by ID
func (db *CurrentDB) DeleteMediaFile(id int) error {
	stmt, err := db.Prepare("DELETE FROM media_files WHERE id = $1")
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(id)
	return err
}

// Create a new Movie record in the database
func (db *CurrentDB) CreateMovie(movie Movie) error {
	stmt, err := db.Prepare("INSERT INTO media_files.movies (tmdb_id, path) VALUES ($1, $2)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(movie.TmdbId, movie.Path)
	return err
}

// Get a Movie record from the database by path
func (db *CurrentDB) GetMovieByPath(path string) (Movie, error) {
	stmt, err := db.Prepare("SELECT * FROM media_files.movies WHERE path = $1")
	if err != nil {
		return Movie{}, err
	}
	defer stmt.Close()

	var movie Movie
	err = stmt.QueryRow(path).Scan(&movie.Id, &movie.TmdbId, &movie.Path)
	return movie, err
}

// Update a Movie record in the database
func (db *CurrentDB) UpdateMovie(movie Movie) error {
	stmt, err := db.Prepare("UPDATE media_files.movies SET tmdb_id = $1, path = $2 WHERE id = $3")
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(movie.TmdbId, movie.Path, movie.Id)
	return err
}

// Delete a Movie record from the database by ID
func (db *CurrentDB) DeleteMovie(id int) error {
	stmt, err := db.Prepare("DELETE FROM media_files.movies WHERE id = $1")
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(id)
	return err
}

// Create a new Serie record in the database
func (db *CurrentDB) CreateSerie(serie Serie) error {
	stmt, err := db.Prepare("INSERT INTO series (tmdb_id, path) VALUES ($1, $2)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(serie.TmdbId, serie.Path)
	return err
}

// Get a Serie record from the database by ID
func (db *CurrentDB) GetSerie(id int) (Serie, error) {
	stmt, err := db.Prepare("SELECT * FROM series WHERE id = $1")
	if err != nil {
		return Serie{}, err
	}
	defer stmt.Close()

	var serie Serie
	err = stmt.QueryRow(id).Scan(&serie.Id, &serie.TmdbId, &serie.Path)
	return serie, err
}
