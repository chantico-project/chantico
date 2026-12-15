#!/usr/bin/env bash
# Copyright 2025-2026.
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

# Add a DCO sign-off to the commit message of commits you author yourself.
# Runs as a pre-commit prepare-commit-msg hook, see .pre-commit-config.yaml.
#
# Usage: dev/pre-commit/signoff.sh COMMIT_MSG_FILE

set -euo pipefail

usage() {
    cat <<'EOF'
Usage: dev/pre-commit/signoff.sh COMMIT_MSG_FILE

Add a "Signed-off-by" trailer with your git identity to the commit message,
unless one is already present. Only commits that you author through
git commit are signed off; merges, rebases, cherry-picks, reverts and commits
authored by someone else are left alone.

Arguments:
  COMMIT_MSG_FILE  Path to the commit message file, updated in place.
EOF
}

if [ "$#" -ne 1 ]; then
    usage >&2
    exit 2
fi
case "$1" in
    -h|--help)
        usage
        exit 0
        ;;
esac
MSG_FILE="$1"

NAME=$(git config user.name)
EMAIL=$(git config user.email)

# git commit exports the author of the commit to hooks, while merges, rebase
# picks, cherry-picks and reverts leave it unset.
if [ "${GIT_AUTHOR_EMAIL:-}" != "$EMAIL" ]; then
    exit 0
fi

git interpret-trailers --in-place --if-exists addIfDifferent \
    --trailer "Signed-off-by: $NAME <$EMAIL>" "$MSG_FILE"
