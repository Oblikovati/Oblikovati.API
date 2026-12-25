// SPDX-License-Identifier: Apache-2.0

package client

import (
	"encoding/json"
	"testing"

	"oblikovati.org/api/wire"
)

// drawingRequest is one typed call with the exact method and JSON that the host must receive.
type drawingRequest struct {
	name, method, request string
	call                  func(c *Client) error
}

func checkDrawingRequests(t *testing.T, requests []drawingRequest) {
	t.Helper()
	for _, tc := range requests {
		t.Run(tc.name, func(t *testing.T) {
			ft := &fakeTransport{reply: []byte(`{}`)}
			if err := tc.call(New(ft)); err != nil {
				t.Fatal(err)
			}
			if ft.gotMethod != tc.method || string(ft.gotReq) != tc.request {
				t.Errorf("sent %s %s, want %s %s", ft.gotMethod, ft.gotReq, tc.method, tc.request)
			}
		})
	}
}

func TestSheetCopyPasteAndEditRequests(t *testing.T) {
	name, size, width := "Details", "custom", 500.0
	checkDrawingRequests(t, []drawingRequest{
		{"copy active", "drawing.copySheet", `{}`, func(c *Client) error {
			_, err := c.Drawing().CopySheet(wire.CopySheetArgs{})
			return err
		}},
		{"copy named", "drawing.copySheet", `{"sheet":"Sheet:1"}`, func(c *Client) error {
			_, err := c.Drawing().CopySheet(wire.CopySheetArgs{Sheet: "Sheet:1"})
			return err
		}},
		{"paste", "drawing.pasteSheet", `{}`, func(c *Client) error {
			_, err := c.Drawing().PasteSheet()
			return err
		}},
		{"rename only", "drawing.editSheet", `{"sheet":"Sheet:1","name":"Details"}`, func(c *Client) error {
			_, err := c.Drawing().EditSheet(wire.EditSheetArgs{Sheet: "Sheet:1", Name: &name})
			return err
		}},
		{"resize only", "drawing.editSheet", `{"size":"custom","widthMm":500}`, func(c *Client) error {
			_, err := c.Drawing().EditSheet(wire.EditSheetArgs{Size: &size, WidthMM: &width})
			return err
		}},
	})
}

func TestViewBreakAndSteppedSectionRequests(t *testing.T) {
	steps := [][2]float64{{0, 10}, {20, 10}, {20, 30}, {40, 30}}
	checkDrawingRequests(t, []drawingRequest{
		{"delete break", "drawingViews.deleteBreak", `{"view":"VIEW1","break":"Break1"}`, func(c *Client) error {
			_, err := c.DrawingViews().DeleteBreak(wire.DeleteViewBreakArgs{View: "VIEW1", Break: "Break1"})
			return err
		}},
		{"stepped section", "drawingViews.addSection",
			`{"parentView":"VIEW1","x1":0,"y1":0,"x2":0,"y2":0,"points":[[0,10],[20,10],[20,30],[40,30]]}`,
			func(c *Client) error {
				_, err := c.DrawingViews().AddSection(wire.AddSectionViewArgs{ParentView: "VIEW1", Points: steps})
				return err
			}},
		{"straight section", "drawingViews.addSection", `{"parentView":"VIEW1","x1":1,"y1":2,"x2":3,"y2":4}`,
			func(c *Client) error {
				_, err := c.DrawingViews().AddSection(wire.AddSectionViewArgs{ParentView: "VIEW1", X1: 1, Y1: 2, X2: 3, Y2: 4})
				return err
			}},
	})
}

func TestSingleDimensionRequestsCarryEdgeKeysAndTextPosition(t *testing.T) {
	x, y := 0.0, 12.0
	checkDrawingRequests(t, []drawingRequest{
		{"linear", "drawingDimensions.addLinear",
			`{"viewName":"V","x1":1,"y1":2,"x2":3,"y2":4,"edgeKey1":"e1","edgeKey2":"e2"}`, func(c *Client) error {
				_, err := c.DrawingDimensions().AddLinear(wire.AddLinearDimensionArgs{
					ViewName: "V", X1: 1, Y1: 2, X2: 3, Y2: 4, EdgeKey1: "e1", EdgeKey2: "e2"})
				return err
			}},
		{"radial with text at x 0", "drawingDimensions.addRadial",
			`{"viewName":"V","pickXmm":1,"pickYmm":2,"edgeKey":"e","textXmm":0,"textYmm":12}`, func(c *Client) error {
				_, err := c.DrawingDimensions().AddRadial(wire.AddRadialDimensionArgs{
					ViewName: "V", PickXMM: 1, PickYMM: 2, EdgeKey: "e", TextXMM: &x, TextYMM: &y})
				return err
			}},
		{"angular", "drawingDimensions.addAngular",
			`{"viewName":"V","x1":1,"y1":2,"x2":3,"y2":4,"edgeKey1":"e1","edgeKey2":"e2","textXmm":0,"textYmm":12}`,
			func(c *Client) error {
				_, err := c.DrawingDimensions().AddAngular(wire.AddAngularDimensionArgs{
					ViewName: "V", X1: 1, Y1: 2, X2: 3, Y2: 4, EdgeKey1: "e1", EdgeKey2: "e2", TextXMM: &x, TextYMM: &y})
				return err
			}},
		{"arc length", "drawingDimensions.addArcLength",
			`{"viewName":"V","pickXmm":1,"pickYmm":2,"edgeKey":"e"}`, func(c *Client) error {
				_, err := c.DrawingDimensions().AddArcLength(wire.AddArcLengthDimensionArgs{
					ViewName: "V", PickXMM: 1, PickYMM: 2, EdgeKey: "e"})
				return err
			}},
	})
}

func TestDimensionSetRequestsCarryEdgeKeysAndOffset(t *testing.T) {
	points := [][]float64{{0, 0}, {5, 0}}
	set := wire.AddDimensionSetArgs{ViewName: "V", Points: points, EdgeKeys: []string{"e1", ""}, OffsetMM: 8}
	const setJSON = `{"viewName":"V","points":[[0,0],[5,0]],"edgeKeys":["e1",""],"offsetMm":8}`
	checkDrawingRequests(t, []drawingRequest{
		{"baseline", "drawingDimensions.addBaseline", setJSON, func(c *Client) error {
			_, err := c.DrawingDimensions().AddBaseline(set)
			return err
		}},
		{"chain", "drawingDimensions.addChain", setJSON, func(c *Client) error {
			_, err := c.DrawingDimensions().AddChain(set)
			return err
		}},
		{"ordinate", "drawingDimensions.addOrdinate",
			`{"viewName":"V","datum":[0,0],"points":[[0,0],[5,0]],"datumEdgeKey":"d","edgeKeys":["e1","e2"]}`,
			func(c *Client) error {
				_, err := c.DrawingDimensions().AddOrdinate(wire.AddOrdinateDimensionsArgs{
					ViewName: "V", Datum: []float64{0, 0}, Points: points,
					DatumEdgeKey: "d", EdgeKeys: []string{"e1", "e2"}})
				return err
			}},
	})
}

func TestCustomTableRequestCarriesTitleAndLinkedSource(t *testing.T) {
	checkDrawingRequests(t, []drawingRequest{
		{"linked", "drawingAnnotations.addCustomTable",
			`{"xmm":1,"ymm":2,"headers":null,"title":"Finish","source":{"path":"/parts/finish.csv","firstRowHeaders":true}}`,
			func(c *Client) error {
				_, err := c.DrawingAnnotations().AddCustomTable(wire.AddCustomTableArgs{
					XMM: 1, YMM: 2, Title: "Finish",
					Source: &wire.CustomTableSource{Path: "/parts/finish.csv", FirstRowHeaders: true}})
				return err
			}},
		{"typed rows", "drawingAnnotations.addCustomTable", `{"xmm":1,"ymm":2,"headers":["A"],"rows":[["1"]]}`,
			func(c *Client) error {
				_, err := c.DrawingAnnotations().AddCustomTable(wire.AddCustomTableArgs{
					XMM: 1, YMM: 2, Headers: []string{"A"}, Rows: [][]string{{"1"}}})
				return err
			}},
	})
}

func TestDrawingResultsReportLettersBreaksAndLostEdges(t *testing.T) {
	var view wire.DrawingViewInfo
	if err := json.Unmarshal([]byte(`{"name":"VIEW2","letter":"A","breakNames":["Break1","Break2"]}`), &view); err != nil {
		t.Fatal(err)
	}
	if view.Letter != "A" || len(view.BreakNames) != 2 || view.BreakNames[1] != "Break2" {
		t.Errorf("view = %+v, want letter A and two breaks", view)
	}
	var dimension wire.DrawingDimensionInfo
	reply := `{"name":"D1","valueMm":25,"edgeLost":true,"edgeLostCause":"edge \"e1\" is not in the model"}`
	if err := json.Unmarshal([]byte(reply), &dimension); err != nil {
		t.Fatal(err)
	}
	if !dimension.EdgeLost || dimension.EdgeLostCause != `edge "e1" is not in the model` || dimension.ValueMM != 25 {
		t.Errorf("dimension = %+v, want a lost edge, its cause, and the last value", dimension)
	}
}
