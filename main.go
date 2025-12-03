package main

import (
	"io"
	"log"

	"github.com/Kostaaa1/pass/cmd"
)

func setupLogger(quiet bool) {
	if quiet {
		log.SetOutput(io.Discard)
	} else {
		// disable log flags
		log.SetFlags(log.Flags() &^ log.Ldate)
		log.SetFlags(log.Flags() &^ log.Ltime)
		// log.SetPrefix()
	}
}

func main() {
	flags := cmd.Execute()
	setupLogger(flags.Quiet)
}
