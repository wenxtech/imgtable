package imgtable

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"runtime"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const (
	DefaultPadding       = 20
	DefaultBorderPadding = 15
)

type TextPosition string

const (
	TextPositionLeft   TextPosition = "left"
	TextPositionCenter TextPosition = "center"
	TextPositionRight  TextPosition = "right"
)

type Position struct {
	TitlePosition TextPosition
	TextPosition  TextPosition
}

type FontFace struct {
	TitleFace  font.Face
	HeaderFace font.Face
	TextFace   font.Face
}

type Color struct {
	BorderColor     color.Color
	TitleBgColor    color.Color
	HeaderBgColor   color.Color
	TextColor       color.Color
	HeaderTextColor color.Color
	BgColor         color.Color
}
type BorderStyle string

const (
	BorderStyleNone   BorderStyle = "none"
	BorderStyleNormal BorderStyle = "normal"
	BorderStyleColumn BorderStyle = "column"
)

type Opt struct {
	Position
	FontFace
	Color
	DefaultFontFace font.Face
	Padding         int
	BorderPadding   int
	BorderStyle     BorderStyle
}

type ImgTable struct {
	Opt
	img    *image.RGBA
	title  string
	header []string
	data   [][]string
}

var defaultFontFacePath = "/usr/share/fonts/truetype/ubuntu/UbuntuMono-R.ttf"

var defaultFontFace font.Face

func SetDefaultFontFacePath(path string) {
	defaultFontFacePath = path
}

func DefFontFace() (font.Face, error) {
	if defaultFontFace != nil {
		return defaultFontFace, nil
	}
	ff, err := LoadFont(defaultFontFacePath, 18, 0)
	if err != nil {
		return nil, err
	}
	defaultFontFace = ff
	return defaultFontFace, nil
}

func init() {
	if runtime.GOOS == "windows" {
		defaultFontFacePath = "C:\\Windows\\Fonts\\msyh.ttc"
	}
}

func New(opts ...*Opt) (*ImgTable, error) {
	opt := &Opt{}
	if len(opts) > 0 && opts[0] != nil {
		opt = opts[0]
	}
	ins, err := defOpt(opt)
	if err != nil {
		return nil, err
	}

	return ins, nil
}

func defOpt(opt *Opt) (*ImgTable, error) {
	ins := &ImgTable{
		Opt: *opt,
	}
	if ins.TitlePosition == "" {
		ins.TitlePosition = TextPositionCenter
	}
	if ins.TextPosition == "" {
		ins.TextPosition = TextPositionCenter
	}
	if ins.DefaultFontFace != nil {
		ins.TitleFace = ins.DefaultFontFace
		ins.HeaderFace = ins.DefaultFontFace
		ins.TextFace = ins.DefaultFontFace
	} else {
		face, err := DefFontFace()
		if err != nil {
			return nil, err
		}
		if ins.TitleFace == nil {
			ins.TitleFace = face
		}
		if ins.HeaderFace == nil {
			ins.HeaderFace = face
		}
		if ins.TextFace == nil {
			ins.TextFace = face
		}
	}
	if ins.BorderColor == nil {
		ins.BorderColor = color.RGBA{229, 230, 235, 255}
	}
	if ins.TitleBgColor == nil {
		ins.TitleBgColor = color.White
	}
	if ins.HeaderBgColor == nil {
		ins.HeaderBgColor = color.RGBA{242, 243, 245, 255}
	}
	if ins.TextColor == nil {
		ins.TextColor = color.RGBA{77, 77, 77, 255}
	}
	if ins.HeaderTextColor == nil {
		ins.HeaderTextColor = color.RGBA{29, 33, 41, 255}
	}
	if ins.BgColor == nil {
		ins.BgColor = color.White
	}

	switch ins.Padding {
	case 0:
		ins.Padding = DefaultPadding
	case -1:
		ins.Padding = 0
	}
	switch ins.BorderPadding {
	case 0:
		ins.BorderPadding = DefaultBorderPadding
	case -1:
		ins.BorderPadding = 0
	}
	switch ins.BorderStyle {
	case "":
		ins.BorderStyle = BorderStyleNormal
	}
	return ins, nil
}

func (imgt *ImgTable) Data(d [][]string) *ImgTable {
	imgt.data = d
	return imgt
}

func (imgt *ImgTable) Header(h []string) *ImgTable {
	imgt.header = h
	return imgt
}

func (imgt *ImgTable) Title(t string) *ImgTable {
	imgt.title = t
	return imgt
}

// LoadFont loads a font from file, supporting both TTF and TTC formats
// For TTC files, index specifies which font in the collection to load
// For TTF files, index is ignored
func LoadFont(path string, size float64, index int) (font.Face, error) {
	fontBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Get file extension using standard library
	ext := filepath.Ext(path)
	if len(ext) > 0 {
		ext = ext[1:] // Remove the dot
	}

	var fnt *opentype.Font
	if ext == "ttc" {
		// TTC font collection
		var collection *opentype.Collection
		collection, err = opentype.ParseCollection(fontBytes)
		if err != nil {
			return nil, err
		}
		fnt, err = collection.Font(index)
		if err != nil {
			return nil, err
		}
	} else {
		// TTF or other font format
		fnt, err = opentype.Parse(fontBytes)
		if err != nil {
			return nil, err
		}
	}

	return opentype.NewFace(fnt, &opentype.FaceOptions{
		Size:    size,
		DPI:     96,
		Hinting: font.HintingFull,
	})
}

// draw text
func drawText(img *image.RGBA, face font.Face, txt string, rect image.Rectangle, col color.Color, position TextPosition) {
	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(col),
		Face: face,
	}
	txtWidth := d.MeasureString(txt)
	metrics := face.Metrics()
	txtHeight := metrics.Ascent + metrics.Descent

	x := rect.Min.X
	switch position {
	case TextPositionRight:
		x += rect.Dx() - txtWidth.Round()
	case TextPositionCenter:
		x += (rect.Dx() - txtWidth.Round()) / 2
	}
	y := rect.Min.Y + (rect.Dy()-txtHeight.Round())/2 + metrics.Ascent.Round()

	d.Dot = fixed.Point26_6{X: fixed.I(x), Y: fixed.I(y)}
	d.DrawString(txt)
}

// fill rect with background color
func fillRect(img *image.RGBA, r image.Rectangle, col color.Color) {
	draw.Draw(img, r, &image.Uniform{col}, image.Point{}, draw.Src)
}

// measure text width
func measureTextWidth(face font.Face, txt string) int {
	d := &font.Drawer{Face: face}
	return d.MeasureString(txt).Round()
}

// calc column widths
func calcColumnWidths(headers []string, data [][]string, face font.Face, padding int) []int {
	colCount := len(headers)
	for _, row := range data {
		if len(row) > colCount {
			colCount = len(row)
		}
	}
	widths := make([]int, colCount)
	minWidth := 80

	for c := 0; c < colCount; c++ {
		maxW := 0
		if c < len(headers) {
			w := measureTextWidth(face, headers[c])
			if w > maxW {
				maxW = w
			}
		}
		for _, row := range data {
			if c < len(row) {
				w := measureTextWidth(face, row[c])
				if w > maxW {
					maxW = w
				}
			}
		}
		if (maxW + padding*2) > minWidth {
			widths[c] = maxW + padding*2
		} else {
			widths[c] = minWidth
		}
	}
	return widths
}

// render table
func (imgt *ImgTable) Render() *ImgTable {
	padding := imgt.Padding
	borderPadding := imgt.BorderPadding
	colWidths := calcColumnWidths(imgt.header, imgt.data, imgt.FontFace.TextFace, padding)
	cellH := 50
	titleH := 60
	rows := len(imgt.data) + 1

	totalW := 1
	for _, w := range colWidths {
		totalW += w
	}
	totalW += borderPadding * 2
	totalH := rows*cellH + titleH + borderPadding*2 + 1

	imgt.img = image.NewRGBA(image.Rect(0, 0, totalW, totalH))
	fillRect(imgt.img, imgt.img.Bounds(), color.White)

	border := imgt.Color.BorderColor
	titleBg := imgt.Color.TitleBgColor
	headerBg := imgt.Color.HeaderBgColor
	textCol := imgt.Color.TextColor
	headerTextCol := imgt.Color.HeaderTextColor
	titlePosition := imgt.Position.TitlePosition
	textPosition := imgt.Position.TextPosition

	// draw title
	fillRect(imgt.img, image.Rect(borderPadding, borderPadding, totalW-borderPadding, borderPadding+titleH), titleBg)
	drawText(imgt.img, imgt.FontFace.TitleFace, imgt.title, image.Rect(borderPadding, borderPadding, totalW-borderPadding, borderPadding+titleH), headerTextCol, titlePosition)

	// draw header
	yStart := borderPadding + titleH
	x := borderPadding
	for c, w := range colWidths {
		fillRect(imgt.img, image.Rect(x, yStart, x+w, yStart+cellH), headerBg)
		rect := image.Rect(x+padding, yStart+padding, x+w-padding, yStart+cellH-padding)
		if c < len(imgt.header) {
			drawText(imgt.img, imgt.FontFace.HeaderFace, imgt.header[c], rect, headerTextCol, textPosition)
		}
		// lineY1 := yStart - 1
		// for xx := 0; xx < w; xx++ {
		// 	img.Set(x+xx, lineY1, columnBottomLineCol)
		// }

		// lineY2 := yStart + cellH - 1
		// for xx := 0; xx < w; xx++ {
		// 	img.Set(x+xx, lineY2, columnBottomLineCol)
		// }
		// fillRect(img, image.Rect(x, lineY2, totalW-borderPadding-cellH, lineY2), columnBottomLineCol)

		x += w
	}
	// header top border
	fillRect(imgt.img, image.Rect(borderPadding, yStart, totalW-borderPadding, yStart-1), border)
	// header bottom border
	fillRect(imgt.img, image.Rect(borderPadding, borderPadding+titleH+cellH, totalW-borderPadding, borderPadding+titleH+cellH-1), border)

	// draw data
	y := yStart + cellH
	for _, row := range imgt.data {
		x = borderPadding
		for c, w := range colWidths {
			rect := image.Rect(x+padding, y+padding, x+w-padding, y+cellH-padding)
			if c < len(row) {
				drawText(imgt.img, imgt.FontFace.TextFace, row[c], rect, textCol, textPosition)
			}
			x += w
		}
		y += cellH
		// data bottom border
		fillRect(imgt.img, image.Rect(borderPadding, y, totalW-borderPadding, y-1), border)
	}

	// draw border
	if imgt.BorderStyle != BorderStyleNone {
		x = borderPadding
		colWidthsTemp := colWidths
		colWidthsTemp[len(colWidthsTemp)-1] = colWidthsTemp[len(colWidthsTemp)-1] + 1
		colWidthsTemp = append(colWidthsTemp, 2)
		for i, w := range colWidthsTemp {
			// only left and right border
			switch imgt.BorderStyle {
			case BorderStyleNormal:
				if i == 0 || i == len(colWidthsTemp)-1 {
					// data column border
					fillRect(imgt.img, image.Rect(x, yStart-1, x-1, yStart+rows*cellH), border)
				}
			case BorderStyleColumn:
				// all column border
				fillRect(imgt.img, image.Rect(x, yStart-1, x-1, yStart+rows*cellH), border)
			}

			x += w
		}
	}

	return imgt
}

func (imgt *ImgTable) GetImg() *image.RGBA {
	return imgt.img
}

func (imgt *ImgTable) Save(t string) error {
	f, err := os.Create(t)
	if err != nil {
		return err
	}
	defer f.Close()
	err = png.Encode(f, imgt.GetImg())
	if err != nil {
		return err
	}
	return nil
}
