package main

import (
	"context"
	"cost_analysis/internal"
	"fmt"

	"github.com/labstack/echo/v5"
)

func main() {
	fmt.Println("Serving app...")
	e := echo.New()

	internal.LoadMiddleware(e)
	internal.LoadRoutes(e)

	// Serve API
	sc := echo.StartConfig{Address: "localhost:8080"}
	if err := sc.Start(context.Background(), e); err != nil {
		fmt.Printf("failed to start API: %v", err)
	}
}
