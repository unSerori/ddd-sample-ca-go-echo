#!/bin/sh

set -u

fail=0

expect_error() {
  name="$1"
  args="$2"
  expected_msg="$3"

  if out=$(jsonnet -e "(import 'mergePatchExt.libsonnet')(${args})" 2>&1); then
    echo "FAIL: did not fail as expected: $name"
    fail=1
  elif echo "$out" | grep -qF -- "$expected_msg"; then
    echo "PASS: failed as expected: $name"
  else
    echo "FAIL: failed, but not with the expected msg: $name"
    echo "$out"
    fail=1
  fi
}

expect_error "type mismatch" '{key: 1}, {key: "v"}, failOnTypeMismatch=true' "type mismatch at"
expect_error "validation error: not object" "[], {}" "must be an object"
expect_error "invalid concatPaths elem" '{}, {}, concatPaths=[1]' "must be null or an array of string"
expect_error "invalid onNull value" '{}, {}, onNull="foo"' "must be one of"
expect_error "invalid failOnTypeMismatch" '{}, {}, failOnTypeMismatch="string"' "must be a boolean"

exit $fail
