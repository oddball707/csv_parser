package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/oddball707/csv_parser/router"
	"github.com/oddball707/csv_parser/service"
)

func main() {

	srv := service.NewClaimService()
	serve(srv)
}

func serve(srv *service.Service) {
	hnd := router.NewHandler(srv)
	router := hnd.NewRouter()

	http.Handle("/", router)
	port := getEnv("PORT", "8080")

	fmt.Println("Starting server...")
	err := http.ListenAndServe(":"+port, router)
	if err != nil {
		// cannot panic, because this probably is an intentional close
		log.Printf("Httpserver: ListenAndServe() error: %s", err)
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
