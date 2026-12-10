#!/bin/sh
# Builds the npm packages for one version into npm/dist: linssi (the launcher)
# and one linssi-OS-ARCH package per platform with its binary. The release
# workflow publishes them; run it locally to test:  sh scripts/npm-pack.sh 0.4.0
set -eu

version=${1:?usage: npm-pack.sh VERSION}
root="$(cd "$(dirname "$0")/.." && pwd)"
dist="$root/npm/dist"
rm -rf "$dist" && mkdir -p "$dist"

optional=""
# Go target, then npm's names for the same OS and CPU.
for target in darwin/arm64:darwin:arm64 darwin/amd64:darwin:x64 linux/amd64:linux:x64 linux/arm64:linux:arm64 windows/amd64:win32:x64; do
  goos=${target%%/*}; rest=${target#*/}; goarch=${rest%%:*}; rest=${rest#*:}; os=${rest%%:*}; cpu=${rest#*:}
  name="linssi-$os-$cpu"; exe=linssi; [ "$goos" = windows ] && exe=linssi.exe
  dir="$dist/$name"; mkdir -p "$dir/bin"
  (cd "$root" && CGO_ENABLED=0 GOOS=$goos GOARCH=$goarch go build -trimpath \
    -ldflags "-s -w -X github.com/ashishra0/linssi/cli.Version=$version" -o "$dir/bin/$exe" ./cmd/linssi)
  cat >"$dir/package.json" <<JSON
{
  "name": "$name",
  "version": "$version",
  "description": "The linssi binary for $os-$cpu. Install linssi instead.",
  "repository": { "type": "git", "url": "git+https://github.com/ashishra0/linssi.git" },
  "license": "MIT",
  "os": ["$os"],
  "cpu": ["$cpu"],
  "files": ["bin/$exe"]
}
JSON
  cp "$root/LICENSE" "$dir/"
  optional="$optional\"$name\": \"$version\","
done

cp -R "$root/npm/linssi" "$dist/linssi"
cp "$root/LICENSE" "$root/README.md" "$dist/linssi/"
node -e '
  const fs = require("fs"), f = process.argv[1], p = JSON.parse(fs.readFileSync(f));
  p.version = process.argv[2];
  p.optionalDependencies = JSON.parse("{" + process.argv[3].replace(/,$/, "") + "}");
  fs.writeFileSync(f, JSON.stringify(p, null, 2) + "\n");
' "$dist/linssi/package.json" "$version" "$optional"
echo "packages in $dist"
