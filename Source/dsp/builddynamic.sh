#!/bin/sh
set -eu
cd "$(dirname "$0")"
for m in 7 8; do
 python -m ziglang cc -target x86_64-windows-gnu -DMODE=$m -O3 -fno-math-errno -ffp-contract=fast -g0 -shared dynamic.c dynamic_adapter.c -o Thunder24Dynamic$m.dll
done
python -m ziglang cc -target x86_64-windows-gnu -DGENTLE -DMODE=8 -O3 -fno-math-errno -ffp-contract=fast -g0 -shared gentle.c dynamic_adapter.c -o Thunder24Gentle.dll
