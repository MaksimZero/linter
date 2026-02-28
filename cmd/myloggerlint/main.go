package main

import (
	myloggerlint "github.com/MaksimZero/linter"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(myloggerlint.Analyzer())
}
