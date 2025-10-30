package main

import (
	"flag"
	"os"
	"strconv"
)

type flags struct {
	copy    bool
	verbose bool
}

func main() {
	var f flags
	flag.BoolVar(&f.verbose, "v", false, "verbose mode")
	flag.BoolVar(&f.verbose, "verbose", false, "verbose mode")
	flag.BoolVar(&f.copy, "c", false, "copy to clipboard")
	flag.BoolVar(&f.copy, "copy", false, "copy to clipboard")
	flag.Parse()

	if len(os.Args) == 0 {
		return
	}

	cmd := os.Args[1]

	switch cmd {
	case "init":
	case "insert":
	case "rm":
	case "generate":
		name := os.Args[2]
		keyLen := os.Args[3]
		len, _ := strconv.Atoi(keyLen)
		v.GeneratePaswordAndUpsert(name, uint32(len))
	case "git":
	default:
	}
}
