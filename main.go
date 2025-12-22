package main

import (
	"log"
	"net/http"

	"ticket-system/helper"
	"ticket-system/routers"
)

func main() {
	dsn := "postgres://postgres:Dinesh@localhost:5432/compliant?sslmode=disable"

	helper.Connect(dsn)

	r := routers.SetupRouter()

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
