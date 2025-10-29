package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/Kostaaa1/pass/internal"
)

type flags struct {
	copy bool
}

func main() {
	var f flags

	flag.BoolVar(&f.copy, "c", false, "copy to clipboard")
	flag.BoolVar(&f.copy, "copy", false, "copy to clipboard")
	flag.Parse()

	fmt.Println(os.Args)

	if len(os.Args) == 0 {
		// list all
		return
	}

	cmd := os.Args[1]

	switch cmd {
	case "init":
	case "insert":
	case "rm":
	case "generate":
		handleGenPW(os.Args[2])
	case "git":
	default:
	}
}

func handleGenPW(name string) {
	n, _ := strconv.Atoi(name)

	pw, err := internal.GeneratePW(n)
	if err != nil {
		fmt.Println("")
		return
	}

	fmt.Printf("The generated password for %s is:\n%s\n", name, pw)
}
