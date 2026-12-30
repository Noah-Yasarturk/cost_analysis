package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v5"
)

func main() {
	fmt.Println("Serving app...")
	e := echo.New()

	// Run extraction
	// err := internal.ExtractAllStatements()
	// if err != nil {
	// 	fmt.Printf("App errored: %v", err)
	// } else {
	// 	fmt.Println("App exited gracefully.")
	// }

	// Serve API
	e.GET("/health", func(c *echo.Context) error {
		return c.String(http.StatusOK, "Healthy")
	})

	sc := echo.StartConfig{Address: "localhost:8080"}
	if err := sc.Start(context.Background(), e); err != nil {
		fmt.Printf("failed to start API: %v", err)
	}
}
