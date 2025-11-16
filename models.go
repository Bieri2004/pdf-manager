package main

// PDFDocument repräsentiert ein einzelnes PDF-Dokument in unserer Sammlung
type PDFDocument struct {
	ID       string   // Eindeutige ID (z.B. UUID oder automatisch generiert)
	Title    string   // Titel des Dokuments
	FilePath string   // Vollständiger Pfad zur PDF-Datei
	Category string   // Kategorie (z.B. "Informatik", "Psychologie")
	Tags     []string // Suchbegriffe/Schlagwörter
}

// PDFLibrary verwaltet die Sammlung aller PDF-Dokumente
type PDFLibrary struct {
	Documents []PDFDocument // Alle gespeicherten PDFs
}

// NewPDFLibrary erstellt eine neue leere Bibliothek
func NewPDFLibrary() *PDFLibrary {
	return &PDFLibrary{
		Documents: []PDFDocument{},
	}
}

// AddDocument fügt ein neues PDF zur Bibliothek hinzu
func (lib *PDFLibrary) AddDocument(doc PDFDocument) {
	lib.Documents = append(lib.Documents, doc)
}
