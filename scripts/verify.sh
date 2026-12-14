#!/usr/bin/env bash
# SPDX-FileCopyrightText: Copyright (c) 2026, NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0

set -e
cd "$(dirname "${BASH_SOURCE[0]}")/.."
source ./scripts/util.sh

if ! type -t go >/dev/null; then
  echo '!!! Error: could not find `go` command'
  exit 1
fi


##########################
# Formatting checker
##########################

print_headline "Checking Formatting"
GOIMPORTS_TOOL="golang.org/x/tools/cmd/goimports@v0.53.0"
SRC_FILES="$(find_src_files)"

GOIMPORTS_OUTPUT="$(go run "$GOIMPORTS_TOOL" -l -local 'github.com/heavyai/webserver' $SRC_FILES)"

if [[ -z $GOIMPORTS_OUTPUT ]]; then
  echo "...no formatting problems found"
  echo
else
  echo
  echo "!!! There were formatting problems with the following files:"
  echo "$GOIMPORTS_OUTPUT"
  echo
  echo "Run the following command to see the incorrect formatting:"
  echo "  go run $GOIMPORTS_TOOL -d -local 'github.com/heavyai/webserver' <filename>"
  echo "Run the following command to automatically fix the file:"
  echo "  go run $GOIMPORTS_TOOL -w -local 'github.com/heavyai/webserver' <filename>"
  exit 2
fi


##########################
# Linter
##########################

print_headline "Checking Linting"

if ! go run github.com/mgechev/revive@v1.17.1 -config .revive.toml -set_exit_status \
  -exclude './internal/db_thrift_client/...' -exclude './archive/...' ./...; then
  echo
  echo "!!! Linting error detected. Exiting."
  exit 10
fi


echo
print_headline "Done"
echo "Code verified successfully"
