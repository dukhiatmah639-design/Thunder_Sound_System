import xml.etree.ElementTree as E
m=E.parse('../Modes.xml').getroot()
with open('params.h','w') as f:
 for i,x in enumerate(m):
  print('#if MODE ==',i,file=f)
  for label,key in [('DIALOG','dialog-enhancer'),('LEVEL','volume-leveler'),('EQ','ieq')]:
   print('#define',label,int(x.get(key+'-amount'))*int(x.get(key+'-enable')),file=f)
  print('#define SPACE',x.get('surround-decoder-enable'),file=f)
  print('#define WIDTH',x.get('surround-boost'),file=f)
  print('#endif',file=f)
