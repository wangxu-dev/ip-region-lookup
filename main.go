package main

import (
	"flag"
	"log"
)

func main() {
	listenAddr := flag.String("listen", ":8080", "listen address")
	dir := flag.String("dir", ".", "directory for xdb files and auth.txt")
	flag.Parse()
	log.Fatal(listen(*listenAddr, *dir))
}
