package main

import (
	"fmt"
	"net/http"

	"taskmanager/routes"
)

func main() {
	routes.RegisterRoutes()

	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
