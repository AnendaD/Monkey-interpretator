package main

import "net/http"

func main() {
	fs := http.FileServer(http.Dir("."))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "script-src 'unsafe-eval' 'self' 'unsafe-inline'")
		fs.ServeHTTP(w, r)
	})

	http.ListenAndServe(":8082", nil)
}
