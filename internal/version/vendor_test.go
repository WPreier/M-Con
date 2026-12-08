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

package version

import "testing"

func TestAbout(t *testing.T) {
	info := About()
	if info.Version != Version {
		t.Fatalf("version %q", info.Version)
	}
	if info.Vendor != VendorName || info.Owner != VendorOwner {
		t.Fatalf("vendor %+v", info)
	}
	if info.Email != VendorEmail || info.Web != VendorWeb || info.Phone != VendorPhone {
		t.Fatalf("contact %+v", info)
	}
	if info.CoAuthor != CoAuthorName || info.CoAuthorEmail != CoAuthorEmail {
		t.Fatalf("co-author %+v", info)
	}
	if info.Address == "" || info.UID == "" {
		t.Fatalf("address/uid %+v", info)
	}
}
