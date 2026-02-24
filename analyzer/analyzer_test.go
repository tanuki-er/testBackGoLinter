package analyzer_test

import (
	"testing"

	"github.com/tanuki-er/testBackGoLinter/analyzer"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), analyzer.Analyzer, "example")
}
