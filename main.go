package main

import (
	"fmt"
	"log"
	"net/http"
)

// ProjectName will be replaced by gonew with your module path/project name
const ProjectName = "{{.ModulePath}}"

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello from %s 👋\n", ProjectName)
}

func main() {
	http.HandleFunc("/", handler)
	log.Println("Listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
