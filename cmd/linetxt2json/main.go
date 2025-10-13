package main

import (
	"encoding/json"
	"os"

	"github.com/bizenn/linetxt"
)

func main() {
	linetxt, err := linetxt.Parse(os.Stdin)
	if err != nil {
		panic(err)
	}

	enc := json.NewEncoder(os.Stdout)
	if err := enc.Encode(linetxt); err != nil {
		panic(err)
	}
}
