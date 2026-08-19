package main

import (
	"log"
	"net/http"
)

func main() {
	server := &http.Server{}

	server.Addr = ":8000"

	mux := http.NewServeMux()

	mux.HandleFunc("/", rootHandler)
	server.Handler = mux

	log.Printf("Server is starting at PORT %v", server.Addr)
	log.Fatal(server.ListenAndServe())
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Request Method: %v, Request URL: %v", r.Method, r.URL.Path)
	switch r.Method {
	case http.MethodGet:
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("This is the Root Directory"))
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write([]byte("Method Not Allowed"))
	}
}
