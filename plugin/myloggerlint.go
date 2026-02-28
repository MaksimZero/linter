package main

import (
	"github.com/MaksimZero/linter"
	"golang.org/x/tools/go/analysis"
)

func New(conf any) ([]*analysis.Analyzer, error) {
	a := myloggerlint.Analyzer()
	return []*analysis.Analyzer{a}, nil
}