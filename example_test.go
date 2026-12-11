package imgtable

// ExampleNew demonstrates how to create a simple image table
func ExampleNew() {
	// Create ImgTable instance
	imgt, err := New()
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

// ExampleNew_withCustomOptions demonstrates how to create an image table with custom options
func ExampleNew_withCustomOptions() {
	// Create custom options
	opt := &Opt{
		Position: Position{
			TitlePosition: TextPositionLeft,
			TextPosition:  TextPositionCenter,
		},
		Padding:       30,
		BorderPadding: 20,
	}

	// Create ImgTable instance with custom options
	imgt, err := New(opt)
	if err != nil {
		panic(err)
	}

	// Set table content
	imgt.Title("Sales Data Report").
		Header([]string{"Product Name", "Sales Amount", "Sales Volume", "Gross Margin"}).
		Data([][]string{
			{"Product A", "120000", "500", "35%"},
			{"Product B", "98000", "350", "28%"},
			{"Product C", "156000", "700", "42%"},
		})

	// Render and save
	imgt.Render()
	err = imgt.Save("sales_report.png")
	if err != nil {
		panic(err)
	}
}
