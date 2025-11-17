package main

import (
	"fmt"
	"os/exec"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

// PDFManagerUI enthält alle UI-Komponenten
type PDFManagerUI struct {
	window      fyne.Window
	library     *PDFLibrary
	storage     *StorageManager
	pdfList     *widget.List
	statusLabel *widget.Label
}

// NewPDFManagerUI erstellt die komplette Benutzeroberfläche
func NewPDFManagerUI(app fyne.App, lib *PDFLibrary, storage *StorageManager) *PDFManagerUI {
	window := app.NewWindow("PDF Literatur Manager")

	ui := &PDFManagerUI{
		window:  window,
		library: lib,
		storage: storage,
	}

	ui.setupUI()
	return ui
}

// setupUI baut das komplette Layout auf
func (ui *PDFManagerUI) setupUI() {
	// Status-Label für Feedback
	ui.statusLabel = widget.NewLabel("Bereit. Klicke 'PDF importieren' um zu starten.")

	// Liste für PDFs
	ui.pdfList = widget.NewList(
		func() int {
			return len(ui.library.Documents)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("Template")
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			label := obj.(*widget.Label)
			doc := ui.library.Documents[id]
			label.SetText(fmt.Sprintf("%s (%s)", doc.Title, doc.Category))
		},
	)

	// Doppelklick zum Öffnen
	ui.pdfList.OnSelected = func(id widget.ListItemID) {
		doc := ui.library.Documents[id]
		ui.openPDF(doc.FilePath)
		ui.statusLabel.SetText(fmt.Sprintf("Öffne: %s", doc.Title))
	}

	// Import-Button
	importButton := widget.NewButton("PDF importieren", func() {
		ui.showFilePickerDialog()
	})

	// Layout zusammensetzen
	content := container.NewBorder(
		container.NewVBox(importButton, ui.statusLabel), // Oben: Button + Status
		nil,        // Unten: nichts
		nil,        // Links: nichts
		nil,        // Rechts: nichts
		ui.pdfList, // Mitte: PDF-Liste
	)

	ui.window.SetContent(content)
	ui.window.Resize(fyne.NewSize(600, 400))
}

// showFilePickerDialog öffnet den Dateiauswahl-Dialog
func (ui *PDFManagerUI) showFilePickerDialog() {
	// PDF-Filter erstellen
	pdfFilter := storage.NewExtensionFileFilter([]string{".pdf"})

	// File-Dialog mit Callback
	fileDialog := dialog.NewFileOpen(
		func(reader fyne.URIReadCloser, err error) {
			ui.handleFileSelection(reader, err)
		},
		ui.window,
	)

	fileDialog.SetFilter(pdfFilter)
	fileDialog.Show()
}

// handleFileSelection verarbeitet die ausgewählte Datei
func (ui *PDFManagerUI) handleFileSelection(reader fyne.URIReadCloser, err error) {
	// Fehlerbehandlung
	if err != nil {
		dialog.ShowError(err, ui.window)
		return
	}

	// Abbruch durch User
	if reader == nil {
		ui.statusLabel.SetText("Kein PDF ausgewählt.")
		return
	}

	defer reader.Close()

	// Dateipfad und Name extrahieren
	filePath := reader.URI().Path()
	fileName := filepath.Base(filePath)

	// Dialog für zusätzliche Infos öffnen
	ui.showMetadataDialog(filePath, fileName)
}

// showMetadataDialog fragt Kategorie und Titel ab
func (ui *PDFManagerUI) showMetadataDialog(filePath, fileName string) {
	// Eingabefelder
	titleEntry := widget.NewEntry()
	titleEntry.SetPlaceHolder("Titel des Dokuments")
	titleEntry.SetText(fileName) // Standardwert: Dateiname

	categoryEntry := widget.NewEntry()
	categoryEntry.SetPlaceHolder("Kategorie (z.B. Informatik)")

	// Formular
	formItems := []*widget.FormItem{
		widget.NewFormItem("Titel", titleEntry),
		widget.NewFormItem("Kategorie", categoryEntry),
	}

	// Dialog mit Bestätigung
	dialog.ShowForm("PDF-Details", "Speichern", "Abbrechen", formItems,
		func(confirmed bool) {
			if confirmed {
				ui.addPDFToLibrary(filePath, titleEntry.Text, categoryEntry.Text)
			} else {
				ui.statusLabel.SetText("Import abgebrochen.")
			}
		},
		ui.window,
	)
}

// addPDFToLibrary fügt das PDF der Bibliothek hinzu
func (ui *PDFManagerUI) addPDFToLibrary(filePath, title, category string) {
	// Validierung
	if title == "" {
		title = filepath.Base(filePath)
	}
	if category == "" {
		category = "Unkategorisiert"
	}

	// Dokument erstellen
	doc := PDFDocument{
		ID:       fmt.Sprintf("pdf_%d", len(ui.library.Documents)+1),
		Title:    title,
		FilePath: filePath,
		Category: category,
		Tags:     []string{},
	}

	// Zur Bibliothek hinzufügen
	ui.library.AddDocument(doc)

	// Sofort speichern!
	if err := ui.storage.SaveLibrary(ui.library); err != nil {
		dialog.ShowError(err, ui.window)
		ui.statusLabel.SetText("Fehler beim Speichern!")
		return
	}

	// UI aktualisieren
	ui.pdfList.Refresh()
	ui.statusLabel.SetText(fmt.Sprintf("'%s' erfolgreich importiert und gespeichert!", title))
}

// openPDF öffnet ein PDF mit dem Standard-Viewer des Systems
func (ui *PDFManagerUI) openPDF(filePath string) {
	// Für Linux (Ubuntu)
	cmd := exec.Command("xdg-open", filePath)

	if err := cmd.Start(); err != nil {
		dialog.ShowError(err, ui.window)
	}
}

// Show zeigt das Hauptfenster an
func (ui *PDFManagerUI) Show() {
	ui.window.ShowAndRun()
}
