set -e
python params.py
for i in 0 1 2 3 4; do
 python -m ziglang cc -target x86_64-windows-gnu -DMODE=$i -O2 -g0 -shared profile.c -o Thunder12$i.dll
done
