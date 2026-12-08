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
// Package archive stores the RFC822 bytes that were accepted.
package archive

import (
	"os"
	"path/filepath"
	"time"
)

// Archive writes .eml files under a root directory.
type Archive struct {
	Dir string
}

// Write stores raw under YYYY/MM/<id>.eml and returns the final path.
func (a Archive) Write(id string, raw []byte, now time.Time) (string, error) {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	now = now.UTC()
	dir := filepath.Join(a.Dir, now.Format("2006"), now.Format("01"))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	final := filepath.Join(dir, id+".eml")
	tmp := final + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, final); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return final, nil
}

// Read returns a previously stored message.
func (a Archive) Read(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// Remove deletes a file that was written for a rolled-back accept.
func (a Archive) Remove(path string) {
	if path != "" {
		_ = os.Remove(path)
	}
}
