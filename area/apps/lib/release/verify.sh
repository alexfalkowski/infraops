#!/usr/bin/env bash
# Verify deployed applications with bounded HTTP requests.

readonly VERIFY_CONNECT_TIMEOUT="5"
readonly VERIFY_MAX_TIME="30"

# Skips public URL verification for Abgleich.
verify_abgleich() {
  printf 'verify abgleich: skipped; no URL check required.\n'
}

# Verifies Einblick readiness until telemetry workflows are implemented.
verify_einblick() {
  curl -svf \
    --connect-timeout "$VERIFY_CONNECT_TIMEOUT" \
    --max-time "$VERIFY_MAX_TIME" \
    https://einblick.lean-thoughts.com/einblick/readyz
}

# Verifies standort.
verify_standort() {
  curl -svf \
    --connect-timeout "$VERIFY_CONNECT_TIMEOUT" \
    --max-time "$VERIFY_MAX_TIME" \
    --header "Content-Type: application/json" \
    --request POST \
    --data "{}" \
    https://standort.lean-thoughts.com/standort.v2.Service/GetLocation
}

# Verifies bezeichner.
verify_bezeichner() {
  curl -svf \
    --connect-timeout "$VERIFY_CONNECT_TIMEOUT" \
    --max-time "$VERIFY_MAX_TIME" \
    --header "Content-Type: application/json" \
    --request POST \
    --data '{ "application": "ulid", "count": 10 }' \
    https://bezeichner.lean-thoughts.com/bezeichner.v1.Service/GenerateIdentifiers
}

# Verifies web.
verify_web() {
  curl -svf \
    --connect-timeout "$VERIFY_CONNECT_TIMEOUT" \
    --max-time "$VERIFY_MAX_TIME" \
    https://web.lean-thoughts.com
}
