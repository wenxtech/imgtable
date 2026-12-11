package imgtable

import (
	"image"
	"os"
	"testing"
)

// TestNewImgTable tests creating a new ImgTable instance
func TestNewImgTable(t *testing.T) {
	imgt, err := New()
	if err != nil {
		t.Fatalf("Failed to create ImgTable: %v", err)
	}
	if imgt == nil {
		t.Fatal("ImgTable should not be nil")
	}
	// Test default values
	if imgt.TitlePosition != TextPositionCenter {
		t.Errorf("Expected default TitlePosition to be %s, got %s", TextPositionCenter, imgt.TitlePosition)
	}
	if imgt.TextPosition != TextPositionCenter {
		t.Errorf("Expected default TextPosition to be %s, got %s", TextPositionCenter, imgt.TextPosition)
	}
	if imgt.Padding != DefaultPadding {
		t.Errorf("Expected default Padding to be %d, got %d", DefaultPadding, imgt.Padding)
	}
	if imgt.BorderPadding != DefaultBorderPadding {
		t.Errorf("Expected default BorderPadding to be %d, got %d", DefaultBorderPadding, imgt.BorderPadding)
	}
}

// TestImgTableMethods tests various methods of ImgTable
func TestImgTableMethods(t *testing.T) {
	imgt, err := New()
	if err != nil {
		t.Fatalf("Failed to create ImgTable: %v", err)
	}

	// Test Title method
	title := "Test Title"
	result := imgt.Title(title)
	if result != imgt {
		t.Error("Title method should return the same ImgTable instance")
	}
	if imgt.title != title {
		t.Errorf("Expected title to be %s, got %s", title, imgt.title)
	}

	// Test Header method
	header := []string{"Column 1", "Column 2", "Column 3"}
	result = imgt.Header(header)
	if result != imgt {
		t.Error("Header method should return the same ImgTable instance")
	}
	if len(imgt.header) != len(header) {
		t.Errorf("Expected header length %d, got %d", len(header), len(imgt.header))
	}

	// Test Data method
	data := [][]string{
		{"Row 1, Col 1", "Row 1, Col 2", "Row 1, Col 3"},
		{"Row 2, Col 1", "Row 2, Col 2", "Row 2, Col 3"},
	}
	result = imgt.Data(data)
	if result != imgt {
		t.Error("Data method should return the same ImgTable instance")
	}
	if len(imgt.data) != len(data) {
		t.Errorf("Expected data rows %d, got %d", len(data), len(imgt.data))
	}
}

// TestRender tests rendering table
func TestRender(t *testing.T) {
	imgt, err := New()
	if err != nil {
		t.Fatalf("Failed to create ImgTable: %v", err)
	}

	// Set table data
	imgt.Title("Test Table").
		Header([]string{"Name", "Age", "City"}).
		Data([][]string{
			{"John Doe", "30", "New York"},
			{"Jane Smith", "25", "London"},
			{"Bob Johnson", "35", "Paris"},
		})

	// Render table
	result := imgt.Render()
	if result != imgt {
		t.Error("Render method should return the same ImgTable instance")
	}
	if imgt.img == nil {
		t.Error("ImgTable.img should not be nil after Render")
	}
	// Check image dimensions
	if imgt.img.Bounds().Dx() == 0 || imgt.img.Bounds().Dy() == 0 {
		t.Error("Image should have non-zero dimensions after Render")
	}
}

// TestSaveTable tests saving table to file
func TestSaveTable(t *testing.T) {
	imgt, err := New()
	if err != nil {
		t.Fatalf("Failed to create ImgTable: %v", err)
	}

	// set table data
	imgt.Title("Test Table").
		Header([]string{"Name", "Age"}).
		Data([][]string{
			{"John", "30"},
			{"Jane", "25"},
		})

	// Render and save
	imgt.Render()
	fileName := "test_table.png"
	defer os.Remove(fileName) // Remove file after test

	err = imgt.Save(fileName)
	if err != nil {
		t.Fatalf("Failed to save table: %v", err)
	}

	// Check if file exists
	if _, err := os.Stat(fileName); os.IsNotExist(err) {
		t.Fatalf("Expected file %s to exist, but it doesn't", fileName)
	}
}

// TestCustomOptions tests custom options
func TestCustomOptions(t *testing.T) {
	// Test custom position and padding
	opt := &Opt{
		Position: Position{
			TitlePosition: TextPositionLeft,
			TextPosition:  TextPositionRight,
		},
		Padding:       20,
		BorderPadding: 5,
	}

	imgt, err := New(opt)
	if err != nil {
		t.Fatalf("Failed to create ImgTable with custom options: %v", err)
	}

	if imgt.TitlePosition != TextPositionLeft {
		t.Errorf("Expected TitlePosition to be %s, got %s", TextPositionLeft, imgt.TitlePosition)
	}
	if imgt.TextPosition != TextPositionRight {
		t.Errorf("Expected TextPosition to be %s, got %s", TextPositionRight, imgt.TextPosition)
	}
	if imgt.Padding != 20 {
		t.Errorf("Expected Padding to be 20, got %d", imgt.Padding)
	}
	if imgt.BorderPadding != 5 {
		t.Errorf("Expected BorderPadding to be 5, got %d", imgt.BorderPadding)
	}
}

// TestDefFontFace tests default font loading
func TestDefFontFace(t *testing.T) {
	face, err := DefFontFace()
	if err != nil {
		t.Fatalf("Failed to get default font face: %v", err)
	}
	if face == nil {
		t.Fatal("Default font face should not be nil")
	}
	// Second call should return cached font
	face2, err := DefFontFace()
	if err != nil {
		t.Fatalf("Failed to get default font face on second call: %v", err)
	}
	if face2 != face {
		t.Error("Expected second call to DefFontFace to return the same instance")
	}
}

// TestMeasureTextWidth tests text width measurement
func TestMeasureTextWidth(t *testing.T) {
	face, err := DefFontFace()
	if err != nil {
		t.Fatalf("Failed to get default font face: %v", err)
	}

	// Test different text lengths
	shortText := "Short"
	longText := "This is a longer text string"

	shortWidth := measureTextWidth(face, shortText)
	longWidth := measureTextWidth(face, longText)

	if shortWidth <= 0 {
		t.Error("Short text width should be positive")
	}
	if longWidth <= 0 {
		t.Error("Long text width should be positive")
	}
	if shortWidth >= longWidth {
		t.Error("Short text should have smaller width than long text")
	}
}

// TestCalcColumnWidths tests column width calculation
func TestCalcColumnWidths(t *testing.T) {
	face, err := DefFontFace()
	if err != nil {
		t.Fatalf("Failed to get default font face: %v", err)
	}

	headers := []string{"Name", "Age", "City"}
	data := [][]string{
		{"John Doe", "30", "New York"},
		{"Jane Smith", "25", "London"},
		{"Bob Johnson", "35", "Paris"},
	}

	widths := calcColumnWidths(headers, data, face, 50)
	if len(widths) != 3 {
		t.Errorf("Expected 3 column widths, got %d", len(widths))
	}
	for i, w := range widths {
		if w <= 0 {
			t.Errorf("Column %d width should be positive, got %d", i, w)
		}
	}
}

// TestDrawText tests text drawing functionality
func TestDrawText(t *testing.T) {
	face, err := DefFontFace()
	if err != nil {
		t.Fatalf("Failed to get default font face: %v", err)
	}

	// Create a small image for testing
	img := image.NewRGBA(image.Rect(0, 0, 200, 100))
	rect := image.Rect(0, 0, 200, 100)
	text := "Test Text"

	// test different position
	positions := []TextPosition{TextPositionLeft, TextPositionCenter, TextPositionRight}
	for _, pos := range positions {
		// clean img before every test
		fillRect(img, img.Bounds(), image.White)
		drawText(img, face, text, rect, image.Black, pos)
	}
}
