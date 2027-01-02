package application

import (
	"context"
	"cost_analysis/internal/domain"
	"mime/multipart"
)

type StatementExtractor interface {
	ExtractStatement(ctx context.Context, file *multipart.FileHeader) (domain.CreditCardStatement, error)
}
