package main

import (
	"fmt"
	"go-api/cmd/api"
	"log"
	"net/http"
)

func main() {
	message := "Hello, world!"
	fmt.Println(message)

	http.HandleFunc("/hello", api.HelloHandler)
	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
