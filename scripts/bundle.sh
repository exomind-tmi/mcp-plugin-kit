#!/usr/bin/env bash
# Packs plugin/<PLUGIN>.mcpb, the MCP bundle the plugin's manifest names: the
# launchers and release.json with a command per OS. On Linux it runs the
# launcher through sh, so the launcher needs no exec bit: Claude Desktop drops
# the bit when it copies a plugin to an SSH host. The server keeps the name it
# has in plugin/.mcp.json, so a host that reads bundles starts it once, and a
# host that does not falls back to .mcp.json.
#
#   bundle.sh            writes plugin/<PLUGIN>.mcpb, which is committed
#   bundle.sh <path>     writes the bundle there (plugin.sh)
#   bundle.sh --check    fails when the committed bundle is stale (CI)
#
# RELEASE_JSON=<file> packs that file as release.json, as in plugin.sh. The
# bytes depend only on the templates and release.json.
set -euo pipefail
# shellcheck source=lib.sh
source "$(dirname "$0")/lib.sh"

release=${RELEASE_JSON:-plugin/release.json}
committed=plugin/$PLUGIN.mcpb
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

version=$(release_version "$release")
[[ -n $version ]] || { echo "bundle.sh: no version in $release" >&2; exit 1; }

mkdir -p "$tmp/bundle/scripts"
render_launchers "$tmp/bundle/scripts"
render manifest.json.tmpl "$tmp/bundle/manifest.json"
sed -i "s/@VERSION@/${version#v}/" "$tmp/bundle/manifest.json"
tr -d '\r' <"$release" >"$tmp/bundle/release.json"
(cd "$KIT" && go run ./cmd/mkzip -stable "$tmp/$PLUGIN.mcpb" "$tmp/bundle")

if [[ ${1:-} == --check ]]; then
  grep -q "\"mcpServers\": \"./$PLUGIN.mcpb\"" plugin/.claude-plugin/plugin.json ||
    { echo "bundle.sh: plugin.json lacks \"mcpServers\": \"./$PLUGIN.mcpb\"" >&2; exit 1; }
  cmp -s "$tmp/$PLUGIN.mcpb" "$committed" ||
    { echo "bundle.sh: $committed is stale, run the kit's scripts/bundle.sh and commit" >&2; exit 1; }
  echo "the bundle is up to date"
else
  cp "$tmp/$PLUGIN.mcpb" "${1:-$committed}"
  echo "packed ${1:-$committed} ($version)"
fi
