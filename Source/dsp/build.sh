set -e
for name in Gentle Full; do
 v=1.58f
 if [ "$name" = Full ]; then v=2.24f; fi
 python -m ziglang cc -target x86_64-windows-gnu -O2 -g0 -shared -DMAXGAIN=$v level.c -o WaveLevel3$name.dll
done
python -m ziglang cc -target x86_64-windows-gnu -O2 -g0 -shared lift.c -o WaveLevel3Lift.dll
