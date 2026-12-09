
#!/usr/bin/env bash

set -euo pipefail

script_dir="$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)"

test_file="$script_dir/tests/${1-"vu-test.js"}"
config_file="$script_dir/options/${2-"vu-options.json"}"

out_dir="$script_dir/results/$testid"


set -a
source "$script_dir/../.env"
set +a

mkdir -p "$out_dir"


k6 run $testfile\
    --config "$config_file" \
    -e "HOSTNAME=$BASE_URL"