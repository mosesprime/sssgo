package main

import (
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/mosesprime/sssgo/internal/minify"
)

type job struct {
	src string
	rel string
}

func main() {
	out := flag.String("o", "", "Output directory (default: stdout for single files)")
	inPlace := flag.Bool("w", false, "Overwrite input files in place")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: minify [-o outdir] [-w] <file|dir>...")
		os.Exit(2)
	}

	var jobs []job
	for _, arg := range args {
		info, err := os.Stat(arg)
		if err != nil {
			log.Fatal(err)
		}
		if info.IsDir() {
			err := filepath.WalkDir(arg, func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() || !minify.Supported(path) {
					return nil
				}
				rel, err := filepath.Rel(arg, path)
				if err != nil {
					return err
				}
				jobs = append(jobs, job{src: path, rel: rel})
				return nil
			})
			if err != nil {
				log.Fatal(err)
			}
		} else {
			jobs = append(jobs, job{src: arg, rel: filepath.Base(arg)})
		}
	}
	if len(jobs) == 0 {
		log.Fatal("no supported files found")
	}
	mini := minify.New()
	// Single file minified to stdout
	if len(jobs) == 1 && *out == "" && !*inPlace {
		data, err := os.ReadFile(jobs[0].src)
		if err != nil {
			log.Fatal(err)
		}
		mediaType := minify.MediaExtType(jobs[0].src)
		res := mini.MinifyBytes(mediaType, data)
		if _, err := os.Stdout.Write(res); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *out == "" && !*inPlace {
		log.Fatal("missing output directory `-o` or inplace `-w`")
	}

	for _, job := range jobs {
		data, err := os.ReadFile(job.src)
		if err != nil {
			log.Fatal(err)
		}
		mediaType := minify.MediaExtType(job.src)
		res := mini.MinifyBytes(mediaType, data)
		target := job.src
		if *out != "" && !*inPlace {
			target = filepath.Join(*out, job.rel)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(target, res, 0o644); err != nil {
			log.Fatal(err)
		}
	}
}
