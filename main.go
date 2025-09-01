package main

import (
	"math"
)

const (
	dbFile       = "./database"
	blocksBucket = "blocks"
)

const (
	targetBits = 16
	maxNonce   = math.MaxInt64
)

func main() {
	cli := CLI{}
	cli.Run()
}
