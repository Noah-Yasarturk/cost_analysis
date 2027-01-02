package application

import (
	"cost_analysis/internal/domain"
	"fmt"

	"github.com/labstack/echo/v5"
)

type StatementProcessor struct {
	extractor StatementExtractor
}

func NewStatementProcessor(e StatementExtractor) *StatementProcessor {
	return &StatementProcessor{
		extractor: e,
	}
}

func (p *StatementProcessor) ProcessStatement(c *echo.Context) (domain.CreditCardStatement, error) {
	file, err := c.FormFile("statement")
	if err != nil {
		return domain.CreditCardStatement{}, fmt.Errorf("PDF statement required: %v", err)
	}
	creditCardStatement, err := p.extractor.ExtractStatement(c.Request().Context(), file)
	if err != nil {
		return domain.CreditCardStatement{}, fmt.Errorf("failed to extract statement: %v", err)
	}
	return creditCardStatement, nil
}

// const DATA_DIR = "./../_data"

// func ExtractAllStatements() error {
// 	fmt.Println("Extracting all contents in " + DATA_DIR)
// 	dirContents, err := os.ReadDir(DATA_DIR)
// 	if err != nil {
// 		return fmt.Errorf("could not extract all statements: %v", err)
// 	}
// 	for i, dirEntry := range dirContents {
// 		fmt.Printf("Reading file %v: %v\n", i, dirEntry.Name())
// 		fullPath := filepath.Join(DATA_DIR, dirEntry.Name())
// 		pdfTxt, err := GetPdfText(fullPath)
// 		if err != nil {
// 			return fmt.Errorf("failed to extract file %v: %v", dirEntry.Name(), err)
// 		}
// 		fmt.Println("Contents:")
// 		fmt.Print(pdfTxt + "\n")
// 		fmt.Println("-------- NEXT FILE -----------")
// 	}
// 	return nil
// }

// func GetPdfText(filename string) (string, error) {
// 	txt := ""
// 	doc, err := gxpdf.Open(filename)
// 	if err != nil {
// 		return "", fmt.Errorf("could not open file to get pdf text: %v", err)
// 	}
// 	// Iterate all pages
// 	for _, page := range doc.Pages() {
// 		txt += page.ExtractText()
// 	}
// 	defer doc.Close()
// 	return txt, nil
// }
