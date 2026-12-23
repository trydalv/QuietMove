package main

import (
	"chessgif/analysis"
	"chessgif/internal/stockfish"
	"log"
)

func main() {
	if err := stockfish.Install(analysis.DefaultEnginePath()); err != nil {
		log.Fatal(err)
	}
}
