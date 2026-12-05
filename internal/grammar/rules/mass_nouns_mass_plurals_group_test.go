package rules

import (
	"github.com/Ryoku-dev/rashin/internal/grammar/dict"
	"github.com/Ryoku-dev/rashin/internal/grammar/linttest"
	"testing"
)

func TestMassNounsMassPlurals_FixKindOfAdvices(t *testing.T) {
	linttest.AssertSuggestionResult(t, "IMO these kind of advices never matters.", NewCurated(dict.Curated(), dict.American), "IMO these kind of advice never matters.")
}
