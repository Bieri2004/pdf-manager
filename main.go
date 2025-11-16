package main

import (
	"fyne.io/fyne/v2/app"
)

func main() {
	// App initialisieren
	myApp := app.New()

	// Bibliothek erstellen
	library := NewPDFLibrary()

	// UI aufbauen
	ui := NewPDFManagerUI(myApp, library)

	// Anzeigen und starten
	ui.Show()
}
