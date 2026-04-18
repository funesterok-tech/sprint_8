package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"sync/atomic"
)

var (
	reqCount uint64
	memPool  [][]byte
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddUint64(&reqCount, 1)
		memPool = append(memPool, make([]byte, 32*1024))
		pod := os.Getenv("POD_NAME")
		if pod == "" {
			pod = "unknown"
		}
		fmt.Fprintln(w, pod)
	})
	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		fmt.Fprintf(w, "# HELP http_requests_total Total HTTP requests to /\n")
		fmt.Fprintf(w, "# TYPE http_requests_total counter\n")
		fmt.Fprintf(w, "http_requests_total %d\n", atomic.LoadUint64(&reqCount))
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}
