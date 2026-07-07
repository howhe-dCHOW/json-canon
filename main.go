package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/howhe-dCHOW/json-canon/canon"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("jcanon", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outPath := fs.String("out", "", "write canonical JSON to this file")
	indent := fs.String("indent", "", "indent string, for example two spaces")
	check := fs.Bool("check", false, "exit 1 when the input is not canonical")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: jcanon [flags] input.json")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}

	path := fs.Arg(0)
	var data []byte
	var err error
	if path == "-" {
		data, err = io.ReadAll(stdin)
	} else {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		fmt.Fprintln(stderr, "jcanon:", err)
		return 2
	}

	canonical, err := canon.Canonicalize(data, canon.Options{Indent: *indent})
	if err != nil {
		fmt.Fprintln(stderr, "jcanon:", err)
		return 2
	}
	canonical = append(canonical, byte(10))

	if *check {
		if !bytes.Equal(bytes.TrimSpace(data), bytes.TrimSpace(canonical)) {
			fmt.Fprintln(stderr, "jcanon: input is not canonical")
			return 1
		}
		return 0
	}

	if *outPath == "" || *outPath == "-" {
		if _, err := stdout.Write(canonical); err != nil {
			fmt.Fprintln(stderr, "jcanon:", err)
			return 2
		}
		return 0
	}
	if err := os.WriteFile(*outPath, canonical, 0o644); err != nil {
		fmt.Fprintln(stderr, "jcanon:", err)
		return 2
	}
	return 0
}
