// SPDX-License-Identifier: Apache-2.0

package client

import (
	"encoding/json"
	"testing"
)

// callCase is one client method: the request that it must send, and a reply that it must decode
// without a loss.
type callCase struct {
	method, request, reply string
	call                   func(*Client) (any, error)
}

func assertCalls(t *testing.T, cases []callCase) {
	t.Helper()
	for _, c := range cases {
		ft := &fakeTransport{reply: []byte(c.reply)}
		got, err := c.call(New(ft))
		if err != nil {
			t.Errorf("%s: %v", c.method, err)
			continue
		}
		if ft.gotMethod != c.method || string(ft.gotReq) != c.request {
			t.Errorf("sent %s %s, want %s %s", ft.gotMethod, ft.gotReq, c.method, c.request)
		}
		if back, _ := json.Marshal(got); string(back) != c.reply {
			t.Errorf("%s: reply %s, want %s", c.method, back, c.reply)
		}
	}
}
