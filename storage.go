package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// StorageManager kümmert sich um Speicherung und Laden von Daten
type StorageManager struct {
	filePath string // Pfad zur JSON-Datei
}

// NewStorageManager erstellt einen neuen Storage-Manager
// Es verwendet ein Standard-Verzeichnis im Home-Verzeichnis des Users
func NewStorageManager() (*StorageManager, error) {
	// Verzeichnis für Anwendungsdaten erstellen
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	appDataDir := filepath.Join(homeDir, ".pdf-manager")

	// Verzeichnis erstellen, falls nicht vorhanden
	if err := os.MkdirAll(appDataDir, 0755); err != nil {
		return nil, err
	}

	filePath := filepath.Join(appDataDir, "library.json")

	return &StorageManager{
		filePath: filePath,
	}, nil
}

// LoadLibrary lädt die Bibliothek aus der JSON-Datei
func (sm *StorageManager) LoadLibrary() (*PDFLibrary, error) {
	// Wenn Datei nicht existiert, neue leere Bibliothek zurückgeben
	if _, err := os.Stat(sm.filePath); errors.Is(err, os.ErrNotExist) {
		return NewPDFLibrary(), nil
	}

	// Datei lesen
	data, err := os.ReadFile(sm.filePath)
	if err != nil {
		return nil, err
	}

	// JSON unmarshal (konvertieren in Go-Objekt)
	var library PDFLibrary
	if err := json.Unmarshal(data, &library); err != nil {
		return nil, err
	}

	return &library, nil
}

// SaveLibrary speichert die Bibliothek in eine JSON-Datei
func (sm *StorageManager) SaveLibrary(library *PDFLibrary) error {
	// In JSON umwandeln (mit schöner Formatierung)
	data, err := json.MarshalIndent(library, "", "  ")
	if err != nil {
		return err
	}

	// In Datei schreiben
	if err := os.WriteFile(sm.filePath, data, 0644); err != nil {
		return err
	}

	return nil
}

// GetStoragePath gibt den Pfad zur Speicherdatei zurück
// Nützlich für Debugging/Info
func (sm *StorageManager) GetStoragePath() string {
	return sm.filePath
}
