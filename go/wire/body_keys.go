// SPDX-License-Identifier: Apache-2.0

package wire

// Requests for the keys of large bodies. A mesh can have more than a million faces, and the keys
// of all of them make the answer of [MethodBodyList] slow.

const (
	// MethodBodyOwners finds the body of each given face, edge, or body key.
	MethodBodyOwners = "body.owners"
	// MethodBodyKeys gives the face or edge keys of one body in parts.
	MethodBodyKeys = "body.keys"
)

// BodyListArgs is the optional request of [MethodBodyList]. Keys is "all" (default) | "none".
// With "none", the fields FaceKeys and EdgeKeys are absent, but the counts stay.
type BodyListArgs struct {
	Keys string `json:"keys,omitempty"`
}

// BodyOwnersArgs is the request of [MethodBodyOwners]. A key without a body is an error that
// names the key.
type BodyOwnersArgs struct {
	Keys []string `json:"keys"`
}

// BodyOwner is the body of one key. Kind is "face" | "edge" | "body", and Index is the place of
// the face or edge in the body, from 0.
type BodyOwner struct {
	Key       string `json:"key"`
	BodyKey   string `json:"bodyKey"`
	BodyIndex int    `json:"bodyIndex"`
	Kind      string `json:"kind"`
	Index     int    `json:"index"`
}

// BodyOwnersResult is the response of [MethodBodyOwners], in the sequence of the request.
type BodyOwnersResult struct {
	Owners []BodyOwner `json:"owners"`
}

// BodyKeysArgs is the request of [MethodBodyKeys]. Kind is "face" | "edge". First (from 0) and
// Count select a part of the list; Count 0 gives all keys from First.
type BodyKeysArgs struct {
	BodyKey string `json:"bodyKey"`
	Kind    string `json:"kind"`
	First   int    `json:"first,omitempty"`
	Count   int    `json:"count,omitempty"`
}

// BodyKeysResult is the response of [MethodBodyKeys]. Total is the number of all keys of this
// kind.
type BodyKeysResult struct {
	Keys  []string `json:"keys"`
	Total int      `json:"total"`
}
