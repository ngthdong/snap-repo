package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"snap-repo/internal/handler"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" 
	}

	addr := ":" + port

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("./static")))
	mux.HandleFunc("/download", handler.DownloadHandler)

	fmt.Printf("SnapRepo is listening on http://localhost:%s\n", port)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
