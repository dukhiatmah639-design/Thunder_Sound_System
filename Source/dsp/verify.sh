#!/bin/sh
set -eu
cd "$(dirname "$0")"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cc -std=c11 -O2 verify.c -lm -o "$tmp/test"
"$tmp/test"
for m in 0 1 2 3 4 5; do
 cc -std=c11 -DMODE=$m -O2 verify_adapter.c thunder.c -lm -o "$tmp/host"
 "$tmp/host"
done
cc -std=c11 -O2 thunder.c render.c -lm -o "$tmp/render"
python verify_render.py "$tmp/render"
cc -O2 testvirtual.c -lm -o "$tmp/virtual"
"$tmp/virtual"
cc -std=c11 -O2 testdynamic.c -lm -o "$tmp/new"
"$tmp/new"
for m in 7 8; do
 cc -std=c11 -O2 -DMODE=$m verify_dynamic.c dynamic.c -lm -o "$tmp/host"
 "$tmp/host"
done
cc -std=c11 -O2 -DMODE=8 -DGENTLE verify_dynamic.c gentle.c -lm -o "$tmp/host"
"$tmp/host"
sed 's/"dynamic.c"/"gentle.c"/;s/165:78/165:92/g' testdynamic.c > "$tmp/gentle_test.c"
cc -I. -std=c11 -O2 "$tmp/gentle_test.c" -lm -o "$tmp/gentle"
"$tmp/gentle"
