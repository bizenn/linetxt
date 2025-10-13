# linetxt

Parse a LINE.txt exported from LINE as text.  A module and a cli that output as JSON.

## Installation

```bash
go install github.com/bizenn/linetxt/cmd/linetxt2json
```

## Usage

### module

```go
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
```

### CLI

Default output is pretty printed.

#### from STDIN to STDOUT

```bash
linetxt2json < LINE.txt >LINE.json
```

#### from files to STDOUT

```bash
linetxt2json LINE1.txt LINE2.txt >LINES.json
```

### from files and STDIN to STDOUT

```bash
linetxt2json LINE1.txt - LINE3.txt < LINE2.txt >LINES.json
```

#### compact output

```bash
linetxt2json -c LINE.txt >LINE.json
```

#### specify output file

```bash
linetxt2json -o LINE.json LINE.txt
```
