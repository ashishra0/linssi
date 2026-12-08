#!/bin/sh
# Retakes the README's images with Linssi itself, from the demo app in
# site/demo. Run from anywhere:  sh scripts/readme-shots.sh
set -eu

root="$(cd "$(dirname "$0")/.." && pwd)"
out="$root/docs/assets/readme"
bin=$(mktemp -d)/linssi
(cd "$root" && go build -o "$bin" ./cmd/linssi)

python3 -I -m http.server 3000 --bind 127.0.0.1 --directory "$root/site" >/dev/null 2>&1 &
server=$!
trap 'kill $server' EXIT
sleep 1

app=localhost:3000/demo/billing/
mkdir -p "$out"

# The upgrade flow, as one call: open the dialog, choose a plan, fill it in.
upgrade() {
  "$bin" "$@" --click 'text=Upgrade' --click 'text=Business' \
    --step '{"do":"select","text":"Seats","value":"10"}' \
    --click 'text=Billing email' --type 'ada@northwind.dev' "$app"
}

upgrade --freeze --scale 1 --format webp -o "$out/hero.webp"
upgrade --freeze --selector dialog --padding 32 -o "$out/steps.png"
"$bin" --selector '#plan' --padding 24 -o "$out/element.png" "$app"
"$bin" --full --scale 1 --format webp -o "$out/full.webp" "$app"

# The logo: the lighthouse and its beam, cut from the site's hero art.
sips --cropToHeightWidth 400 1040 --cropOffset 380 0 "$root/site/art/hero.png" --out "$out/logo.png" >/dev/null
