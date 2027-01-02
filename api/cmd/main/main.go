package main

import (
	"context"
	"cost_analysis/internal/adapter/http"
	"fmt"
)

func main() {
	fmt.Println("Starting app...")
	ctx := context.Background()
	http.StartWebServer(ctx)
}
