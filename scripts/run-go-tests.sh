#!/bin/sh
set -eu

group=${1:?test group is required}
selector=${2:-all}
expect=${3:-pass}

case "$group" in
  unit) packages='./internal/...' ;;
  contract) packages='./tests/contract' ;;
  integration) packages='./tests/integration' ;;
  e2e) packages='./tests/e2e' ;;
  security) packages='./internal/contracts ./tests/security' ;;
  operational) packages='./internal/... ./tests/operational' ;;
  usability) packages='./tests/usability' ;;
  *)
    echo "unknown test group: $group" >&2
    exit 2
    ;;
esac

case "$expect" in
  pass|'') expect=pass ;;
  fail) ;;
  *)
    echo "EXPECT must be pass or fail" >&2
    exit 2
    ;;
esac

normalize_selector() {
  printf '%s' "$1" |
    tr ',' '|' |
    sed 's/[^[:alnum:]|]/ /g; s/ //g'
}

evaluate() {
  output_file=$1
  status=$2
  expected_marker="EXPECTED_ASSERTION_FAILURE:$selector"

  if ! grep -q '"Action":"run"' "$output_file"; then
    cat "$output_file"
    echo "test selector matched no executed test: $selector" >&2
    return 1
  fi

  if [ "$expect" = fail ]; then
    if [ "$status" -eq 0 ]; then
      cat "$output_file"
      echo "expected tagged assertion failure, but tests passed" >&2
      return 1
    fi
    if ! grep -Fq "$expected_marker" "$output_file"; then
      cat "$output_file"
      echo "failure was not the selected tagged assertion: $expected_marker" >&2
      return 1
    fi
    cat "$output_file"
    return 0
  fi

  cat "$output_file"
  if [ "$status" -ne 0 ]; then
    return "$status"
  fi
}

tmp_dir=$(mktemp -d "${TMPDIR:-/tmp}/apk-source-sink-tests.XXXXXX")
trap 'rm -rf "$tmp_dir"' EXIT HUP INT TERM
output_file="$tmp_dir/output.json"

if [ "$selector" = harness-self-test ]; then
  {
    printf '%s\n' '{"Action":"run","Package":"harness","Test":"TestExpectedAssertion"}'
    printf '%s\n' '{"Action":"output","Package":"harness","Test":"TestExpectedAssertion","Output":"EXPECTED_ASSERTION_FAILURE:harness-self-test\n"}'
    printf '%s\n' '{"Action":"fail","Package":"harness","Test":"TestExpectedAssertion"}'
  } >"$output_file"
  evaluate "$output_file" 1

  invalid_file="$tmp_dir/invalid.json"
  printf '%s\n' '{"Action":"run","Package":"harness","Test":"TestUnexpectedPass"}' >"$invalid_file"
  if evaluate "$invalid_file" 0 >/dev/null 2>&1; then
    echo "harness accepted an unexpected pass" >&2
    exit 1
  fi

  printf '%s\n' '{"Action":"fail","Package":"harness","Test":"TestNoMatch"}' >"$invalid_file"
  if evaluate "$invalid_file" 1 >/dev/null 2>&1; then
    echo "harness accepted a selector with no executed test" >&2
    exit 1
  fi

  {
    printf '%s\n' '{"Action":"run","Package":"harness","Test":"TestWrongAssertion"}'
    printf '%s\n' '{"Action":"output","Package":"harness","Test":"TestWrongAssertion","Output":"EXPECTED_ASSERTION_FAILURE:another-selector\n"}'
    printf '%s\n' '{"Action":"fail","Package":"harness","Test":"TestWrongAssertion"}'
  } >"$invalid_file"
  if evaluate "$invalid_file" 1 >/dev/null 2>&1; then
    echo "harness accepted the wrong assertion marker" >&2
    exit 1
  fi

  printf '%s\n' '{"Action":"output","Package":"harness","Output":"setup failed\n"}' >"$invalid_file"
  if evaluate "$invalid_file" 2 >/dev/null 2>&1; then
    echo "harness accepted a setup failure" >&2
    exit 1
  fi

  exit 0
fi

pattern='.'
if [ "$selector" != all ]; then
  pattern=$(normalize_selector "$selector")
fi

set +e
TEST_SELECTOR="$selector" "$GO" test -json -count=1 -run "$pattern" $packages >"$output_file" 2>&1
status=$?
set -e

evaluate "$output_file" "$status"
