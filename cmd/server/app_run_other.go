//go:build !windows

package main

import (
	"log"
	"net/http"
)

func runApp(handler http.Handler, port string) {
	log.Fatal(http.ListenAndServe(port, handler))
}
