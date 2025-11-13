package model

type Model struct {
	DbName string
}

type MediaFile struct {
	Id               int
	Path             string
	Size             int
	Hash             string
	CreationDate     string
	ModificationDate string
	Extension        string
}

type Movie struct {
	Id     int
	TmdbId int
	Path   string
	Files  []MediaFile
}

type Serie struct {
	Id     int
	TmdbId int
	Path   string
	Files  []MediaFile
}
