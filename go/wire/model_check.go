// SPDX-License-Identifier: Apache-2.0

package wire

// MethodAnalysisCheckModel finds surfaces and curves that break a rule of data quality.
const MethodAnalysisCheckModel = "analysis.checkModel"

// ModelCheck switches one check on. Limit changes its limit; the default is in parentheses:
//
//   - without a limit: "rationals", "periodics", "trimRegions", "multipleKnots", "tangentBreaks",
//     "boundary", "degenerate", "visualNormals", "geometricNormals". The last two are refused
//     together with "shortEdges".
//   - a length: "shortEdges" ("0.1 mm"), "tinySpans" ("0.05 mm"), "smallRadius" ("0.1 mm"),
//     "trimBoundary" ("0.1 mm").
//   - a number: "indistinctKnots" ("0.000001"), "degree" ("7"), "spans" ("200"), "planar" ("3", a
//     count of position tolerances).
type ModelCheck struct {
	Check string `json:"check"`
	Limit string `json:"limit,omitempty"`
}

// ModelCheckArgs is the request of [MethodAnalysisCheckModel] (Document 0 ⇒ active). Objects is
// "visible" (default) | "active" (the selection, or BodyKeys) | "all". Kind is "both" (default) |
// "surfaces" | "curves". Report is "errors" (default) | "all", which also lists the objects
// without a finding. Empty Checks means "multipleKnots", "tangentBreaks", and "shortEdges".
//
// Duplicates is "copies" (default) | "withinTolerance" | "off", and TreatReversedAsDuplicates
// defaults to true. Tolerances (default: those of the document) are for the checks of position,
// tangent, and curvature.
type ModelCheckArgs struct {
	Document                  uint64                `json:"document,omitempty"`
	Objects                   string                `json:"objects,omitempty"`
	BodyKeys                  []string              `json:"bodyKeys,omitempty"`
	Kind                      string                `json:"kind,omitempty"`
	Report                    string                `json:"report,omitempty"`
	Checks                    []ModelCheck          `json:"checks,omitempty"`
	Duplicates                string                `json:"duplicates,omitempty"`
	TreatReversedAsDuplicates *bool                 `json:"treatReversedAsDuplicates,omitempty"`
	Tolerances                *ContinuityTolerances `json:"tolerances,omitempty"`
}

// ModelCheckFinding is one problem. Check is a name of [ModelCheck] or "duplicates". Severity is
// "error" | "warning". EntityKey is the face or edge, when the host knows it. Value and Limit are
// in Unit ("cm", "1/cm", "deg", or empty for a number). At is the place (cm).
type ModelCheckFinding struct {
	Check     string      `json:"check"`
	Severity  string      `json:"severity"`
	BodyKey   string      `json:"bodyKey"`
	EntityKey string      `json:"entityKey,omitempty"`
	Name      string      `json:"name"`
	Problem   string      `json:"problem"`
	Value     *float64    `json:"value,omitempty"`
	Limit     *float64    `json:"limit,omitempty"`
	Unit      string      `json:"unit,omitempty"`
	At        *[3]float64 `json:"at,omitempty"`
}

// CheckedObject is an object without a finding.
type CheckedObject struct {
	BodyKey string `json:"bodyKey"`
	Name    string `json:"name"`
}

// ModelCheckResult is the response of [MethodAnalysisCheckModel]. Passed is present only for the
// report "all".
type ModelCheckResult struct {
	CheckedCount int                 `json:"checkedCount"`
	Findings     []ModelCheckFinding `json:"findings"`
	Passed       []CheckedObject     `json:"passed,omitempty"`
}
