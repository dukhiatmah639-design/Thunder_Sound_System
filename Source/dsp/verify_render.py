"""Generate temporary test inputs, exercise offline conversion, then clean up."""
import wave, tempfile, subprocess, sys, math
from pathlib import Path
exe=str(Path(sys.argv[1]).resolve())
def run(p,mode,ok=True):
 t=subprocess.run([exe,str(p),mode],stdout=subprocess.PIPE)
 assert (t.returncode==0)==ok, t.stdout
with tempfile.TemporaryDirectory() as d:
 for size in (2,3,4):
  for chan in (1,2):
   p=Path(d)/f'Test stereo {size} {chan} Ω.wav'
   with wave.open(str(p),'wb') as w:
    w.setparams((chan,size,44100,0,'NONE','NONE'))
    a=bytes().join(int(.16*math.sin(.08*i)*(2**(size*8-1))).to_bytes(size,'little',signed=True)*chan for i in range(13117))
    w.writeframes(a)
   orig=p.read_bytes()
   for mode in ('game','movie','music','voice','auto','iem'):
    run(p,mode)
    f=Path(str(p)+'.Thunder-'+mode+'.wav')
    with wave.open(str(f),'rb') as w:
     assert w.getparams()[:4]==(2,3,44100,13117)
     assert any(w.readframes(13117))
    kept=f.read_bytes()
    run(p,mode,False);assert kept==f.read_bytes() and orig==p.read_bytes()
   bad=Path(d)/'bad.wav';bad.write_bytes(orig[:-100]);run(bad,'auto',False)
   assert not Path(str(bad)+'.Thunder-auto.wav').exists()
print('36 offline conversion cases passed, including non-overwrite and truncated input checks.')
