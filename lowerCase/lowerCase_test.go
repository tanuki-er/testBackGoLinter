package lowerCase

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	testdata := analysistest.TestData() // автоматически ищет testdata/src
	analysistest.Run(t, testdata, Analyzer, "example")
}
