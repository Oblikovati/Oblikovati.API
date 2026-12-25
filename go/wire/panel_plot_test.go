// SPDX-License-Identifier: Apache-2.0

package wire

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPlotSeriesKeysTravelWithTheirPoints(t *testing.T) {
	series := PlotSeriesSpec{ID: "designs", X: []float64{1, 2}, Y: []float64{3, 4}, Keys: []string{"d1", "d2"}}
	raw, err := json.Marshal(series)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"id":"designs","x":[1,2],"y":[3,4],"keys":["d1","d2"]}`
	if string(raw) != want {
		t.Errorf("series = %s, want %s", raw, want)
	}
}

func TestPlotSeriesWithoutKeysKeepsItsEarlierJSON(t *testing.T) {
	raw, err := json.Marshal(PlotSeriesSpec{ID: "r", X: []float64{1}, Y: []float64{2}})
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"id":"r","x":[1],"y":[2]}` {
		t.Errorf("series = %s, want no keys field", raw)
	}
}

func TestPlotSeriesValidateAcceptsNoKeysOrOneForEachPoint(t *testing.T) {
	for _, keys := range [][]string{nil, {}, {"a", "b"}, {"a", ""}} {
		series := PlotSeriesSpec{ID: "s", X: []float64{1, 2}, Y: []float64{3, 4}, Keys: keys}
		if err := series.Validate(); err != nil {
			t.Errorf("keys %q: %v", keys, err)
		}
	}
}

func TestPlotSeriesValidateRefusesADifferentNumberOfKeys(t *testing.T) {
	for _, keys := range [][]string{{"a"}, {"a", "b", "c"}} {
		series := PlotSeriesSpec{ID: "designs", X: []float64{1, 2}, Y: []float64{3, 4}, Keys: keys}
		err := series.Validate()
		if err == nil {
			t.Fatalf("keys %q: expected a refusal for 2 points", keys)
		}
		if !strings.Contains(err.Error(), `"designs"`) || !strings.Contains(err.Error(), "2 points") {
			t.Errorf("error = %q, want the series and its number of points", err)
		}
	}
}
