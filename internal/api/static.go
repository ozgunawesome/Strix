package api

import (
	"net/http"

	"github.com/eduard256/strix/internal/app"
	"github.com/eduard256/strix/www"
)

func initStatic() {
	root := http.FS(www.Static)
	fileServer := http.FileServer(root)
	directory := app.Env("STRIX_DIRECTORY", "strix")
	HandleFunc(directory, func(w http.ResponseWriter, r *http.Request) {
		fileServer.ServeHTTP(w, r)
	})
}
