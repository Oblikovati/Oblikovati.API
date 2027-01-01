// SPDX-License-Identifier: Apache-2.0

package wire

// Body, shell and wire enumeration DTOs (M07-F06, Oblikovati/Oblikovati#629).
// Bodies are addressed by their index in the active part's body collection;
// coordinates are [x, y, z] in database units (cm).

// BodyIndexArgs addresses one body of the active part.
type BodyIndexArgs struct {
	BodyIndex int `json:"bodyIndex"`
}

// BodyInfo is one body's summary in [MethodBodyList]'s result (unified across
// wire, surface, solid, and composite bodies — G7). Name is the body's display
// name ("Solid1" / "Srf1" by default, overridable with [MethodBodyRename]);
// Visible reports whether it is shown, toggled with [MethodBodySetVisible].
// Key is the body's persistent reference key (stable across recompute).
// FeatureID and FeatureName identify the producer feature; Kind classifies the
// body as "wire", "surface", "solid", or "composite"; FaceKeys and EdgeKeys
// carry the body's persistent topology keys; CollectionID links to a browser
// collection/layer when assigned. Coordinates on body queries are in cm.
//
// VisualFlip tells that the shown front and back of all faces are exchanged; see
// [MethodSurfacesSetVisualOrientation].
type BodyInfo struct {
	Index        int      `json:"index"`
	Name         string   `json:"name"`
	Solid        bool     `json:"solid"`
	Visible      bool     `json:"visible"`
	Faces        int      `json:"faces"`
	Edges        int      `json:"edges"`
	Vertices     int      `json:"vertices"`
	Shells       int      `json:"shells"`
	Wires        int      `json:"wires"`
	Key          string   `json:"key,omitempty"`
	Style        string   `json:"style,omitempty"`
	MaterialID   string   `json:"materialID,omitempty"`
	FeatureID    uint64   `json:"featureId,omitempty"`
	FeatureName  string   `json:"featureName,omitempty"`
	Kind         string   `json:"kind,omitempty"`
	FaceKeys     []string `json:"faceKeys,omitempty"`
	EdgeKeys     []string `json:"edgeKeys,omitempty"`
	CollectionID string   `json:"collectionId,omitempty"`

	VisualFlip bool `json:"visualFlip,omitempty"`
}

// BodyRenameArgs is the request of [MethodBodyRename]: set the display name of the body at
// BodyIndex (from [MethodBodyList]). The name is stored per body (keyed by its reference key),
// survives recompute, and round-trips in the .obk; an empty name reverts to the index-derived
// default ("Solid{N}").
type BodyRenameArgs struct {
	BodyIndex int    `json:"bodyIndex"`
	Name      string `json:"name"`
}

// BodyPhysicalPropertiesArgs is the request of [MethodBodyPhysicalProperties]: the geometry and
// mass properties of one body (the per-body counterpart of [MethodModelPhysicalProperties],
// which sums all bodies). DensityGCm3 0 ⇒ the part's assigned material density (1.0 g/cm³ when
// none); Accuracy is "low"/"medium"/"high" (empty ⇒ medium).
type BodyPhysicalPropertiesArgs struct {
	BodyIndex        int     `json:"bodyIndex"`
	DensityGCm3      float64 `json:"densityGCm3,omitempty"`
	Accuracy         string  `json:"accuracy,omitempty"`
	ShellThicknessCm float64 `json:"shellThicknessCm,omitempty"`
}

// BodyListResult is the response of [MethodBodyList].
type BodyListResult struct {
	Bodies []BodyInfo `json:"bodies,omitempty"`
}

// BodySetVisibleArgs is the request of [MethodBodySetVisible]: show or hide the body at
// BodyIndex (from [MethodBodyList]). Visible is set, not toggled, so the call is idempotent.
type BodySetVisibleArgs struct {
	BodyIndex int  `json:"bodyIndex"`
	Visible   bool `json:"visible"`
}

// BodyInfoResult is the response of [MethodBodySetVisible]: the body's refreshed summary.
type BodyInfoResult struct {
	Body BodyInfo `json:"body"`
}

// FaceShellInfo is one shell in [MethodBodyShells]'s result.
type FaceShellInfo struct {
	Index int `json:"index"`
	// Closed: the shell bounds a region; Void: it is an inner cavity skin.
	Closed bool `json:"closed"`
	Void   bool `json:"void,omitempty"`
	Faces  int  `json:"faces"`
	Edges  int  `json:"edges"`
	// Volume is the magnitude of the bounded region's volume in cm³.
	Volume float64 `json:"volume"`
	// RangeBox is [minX, minY, minZ, maxX, maxY, maxZ].
	RangeBox []float64 `json:"rangeBox,omitempty"`
	// Key is the persistent reference key; TransientKey the session id.
	Key          string `json:"key"`
	TransientKey uint64 `json:"transientKey"`
}

// BodyShellsResult is the response of [MethodBodyShells].
type BodyShellsResult struct {
	Shells []FaceShellInfo `json:"shells,omitempty"`
}

// WireInfo is one wire in [MethodBodyWires]'s result.
type WireInfo struct {
	Index  int  `json:"index"`
	Closed bool `json:"closed"`
	Planar bool `json:"planar"`
	Edges  int  `json:"edges"`
	// Key is the persistent reference key; TransientKey the session id.
	Key          string `json:"key"`
	TransientKey uint64 `json:"transientKey"`
}

// BodyWiresResult is the response of [MethodBodyWires].
type BodyWiresResult struct {
	Wires []WireInfo `json:"wires,omitempty"`
}

// OffsetPlanarWireArgs is the request of [MethodWireOffsetPlanar]. Positive
// distance offsets toward normal × tangent (the left of travel about the
// plane normal); CornerClosure is a
// [oblikovati.org/api/types.OffsetCornerClosureType] wire spelling. The wire
// lives either on a document body (BodyIndex) or on a transient body
// (Handle > 0 — sections and silhouettes produce those).
type OffsetPlanarWireArgs struct {
	BodyIndex     int       `json:"bodyIndex,omitempty"`
	Handle        int       `json:"handle,omitempty"`
	WireIndex     int       `json:"wireIndex"`
	Normal        []float64 `json:"normal"`
	Distance      float64   `json:"distance"`
	CornerClosure string    `json:"cornerClosure,omitempty"`
}

// WirePolyline is one wire's sampled polyline: flattened xyz triplets.
type WirePolyline struct {
	Points []float64 `json:"points"`
	Closed bool      `json:"closed,omitempty"`
}

// OffsetPlanarWireResult is the response of [MethodWireOffsetPlanar]: the
// offset wires land on a transient body (addressable via the brep.* methods)
// and are also returned sampled for immediate consumption.
type OffsetPlanarWireResult struct {
	Handle int            `json:"handle"`
	Wires  []WirePolyline `json:"wires,omitempty"`
}
