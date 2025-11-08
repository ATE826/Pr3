package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	resp, err := http.Get("http://service1:8081")
	if err != nil {
		http.Error(w, "Error contacting Service 1", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	fmt.Fprintf(w, "Service 2 received: %s", string(body))
}

func main() {
	http.HandleFunc("/", handler)
	log.Println("Service 2 is running on port 8082")
	log.Fatal(http.ListenAndServe(":8082", nil))
}
