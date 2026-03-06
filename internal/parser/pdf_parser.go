package parser

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/ledongthuc/pdf"
)

func ExtractTextFromPdf(filepath string) (string, error) {
	// open the file
	f, r, err := pdf.Open(filepath)
	if err != nil {
		return "", fmt.Errorf("failed to open PDF: %w", err)
	}
	defer f.Close()

	var buf bytes.Buffer

	//loop through every page
	totalPages := r.NumPage()
	for i := 1; i <= totalPages; i++ {
		page := r.Page(i)
		if page.V.IsNull() {
			continue
		}
		// extract plain text from this page
		text, err := page.GetPlainText(nil)
		if err != nil {
			continue
		}

		buf.WriteString(text)
		buf.WriteString("\n")
	}
	return cleanText(buf.String()), nil
}

// cleanText removes excessive blank lines and spaces
func cleanText(text string) string {
	lines := strings.Split(text, "\n")
	var result []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			result = append(result, line)
		} else if len(result) > 0 && result[len(result)-1] != "" {
			result = append(result, "")
		}
	}
	return strings.Join(result, "\n")
}
