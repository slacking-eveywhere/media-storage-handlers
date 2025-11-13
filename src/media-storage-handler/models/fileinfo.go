// Package models provides data structures for file metadata and configurations.
package models

import "time"

// FileInfo represents metadata for a single file or directory.
type FileInfo struct {
	Name             string
	Path             string
	Size             int64
	IsDir            bool
	CreationDate     time.Time
	ModificationDate time.Time
	Extension        string
	Selected         bool
	Expanded         bool // For tree view: whether directory is expanded
	Depth            int  // Indentation level in tree view
}

// Profile represents a scan profile configuration.
type Profile struct {
	Name     string
	RootPath string
	Created  time.Time
}
