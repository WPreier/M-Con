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
# Host smoke against a running mcon. Requires curl and the admin port.
# Usage: scripts/smoke.sh http://127.0.0.1:8688
set -eu
ADMIN=${1:-http://127.0.0.1:8688}
curl --fail --silent "$ADMIN/healthz"
echo
curl --fail --silent "$ADMIN/readyz"
echo
curl --fail --silent "$ADMIN/version"
echo
