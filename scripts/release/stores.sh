#!/usr/bin/env bash
# Writes what each of the project's own stores gets for a version, one folder per repository of OpenTodoApp:
# Homebrew, Scoop, Runtipi, Home Assistant and Unraid. It downloads and pushes nothing (publish-stores.sh does).
#   scripts/release/stores.sh <version> <SHA256SUMS> <output folder>
set -euo pipefail
version=$1 sums=$2 out=$3
root=$(cd "$(dirname "$0")/../.." && pwd)
base=https://github.com/OpenTodoApp/OpenTodoPeople/releases/download/v$version
note="Made by scripts/release/stores.sh in https://github.com/OpenTodoApp/OpenTodoPeople: do not edit by hand."
sum() { awk -v f="$1" '$2 == f || $2 == "*" f {print $1; n++} END {exit n != 1}' "$sums" || { echo "SHA256SUMS has no $1" >&2; exit 1; }; }

mkdir -p "$out"/{homebrew-tap/Formula,scoop-bucket/bucket,opentodo-runtipi/apps,opentodo-homeassistant-addons,opentodo-unraid/templates}

# Homebrew: the server as a service (brew services), and otpe.
platform() {
  local server cli
  server=$(sum "opentodopeople-$1") cli=$(sum "otpe-$1")
  cat <<RB
      url "$base/opentodopeople-$1"
      sha256 "$server"
      resource "otpe" do
        url "$base/otpe-$1"
        sha256 "$cli"
      end
RB
}
darwin_arm=$(platform darwin-arm64) darwin_intel=$(platform darwin-amd64)
linux_arm=$(platform linux-arm64) linux_intel=$(platform linux-amd64)
cat >"$out/homebrew-tap/Formula/opentodo-people.rb" <<RB
# $note
class OpentodoRead < Formula
  desc "Self-hosted reader: everything you follow, down to five articles a day"
  homepage "https://people.open-todo.app"
  version "$version"
  license "AGPL-3.0-only"

  on_macos do
    on_arm do
$darwin_arm
    end
    on_intel do
$darwin_intel
    end
  end

  on_linux do
    on_arm do
$linux_arm
    end
    on_intel do
$linux_intel
    end
  end

  def install
    bin.install Dir["opentodopeople-*"].first => "opentodopeople"
    resource("otpe").stage { bin.install Dir["otpe-*"].first => "otpe" }
    chmod 0555, [bin/"opentodopeople", bin/"otpe"]
  end

  def caveats
    <<~EOS
      Start it with: brew services start opentodo-people
      Then open http://localhost:8082 and make your account with the code in the log:
        grep code= #{var}/log/opentodo-people.log
    EOS
  end

  service do
    run opt_bin/"opentodopeople"
    environment_variables OTPE_DATA_DIR: var/"opentodo-people", OTPE_ADDR: "127.0.0.1:8082"
    keep_alive true
    log_path var/"log/opentodo-people.log"
    error_log_path var/"log/opentodo-people.log"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/opentodopeople version")
    assert_match version.to_s, shell_output("#{bin}/otpe version")
  end
end
RB

# Scoop: both programs on Windows.
windows() {
  jq -n --arg base "$base" --arg a "$1" --arg s "$(sum "opentodopeople-windows-$1.exe")" --arg c "$(sum "otpe-windows-$1.exe")" \
    '{url: ["\($base)/opentodopeople-windows-\($a).exe#/opentodopeople.exe", "\($base)/otpe-windows-\($a).exe#/otpe.exe"], hash: [$s, $c]}'
}
x64=$(windows amd64) arm=$(windows arm64)
jq -n --arg note "$note" --arg v "$version" --argjson x64 "$x64" --argjson arm "$arm" \
  '{"##": $note, version: $v, description: "Self-hosted reader: everything you follow, down to five articles a day",
    homepage: "https://people.open-todo.app", license: "AGPL-3.0-only", architecture: {"64bit": $x64, arm64: $arm},
    bin: ["opentodopeople.exe", "otpe.exe"], persist: "data", env_set: {OTPE_DATA_DIR: "$dir\\data"}}' \
  >"$out/scoop-bucket/bucket/opentodo-people.json"

cp -R "$root/deploy/runtipi/opentodo-people" "$out/opentodo-runtipi/apps/"
cp -R "$root/deploy/homeassistant/opentodo-people" "$out/opentodo-homeassistant-addons/"
cp "$root/deploy/unraid/opentodo-people.xml" "$out/opentodo-unraid/templates/"
