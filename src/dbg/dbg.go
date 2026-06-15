package dbg

import (
	"bytes"
	"log"
)

var (
	buf bytes.Buffer
	logger = log.New(&buf, "nacigo: ", log.Lshortfile)
)

func Print(err error) {
	logger.Print(err)
}
