package main

import (
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/dialog"
)

func main() {
	// App initialisieren
	myApp := app.New()

	// Storage-Manager erstellen
	storage, err := NewStorageManager()
	if err != nil {
		dialog.ShowError(err, nil)
		return
	}

	// Bibliothek laden (oder neue erstellen)
	library, err := storage.LoadLibrary()
	if err != nil {
		dialog.ShowError(err, nil)
		return
	}

	// UI aufbauen
	ui := NewPDFManagerUI(myApp, library, storage)

	// Anzeigen und starten
	ui.Show()
}
