package main

import (
	"github.com/tanuki-er/testBackGoLinter/lowerCase"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(lowerCase.Analyzer)

}
