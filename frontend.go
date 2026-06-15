package main

import (
	"io"
	"log"
	"net/http"
)

const backendURL = "http://localhost:8081/api/data"

func proxyHandler(w http.ResponseWriter, r *http.Request) {
	resp, err := http.Get(backendURL)
	if err != nil {
		http.Error(w, "Backend unreachable", http.StatusServiceUnavailable)
		log.Printf("Error calling backend: %v", err)
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)

	if _, err := io.Copy(w, resp.Body); err != nil {
		log.Printf("Error copying response body: %v", err)
	}
}

func main() {
	http.HandleFunc("/", proxyHandler)
	log.Println("Frontend starting on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
