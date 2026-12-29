#!/bin/sh
set -eu
cd "$(dirname "$0")"
python tuning.py
i=0
for mode in Game Movie Music Voice Auto IEM; do
 python -m ziglang cc -target x86_64-windows-gnu -O3 -fno-math-errno -ffp-contract=fast -g0 -DMODE=$i -shared thunder.c adapter.c -o Thunder24$mode.dll
 i=$((i+1))
done
python -m ziglang cc -target x86_64-windows-gnu -O3 -fno-math-errno -ffp-contract=fast -g0 -municode thunder.c render.c -o ../../ThunderRender.exe
python -m ziglang cc -target x86_64-windows-gnu -DMODE=6 -O3 -fno-math-errno -ffp-contract=fast -g0 -shared virtual.c adapter.c -o Thunder241Virtual.dll
