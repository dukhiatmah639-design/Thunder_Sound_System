import xml.etree.ElementTree as E,sys
root=E.parse(sys.argv[1]).find('endpoint')
out=E.Element('ThunderModes')
keys='dialog-enhancer-enable dialog-enhancer-amount ieq-enable ieq-amount volume-leveler-enable volume-leveler-amount surround-decoder-enable surround-boost output-mode-partial-height-virtualizer-enable'.split()
for i,name in enumerate(['game_shooter','movie','music','voice','dynamic']):
 p=root.find("profile[@type='%s']"%name)
 a={k:p.find('.//'+k).get('value') for k in keys}
 E.SubElement(out,'mode',name=name,**a)
E.indent(out);E.ElementTree(out).write('../Modes.xml')
