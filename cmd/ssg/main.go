package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/mosesprime/sssgo/internal/ssg"
)

func main() {
	dev := flag.Bool("dev", false, "Serve locally on rebuild")
	addr := flag.String("addr", "localhost:8080", "Address for preview")
	root := flag.String("root", ".", "Project root directory")
	minify := flag.Bool("minify", false, "Minify the output")
	flag.Parse()

	opts := ssg.Options{Minify: *minify}

	if *dev {
		if err := ssg.Serve(*root, *addr, opts); err != nil {
			log.Fatal(err)
		}
	}

	site, err := ssg.Build(*root, opts)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Fprintf(os.Stderr, "built %d pages into %s\n", site.Rendered, site.OutDir)
}
