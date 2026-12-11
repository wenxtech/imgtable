# imgtable

imgtable is a Go package that allows you to create beautiful image tables from data. It provides a simple and flexible API to generate PNG images of tables with custom styling options.

## Features

- Create PNG images of tables from data arrays
- Customizable table title, headers, and data
- Flexible positioning options for text (left, center, right)
- Customizable fonts, colors, and padding
- Multiple border styles (none, normal, column)
- Support for custom font faces
- Easy-to-use API with method chaining

## Installation

To install imgtable, use `go get`:

```bash
go get github.com/wenxtech/imgtable
```

## Basic Usage

```go
package main

import (
    "github.com/wenxtech/imgtable"
)

func main() {
    // Create ImgTable instance
    imgt, err := imgtable.New()
    if err != nil {
        panic(err)
    }

    // Set table title, header and data
    imgt.Title("Employee Information").
        Header([]string{"Name", "Age", "Department", "Position"}).
        Data([][]string{
            {"Zhang San", "30", "Technical Department", "Senior Engineer"},
            {"Li Si", "28", "Marketing Department", "Product Manager"},
            {"Wang Wu", "35", "Finance Department", "Financial Director"},
            {"Zhao Liu", "26", "Human Resources Department", "Recruitment Specialist"},
        })

    // Render table
    imgt.Render()

    // Save to file
    err = imgt.Save("employee_table.png")
    if err != nil {
        panic(err)
    }
}
```

## Customization

### Text Positioning

You can customize the alignment of text in the table:

```go
opt := &imgtable.Opt{
    Position: imgtable.Position{
        TitlePosition: imgtable.TextPositionLeft,
        TextPosition:  imgtable.TextPositionCenter,
    },
}

imgt, err := imgtable.New(opt)
```

### Padding and Border Style

```go
opt := &imgtable.Opt{
    Padding:       30,       // Internal cell padding
    BorderPadding: 20,       // Padding around the table
    BorderStyle:   imgtable.BorderStyleColumn, // Show all column borders
}

imgt, err := imgtable.New(opt)
```

### Custom Fonts

```go
// Load custom font face
fontFace, err := imgtable.LoadFont("/path/to/font.ttf", 18, 0)
if err != nil {
    panic(err)
}

opt := &imgtable.Opt{
    FontFace: imgtable.FontFace{
        TitleFace:  fontFace,
        HeaderFace: fontFace,
        TextFace:   fontFace,
    },
}

imgt, err := imgtable.New(opt)
```

### Custom Colors

```go
import (
    "image/color"
    "github.com/yourusername/imgtable"
)

opt := &imgtable.Opt{
    Color: imgtable.Color{
        BorderColor:     color.RGBA{0, 0, 0, 255},
        TitleBgColor:    color.RGBA{240, 240, 240, 255},
        HeaderBgColor:   color.RGBA{200, 200, 200, 255},
        TextColor:       color.RGBA{50, 50, 50, 255},
        HeaderTextColor: color.RGBA{0, 0, 0, 255},
        BgColor:         color.RGBA{255, 255, 255, 255},
    },
}

imgt, err := imgtable.New(opt)
```

## API Reference

### ImgTable

#### New(opts ...*Opt) (*ImgTable, error)

Creates a new ImgTable instance with optional configuration.

#### Title(t string) \*ImgTable

Sets the table title.

#### Header(h []string) \*ImgTable

Sets the table header row.

#### Data(d [][]string) \*ImgTable

Sets the table data rows.

#### Render() \*ImgTable

Renders the table into an image.

#### GetImg() \*image.RGBA

Returns the rendered table image.

#### Save(t string) error

Saves the rendered table to a file.

### Opt

#### Position

- `TitlePosition`: Alignment of the table title (left, center, right)
- `TextPosition`: Alignment of text in cells (left, center, right)

#### FontFace

- `TitleFace`: Font face for the title
- `HeaderFace`: Font face for the header
- `TextFace`: Font face for data cells

#### Color

- `BorderColor`: Color of table borders
- `TitleBgColor`: Background color of the title area
- `HeaderBgColor`: Background color of the header
- `TextColor`: Color of data text
- `HeaderTextColor`: Color of header text
- `BgColor`: Background color of the entire table

#### Padding and Border

- `Padding`: Internal padding for cells
- `BorderPadding`: Padding around the entire table
- `BorderStyle`: Style of borders (none, normal, column)

### Helper Functions

#### LoadFont(path string, size float64, index int) (font.Face, error)

Loads a font from file, supporting both TTF and TTC formats.

#### SetDefaultFontFacePath(path string)

Sets the default font path used by the package.

## Examples

### Basic Example

```go
imgt, err := imgtable.New()
imgt.Title("Simple Table").
    Header([]string{"Column 1", "Column 2", "Column 3"}).
    Data([][]string{
        {"Data 1", "Data 2", "Data 3"},
        {"Data 4", "Data 5", "Data 6"},
    }).
    Render().
    Save("simple_table.png")
```

### Custom Styling Example

```go
opt := &imgtable.Opt{
    Position: imgtable.Position{
        TitlePosition: imgtable.TextPositionLeft,
        TextPosition:  imgtable.TextPositionCenter,
    },
    Padding:       30,
    BorderPadding: 20,
    BorderStyle:   imgtable.BorderStyleColumn,
}

imgt, err := imgtable.New(opt)
imgt.Title("Styled Table").
    Header([]string{"Product", "Sales", "Profit"}).
    Data([][]string{
        {"Product A", "$1000", "$200"},
        {"Product B", "$1500", "$300"},
        {"Product C", "$2000", "$400"},
    }).
    Render().
    Save("styled_table.png")
```

## License

MIT
