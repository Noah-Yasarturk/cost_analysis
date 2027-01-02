package internal

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

type ErrorResponse struct {
	Message string `json:"message"`
}

func healthHandler(c *echo.Context) error {
	return c.String(http.StatusOK, "Healthy")
}

func creditCardStatementUploadHandler(c *echo.Context) error {
	return c.JSON(http.StatusInternalServerError, ErrorResponse{
		Message: "Failed to process credit card statement",
	})
}

func LoadMiddleware(e *echo.Echo) {
	e.Use(
		middleware.CORSWithConfig(
			middleware.CORSConfig{
				AllowOrigins: []string{"http://localhost:3000"},
				AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
			},
		),
	)
}

// LoadRoutes registers the http paths & handlers for the API, or will panic
func LoadRoutes(e *echo.Echo) {

	e.GET("/health", healthHandler)

	e.POST("/cc-statement", creditCardStatementUploadHandler)

}
