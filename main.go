package main

import (
	"log"
	"net/http"

	"github.com/sunfmin/codex-web-go-starter/internal/platform/server"
	"github.com/theplant/osenv"
)

var port = osenv.Get("PORT", "The port to serve on", "9010")

func main() {
	mux := server.New()

	log.Printf("Listen on %s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
