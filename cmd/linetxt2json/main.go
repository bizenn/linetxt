package main

import (
	"encoding/json"
	"flag"
	"os"

	"github.com/bizenn/linetxt"
)

var (
	FlagCompact bool
)

func main() {
	flag.BoolVar(&FlagCompact, "c", false, "compact output")
	flag.Parse()

	linetxt, err := linetxt.Parse(os.Stdin)
	if err != nil {
		panic(err)
	}

	enc := json.NewEncoder(os.Stdout)
	if !FlagCompact {
		enc.SetIndent("", "  ")
	}
	if err := enc.Encode(linetxt); err != nil {
		panic(err)
	}
}
