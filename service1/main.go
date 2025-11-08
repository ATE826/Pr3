package main

import (
	"fmt"
	"log"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello from Service 1!")
}

func main() {
	http.HandleFunc("/", handler)
	log.Println("Service 1 is running on port 8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
