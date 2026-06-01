package main

import (
    "fmt"
    "net/http"

    "goboxd/internal/api"
)

func main() {
    http.HandleFunc("/healthz", api.Healthz)
    http.HandleFunc("/run", api.RunCode)

    fmt.Println("Server running on :8080")
    http.ListenAndServe(":8080", nil)
}
