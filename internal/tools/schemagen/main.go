// Command schemagen writes the JSON schemas of witr's --json output to
// docs/schema/1 (see internal/schema). Run it from the root of the
// repository, with "make schema".
//
// With -since it writes nothing, and fails when the schemas break what a
// release printed, whose files are in the folder given.
package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"

	"github.com/pranshuparmar/witr/internal/schema"
)

func main() {
	log.SetFlags(0)
	since := flag.String("since", "", "compare with the release in this folder")
	flag.Parse()
	if *since != "" {
		if err := schema.Since(".", *since); err != nil {
			log.Fatal(err)
		}
		return
	}
	files, err := schema.Generate(".")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(schema.Dir, 0o755); err != nil {
		log.Fatal(err)
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(schema.Dir, name), data, 0o644); err != nil {
			log.Fatal(err)
		}
	}
}
