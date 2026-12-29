#!/usr/bin/env bash

set -euo pipefail

script_dir="$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)"
out_dir="$script_dir/results"

# Ask for the inputs (press Enter to keep the default)
read -r -p "Test file [vu-test.js]: " test_input
read -r -p "Options file [vu-options.json]: " config_input
default_name="test-$(date +%Y-%m-%d_%H-%M-%S)"
read -r -p "Test name [$default_name]: " name_input

test_file="$script_dir/tests/${test_input:-vu-test.js}"
config_file="$script_dir/options/${config_input:-vu-options.json}"
test_name="${name_input:-$default_name}"

for file in "$test_file" "$config_file"; do
    if [[ ! -f "$file" ]]; then
        echo "File not found: $file" >&2
        exit 1
    fi
done

set -a
source "$script_dir/../.env"
set +a

mkdir -p "$out_dir"

k6 run "$test_file" \
    --config "$config_file" \
    -e "HOSTNAME=$BASE_URL" \
    -e "SUMMARY_FILE=$out_dir/$test_name-summary.csv"