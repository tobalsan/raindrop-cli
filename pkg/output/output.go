package output

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
)

type TableData struct {
	Headers []string
	Rows    [][]string
}

func JSON(data interface{}) {
	jsonData, _ := json.MarshalIndent(data, "", "  ")
	fmt.Println(string(jsonData))
}

func Error(message string, plaintext, jsonOut bool) {
	if jsonOut {
		JSON(map[string]interface{}{"error": message})
	} else if plaintext {
		fmt.Fprintf(os.Stderr, "Error: %s\n", message)
	} else {
		red := color.New(color.FgRed).SprintFunc()
		fmt.Fprintf(os.Stderr, "%s %s\n", red("❌"), message)
	}
}

func Success(message string, plaintext, jsonOut bool) {
	if jsonOut {
		JSON(map[string]interface{}{
			"status":  "success",
			"message": message,
		})
	} else if plaintext {
		fmt.Println(message)
	} else {
		green := color.New(color.FgGreen).SprintFunc()
		fmt.Printf("%s %s\n", green("✅"), message)
	}
}

func Info(message string, plaintext, jsonOut bool) {
	if jsonOut {
		JSON(map[string]interface{}{"info": message})
	} else if plaintext {
		fmt.Println(message)
	} else {
		blue := color.New(color.FgBlue).SprintFunc()
		fmt.Printf("%s %s\n", blue("ℹ️"), message)
	}
}

func Table(data TableData, plaintext, jsonOut bool) {
	if jsonOut {
		// Convert to array of maps
		var rows []map[string]interface{}
		for _, row := range data.Rows {
			rowMap := make(map[string]interface{})
			for i, header := range data.Headers {
				if i < len(row) {
					rowMap[strings.ToLower(header)] = row[i]
				}
			}
			rows = append(rows, rowMap)
		}
		JSON(rows)
	} else if plaintext {
		// Tab-separated output
		fmt.Println(strings.Join(data.Headers, "\t"))
		for _, row := range data.Rows {
			fmt.Println(strings.Join(row, "\t"))
		}
	} else {
		// Rich table output
		table := tablewriter.NewWriter(os.Stdout)
		table.SetAutoWrapText(false)
		table.SetAutoFormatHeaders(true)
		table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
		table.SetAlignment(tablewriter.ALIGN_LEFT)
		table.SetCenterSeparator("")
		table.SetColumnSeparator("")
		table.SetRowSeparator("")
		table.SetHeaderLine(false)
		table.SetBorder(false)
		table.SetTablePadding("   ")
		table.SetNoWhiteSpace(true)

		// Cyan bold headers
		cyan := color.New(color.FgCyan, color.Bold).SprintFunc()
		cyanHeaders := make([]string, len(data.Headers))
		for i, h := range data.Headers {
			cyanHeaders[i] = cyan(h)
		}
		table.SetHeader(cyanHeaders)

		for _, row := range data.Rows {
			table.Append(row)
		}
		table.Render()
	}
}
