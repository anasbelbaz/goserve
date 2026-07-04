// goserve is a zero-config static file HTTP server.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"
)

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func main() {
	addr := flag.String("addr", ":8080", "address to listen on")
	dir := flag.String("dir", ".", "directory to serve")
	flag.Parse()

	handler := logging(http.FileServer(http.Dir(*dir)))
	fmt.Printf("goserve: serving %s on http://localhost%s\n", *dir, *addr)
	if err := http.ListenAndServe(*addr, handler); err != nil {
		log.Fatal("goserve: ", err)
	}
}
