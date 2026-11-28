#!/usr/bin/env bash
# The protocol's Quint models: the checkable form of the claims the Go
# tests in protocol/ cite (authorize_laws_test, clock/rooted_laws_test,
# cert/rotation_test). talos-config keeps its own models (approval,
# enroll, hub, runway) — none of these import those.
#
#   ./check.sh run      quint test + randomized simulation (fast; CI on every push)
#   ./check.sh verify   bounded model checking via Apalache (JVM; slower)
#
#   authorize  verifyChain / authorize(): the N-link fold, aud binding,
#              speak-as resolution, receiver-held pins (ADR-0001…0004, 0011)
#   clock      time as a trust input: iat low-water mark vs. clock rollback
#   rotation   root rotation via a guardian-signed epoch chain (ADR-0010)
#
# Depths and their history live in talos-config's
# verification/quint/check.sh up to the extraction (2026-11-28): authorize
# invAll at depth 2 is ~330 s on an M4 Pro, invTrivialPinsPreserveVerdicts
# on its own line ~61–73 s; clock covers its 8-tick horizon at 10;
# rotation's 7 steps reach every chain shape (115–140 s). Every invariant
# has been mutation-tested.
set -euo pipefail
cd "$(dirname "$0")"

command -v quint >/dev/null || { echo "quint not on PATH — nix shell --inputs-from . nixpkgs#quint -c $0 $*" >&2; exit 127; }

mode="${1:-run}"

run_inv() { # file invariant steps [samples]
  quint run --invariant="$2" --max-samples="${4:-300}" --max-steps="$3" "$1.qnt"
}

expect_violation() { # file invariant steps [samples]
  if run_inv "$1" "$2" "$3" "${4:-500}" >/dev/null 2>&1; then
    echo "FAIL: $1.$2 was expected to be violated (the doc claim it encodes is now satisfiable — update the FINDING)" >&2
    exit 1
  fi
  echo "ok: $1.$2 violated as documented"
}

case "$mode" in
run)
  for f in authorize clock rotation; do
    echo "== $f (tests) =="
    quint test "$f.qnt"
  done
  echo "== authorize =="
  run_inv authorize invAll 20 1000
  run_inv authorize invTrivialPinsPreserveVerdicts 20 1000
  echo "== clock =="
  run_inv clock invAll 30 500
  echo "== rotation =="
  run_inv rotation invAll 20 500
  echo "== expected violations =="
  expect_violation rotation residualTruncatedHistory 30 3000   # pin 1 residual: unshown verifier accepts the old root
  expect_violation rotation residualDeadStaysDead 30 3000      # pin 2 residual: restart loses the equivocation record
  ;;
verify)
  quint verify --invariant=invAll --max-steps=2 authorize.qnt
  quint verify --invariant=invTrivialPinsPreserveVerdicts --max-steps=2 authorize.qnt
  quint verify --invariant=invAll --max-steps=10 clock.qnt
  quint verify --invariant=invAll --max-steps=7 rotation.qnt
  ;;
*)
  echo "usage: $0 [run|verify]" >&2
  exit 1
  ;;
esac
