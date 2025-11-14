package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	// Erstellt eine neue Fyne-Anwendung
	myApp := app.New()
	// Erstellt ein Hauptfenster mit Titel
	myWindow := myApp.NewWindow("PDF Literatur Manager")

	// Erstes Label-Widget (Platzhalter)
	label := widget.NewLabel("Willkommen zu deinem PDF Literatur Manager!")

	// Layout: Das Label mittig platzieren
	content := container.NewVBox(label)

	// Inhalt setzen und das Fenster anzeigen
	myWindow.SetContent(content)
	myWindow.Resize(fyne.NewSize(400, 200)) // Fenstergröße setzen
	myWindow.ShowAndRun()
}
