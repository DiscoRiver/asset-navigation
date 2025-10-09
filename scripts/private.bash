#!/bin/bash
#
# Activate private repository access.
#
# Usage [from the root]:
#   source ./scripts/private.bash

set -a
# Shellcheck wants to validate `.env.private`.
# shellcheck disable=SC1091
. .env.private
set +a
