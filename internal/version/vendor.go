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

// Vendor identity for M-Con (Penguin Power Communication).
const (
	VendorName    = "Penguin Power Communication"
	VendorOwner   = "Ing. Wolfgang Preier"
	VendorStreet  = "Sportplatzgasse 3"
	VendorZIPCity = "7441 Pilgersdorf"
	VendorCountry = "Österreich"
	VendorPhone   = "+43 664 8585826"
	VendorEmail   = "preier@ppc.at"
	VendorWeb     = "https://ppc.at"
	VendorUID     = "ATU44653709"
	CoAuthorName  = "Cursor"
	CoAuthorEmail = "cursoragent@cursor.com"
)

// Info is the public vendor/version payload (e.g. GET /version).
type Info struct {
	Version       string `json:"version"`
	Vendor        string `json:"vendor"`
	Owner         string `json:"owner"`
	Address       string `json:"address"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	Web           string `json:"web"`
	UID           string `json:"uid"`
	CoAuthor      string `json:"co_author"`
	CoAuthorEmail string `json:"co_author_email"`
}

// About returns version plus manufacturer and co-author metadata.
func About() Info {
	return Info{
		Version:       Version,
		Vendor:        VendorName,
		Owner:         VendorOwner,
		Address:       VendorStreet + ", " + VendorZIPCity + ", " + VendorCountry,
		Phone:         VendorPhone,
		Email:         VendorEmail,
		Web:           VendorWeb,
		UID:           VendorUID,
		CoAuthor:      CoAuthorName,
		CoAuthorEmail: CoAuthorEmail,
	}
}
