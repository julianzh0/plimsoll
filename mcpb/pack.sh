#!/bin/sh
# Packs the release binaries in a folder into plimsoll.mcpb beside them and writes the server.json the MCP registry
# receives, with the bundle's SHA-256.
# Usage: mcpb/pack.sh <folder with the plimsoll_<os>_<arch> binaries> <version without v> <server.json to write>
set -eu
dist=$1
version=$2
out=$3
root=$(cd "$(dirname "$0")/.." && pwd)
# The committed server.json names the release it is for; a release whose version it does not name stops here.
listed=$(jq -r '.version' "$root/server.json")
test "$listed" = "$version" || { echo "server.json names version $listed, not $version: update it with the release" >&2; exit 1; }
jq -e --arg v "$version" '.packages[0].identifier | endswith("/v" + $v + "/plimsoll.mcpb")' "$root/server.json" >/dev/null ||
  { echo "server.json's bundle URL is not the one of v$version" >&2; exit 1; }
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
mkdir "$stage/server"
jq --arg v "$version" '.version = $v' "$root/mcpb/manifest.json" > "$stage/manifest.json"
cp "$root/LICENSE" "$root/THIRD_PARTY_NOTICES.md" "$stage/"
cp "$root/mcpb/plimsoll.sh" "$stage/server/"
for binary in plimsoll_darwin_amd64 plimsoll_darwin_arm64 plimsoll_linux_amd64 plimsoll_linux_arm64 plimsoll_windows_amd64.exe; do
  cp "$dist/$binary" "$stage/server/"
done
chmod 755 "$stage/server/"*
# The official packer validates the manifest and writes the archive. npm ci installs it and every dependency exactly as
# mcpb/package-lock.json pins them, each checked against its integrity hash, without running install scripts.
# Workaround: package.json's override pins tmp to 0.2.7 for GHSA-ph9p-34f9-6g65 and GHSA-52f5-9888-hmc6 (mcpb 2.1.2 ->
# @inquirer/editor 3 -> external-editor 3.1.0 -> tmp ^0.0.33). Exit: the mcpb release that resolves
# https://github.com/modelcontextprotocol/mcpb/issues/308; drop the override then.
packer=$(mktemp -d)
trap 'rm -rf "$stage" "$packer"' EXIT
cp "$root/mcpb/package.json" "$root/mcpb/package-lock.json" "$packer/"
(cd "$packer" && npm ci --ignore-scripts --no-audit --no-fund)
"$packer/node_modules/.bin/mcpb" pack "$stage" "$dist/plimsoll.mcpb"
sum=$( (sha256sum "$dist/plimsoll.mcpb" 2>/dev/null || shasum -a 256 "$dist/plimsoll.mcpb") | cut -d' ' -f1)
jq --arg sum "$sum" '.packages[0].fileSha256 = $sum' "$root/server.json" > "$out"
echo "plimsoll.mcpb $sum"
