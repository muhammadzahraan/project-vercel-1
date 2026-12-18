package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Halo dari Go By MuhammadZahraan di Vercel kalian bisa coba!")
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Println("Server berjalan di port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}