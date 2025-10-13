package main

import (
	"encoding/json"
	"flag"
	"io"
	"os"
	"path/filepath"

	"github.com/bizenn/linetxt"
)

const (
	STDIN  = "-"
	STDOUT = "-"
)

var (
	FlagCompact bool
	FlagOutput  string
)

func main() {
	flag.BoolVar(&FlagCompact, "c", false, "compact output")
	flag.StringVar(&FlagOutput, "o", "-", "output file")
	flag.Parse()

	var files []string
	for _, f := range flag.Args() {
		files = append(files, filepath.Clean(f))
	}
	if FlagOutput != STDOUT {
		for _, f := range files {
			if f == FlagOutput {
				panic("output file must be different from input files")
			}
		}
	}

	var w io.Writer
	if FlagOutput == STDOUT {
		w = os.Stdout
	} else {
		out, err := os.OpenFile(FlagOutput, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
		if err != nil {
			panic(err)
		}
		defer func() { _ = out.Close() }()
		w = out
	}

	enc := json.NewEncoder(w)
	if !FlagCompact {
		enc.SetIndent("", "  ")
	}
	if len(files) == 0 {
		files = []string{STDIN}
	}

	for _, file := range files {
		if err := convertToJSON(file, enc); err != nil {
			panic(err)
		}
	}
}

func convertToJSON(file string, enc *json.Encoder) error {
	var err error
	var r io.Reader
	if file == STDIN {
		r = os.Stdin
	} else {
		in, err := os.Open(file)
		if err != nil {
			return err
		}
		defer func() { _ = in.Close() }()
		r = in
	}
	linetxt, err := linetxt.Parse(r)
	if err != nil {
		return err
	}
	if err := enc.Encode(linetxt); err != nil {
		return err
	}
	return nil
}
