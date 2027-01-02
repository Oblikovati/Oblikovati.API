// SPDX-License-Identifier: Apache-2.0

package featureargs

// RegionPin tells what a [Trim] does with the region at UV, the parameters of the surface. Action
// is "keep" | "discard" | "divide".
type RegionPin struct {
	UV     []float64 `json:"uv"`
	Action string    `json:"action"`
}

// TrimStage is one more trim on the result of the trims before it, with its own tools and
// regions.
type TrimStage struct {
	ToolRefs   []string    `json:"toolRefs"`
	RegionPins []RegionPin `json:"regionPins"`
}

// DraftFlange has the other options of a [RuledSurface] with the flange mode "draft".
//
// LengthMode is "default" | "projected" (Distance is then along the pull direction).
// AngleStations and LengthStations replace DraftAngle and Distance. ToSurface is the surface
// where the flange ends. Radial makes a radial flange. DoubleSided makes a second flange on the
// other side, in its own group. IntersectFlanges trims adjacent flanges at their corners.
// CrownMode is "off" (default) | "proportional" | "absolute", with CrownValue and CrownFlip.
type DraftFlange struct {
	LengthMode       string              `json:"lengthMode,omitempty"`
	AngleStations    []LawStation        `json:"angleStations,omitempty"`
	LengthStations   []LawStation        `json:"lengthStations,omitempty"`
	ToSurface        *SurfacingEntityRef `json:"toSurface,omitempty"`
	Radial           bool                `json:"radial,omitempty"`
	DoubleSided      bool                `json:"doubleSided,omitempty"`
	IntersectFlanges bool                `json:"intersectFlanges,omitempty"`
	CrownMode        string              `json:"crownMode,omitempty"`
	CrownValue       string              `json:"crownValue,omitempty"`
	CrownFlip        bool                `json:"crownFlip,omitempty"`
	Structure        *SurfaceStructure   `json:"structure,omitempty"`
}
