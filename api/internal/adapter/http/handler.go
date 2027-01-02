package http

import (
	"context"
	"cost_analysis/internal/adapter/http/middleware"
	"cost_analysis/internal/adapter/pdf"
	"cost_analysis/internal/application"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v5"
)

type handler struct {
	statementProcessor *application.StatementProcessor
}

// TODO: wire logger
func StartWebServer(ctx context.Context) error {
	e := echo.New()
	middleware.LoadMiddleware(e)
	// Inject dependencies
	h := handler{
		statementProcessor: application.NewStatementProcessor(
			pdf.NewExtractor(),
		),
	}
	h.loadRoutes(e)

	// Start the server
	sc := echo.StartConfig{
		Address: "localhost:8080",
	}
	if err := sc.Start(ctx, e); err != nil {
		return fmt.Errorf("failed to start API: %v", err)
	}
	return nil
}

// LoadRoutes registers the http paths & handlers for the API, or will panic
func (h *handler) loadRoutes(e *echo.Echo) {
	e.GET("/health", healthHandler)
	e.POST("/cc-statement", h.creditCardStatementUploadHandler)
}

// creditCardStatementUploadHandler accepts a PDF upload and provides transactions to categorize & save
func (h *handler) creditCardStatementUploadHandler(c *echo.Context) error {
	creditCardStatement, err := h.statementProcessor.ProcessStatement(c)
	// TODO: case match responses to align to error codes
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorMessage{
			Message: "Error processing credit card statement",
		})
	}
	return c.JSON(http.StatusOK, toHttp(&creditCardStatement))
}

func healthHandler(c *echo.Context) error {
	return c.String(http.StatusOK, "Healthy")
}
