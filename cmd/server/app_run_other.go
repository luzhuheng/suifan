//go:build !windows

package main

import (
	"log"
	"net/http"
)

func runApp(handler http.Handler, port string, openBrowserOnStartup bool) {
	log.Fatal(http.ListenAndServe(port, handler))
}
