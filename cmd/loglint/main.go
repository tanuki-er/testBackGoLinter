package main

import (
	"github.com/tanuki-er/testBackGoLinter/analyzer"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)

}
