package main

import "net/http"

func (app *application) homeHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./templates/hello_templ.go")
}
