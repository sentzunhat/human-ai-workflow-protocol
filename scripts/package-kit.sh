#!/usr/bin/env bash
# Package the canonical downstream kit and provider overlays, not the
# maintainer's installed .hawp tree. The archive root is part of the CLI contract.
set -euo pipefail
if [[ $# != 1 ]]; then echo "usage: $0 <output.tar.gz>" >&2; exit 2; fi
root=$(cd "$(dirname "$0")/.." && pwd)
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
mkdir -p "$stage/kit" "$stage/providers"
cp -R "$root/core/.hawp/kit/." "$stage/kit/"
cp "$root/core/providers/manifest.yaml" "$stage/providers/"
for provider in .claude .codex .cursor .continue .github; do
  cp -R "$root/core/providers/$provider" "$stage/providers/$provider"
done
# Ignore Finder metadata in local builds.
find "$stage" -name .DS_Store -type f -delete
COPYFILE_DISABLE=1 tar -C "$stage" -czf "$1" kit providers
