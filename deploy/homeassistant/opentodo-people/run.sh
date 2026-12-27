#!/usr/bin/with-contenv bashio
# shellcheck shell=bash
# Turns the add-on's options, which Home Assistant writes to /data/options.json, into variables and starts People.
set -euo pipefail
option() { jq -r --arg k "$1" '.[$k] // empty | tostring' /data/options.json; }
OTPE_PUBLIC_URL=$(option public_url)
OTPE_SETUP_CODE=$(option setup_code)
OTPE_ALLOW_PRIVATE=$(option allow_private)
OTPE_LOG_LEVEL=$(option log_level)
export OTPE_PUBLIC_URL OTPE_SETUP_CODE OTPE_ALLOW_PRIVATE OTPE_LOG_LEVEL
exec /usr/bin/opentodopeople
