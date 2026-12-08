#!/bin/sh
# Copyright 2026 Wolfgang Preier
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
# Usage: scripts/bump-version.sh patch|minor|major
set -eu
KIND=${1:?patch, minor, or major}
PREV=$(tr -d '[:space:]' < VERSION)
major=$(printf '%s' "$PREV" | cut -d. -f1)
minor=$(printf '%s' "$PREV" | cut -d. -f2)
patch=$(printf '%s' "$PREV" | cut -d. -f3)
case "$KIND" in
  major) major=$((major + 1)); minor=0; patch=0 ;;
  minor) minor=$((minor + 1)); patch=0 ;;
  patch) patch=$((patch + 1)) ;;
  *) echo "unknown kind $KIND" >&2; exit 1 ;;
esac
NEXT="$major.$minor.$patch"
printf '%s\n' "$NEXT" > VERSION
DATE=$(date -u +%Y-%m-%d)
TMP=$(mktemp)
awk -v ver="$NEXT" -v date="$DATE" '
  /^## \[Unreleased\]/ {
    print
    print ""
    print "## [" ver "] - " date
    print ""
    print "### Changed"
    print ""
    print "- " ver
    next
  }
  { print }
' CHANGELOG.md > "$TMP"
mv "$TMP" CHANGELOG.md
echo "$NEXT"
