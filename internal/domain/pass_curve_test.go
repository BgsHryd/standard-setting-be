package domain

import (
	"reflect"
	"testing"
)

func TestPassCurveMatchesInclusiveCutoffLookup(t *testing.T) {
	conversion := &PassConversion{Percentages: map[string]map[string]float64{
		"MAT": {"62": 68, "0": 100, "100": 0},
		"IPA": {"62": 25},
	}}
	want := []PassCurvePoint{{0, 0}, {62, 32}, {100, 100}}
	if actual := conversion.CumulativeBelow("mat"); !reflect.DeepEqual(actual, want) {
		t.Fatalf("wrong cumulative points: %v", actual)
	}
	raw := 61.6
	percent, cutoff := conversion.ProjectedPassResult("MAT", &ItemResult{PanelistCount: 2}, &raw, 100)
	if percent == nil || cutoff == nil || *percent != 68 || *cutoff != 62 {
		t.Fatalf("wrong cutoff point: %v %v", percent, cutoff)
	}
}
