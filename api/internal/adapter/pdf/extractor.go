package pdf

import (
	"context"
	"cost_analysis/internal/domain"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
)

type Extractor struct {
	// TODO: wire logger
}

func NewExtractor() Extractor {
	// TODO: wire logger
	return Extractor{}
}

func (e Extractor) ExtractStatement(ctx context.Context, file *multipart.FileHeader) (domain.CreditCardStatement, error) {
	// TODO: wire logger
	stmtBytes, err := e.readStatement(*file)
	if err != nil {
		return domain.CreditCardStatement{}, fmt.Errorf("could not read statement: %v", err)
	}

	// Translate to domain object
	fmt.Print(stmtBytes)
	return domain.CreditCardStatement{}, nil
}

func (e Extractor) readStatement(file multipart.FileHeader) ([]byte, error) {
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("could not open statement file: %v", err)
	}
	defer src.Close()

	// Validate that the file is actually a PDF using its magic bytes
	buffer := make([]byte, 512)
	if _, err := src.Read(buffer); err != nil {
		return nil, fmt.Errorf("could not read statement file buffer: %v", err)
	}
	if http.DetectContentType(buffer) != "application/pdf" {
		return nil, fmt.Errorf("uploaded file must be a valid PDF: %v", err)
	}
	// Reset the read pointer back to the start of the file after sniffing headers
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("failed to reset read pointer: %v", err)
	}

	pdfBytes, err := io.ReadAll(src)
	if err != nil {
		return nil, fmt.Errorf("failed to read file bytes: %v", err)
	}
	return pdfBytes, nil
}
