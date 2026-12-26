package main

import (
	"flag"
	"log"
)

func main() {
	listenAddr := flag.String("listen", ":8080", "listen address")
	dir := flag.String("dir", ".", "directory for xdb files and auth.txt")
	check := flag.Bool("check", false, "check both xdb files and exit")
	flag.Parse()
	if *check {
		db, err := openDB(*dir)
		if err != nil {
			log.Fatal(err)
		}
		db.Close()
		return
	}
	log.Fatal(listen(*listenAddr, *dir))
}
