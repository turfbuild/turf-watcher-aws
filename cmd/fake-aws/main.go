// Command fake-aws serves package fakeaws over HTTP, for the kind test. It is
// never published.
package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/turfbuild/turf-watcher-aws/internal/fakeaws"
)

func main() {
	addr := flag.String("address", ":8091", "listen address")
	flag.Parse()
	s := &http.Server{Addr: *addr, Handler: fakeaws.New().Handler(), ReadHeaderTimeout: 10 * time.Second}
	fmt.Fprintln(os.Stderr, "fake-aws: serving", *addr)
	fmt.Fprintln(os.Stderr, "fake-aws:", s.ListenAndServe())
	os.Exit(1)
}
