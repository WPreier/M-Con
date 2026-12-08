// Copyright 2026 Wolfgang Preier
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
package id

import (
	"testing"
	"time"
)

func TestULIDShapeAndOrder(t *testing.T) {
	a := NewAt(time.UnixMilli(1_700_000_000_000))
	b := NewAt(time.UnixMilli(1_700_000_000_100))
	if len(a) != 26 || len(b) != 26 {
		t.Fatalf("length %d %d", len(a), len(b))
	}
	if a >= b {
		t.Fatalf("time order lost: %s >= %s", a, b)
	}
	for _, c := range a {
		if !stringsContains(crockford, c) {
			t.Fatalf("bad char %q", c)
		}
	}
}

func stringsContains(s string, c rune) bool {
	for _, x := range s {
		if x == c {
			return true
		}
	}
	return false
}
