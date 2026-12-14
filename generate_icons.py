from pathlib import Path
from PIL import Image, ImageDraw, ImageFont
import struct
root=Path(__file__).parent/'icons';root.mkdir(parents=True,exist_ok=True)
colors={'on':('#22A069','H'),'off':('#277DCE','H'),'warn':('#DE902B','!'),'pause':('#858B96','Ⅱ'),'start':('#9399A2','?')}
font='/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf'
for name,(color,txt) in colors.items():
 im=Image.new('RGBA',(32,32),(0,0,0,0));d=ImageDraw.Draw(im)
 d.ellipse((1,1,30,30),fill=color,outline='#E7E7E7',width=1)
 ft=ImageFont.truetype(font,19 if txt!='Ⅱ' else 17)
 d.text((16,15),txt,font=ft,anchor='mm',fill='white',stroke_width=0)
 # DIB, BGRA bottom up plus opaque AND mask pixels
 head=struct.pack('<IiiHHIIiiII',40,32,64,1,32,0,32*32*4,0,0,0,0)
 raw=b''.join(bytes((b,g,r,a)) for y in range(31,-1,-1) for x in range(32) for (r,g,b,a) in [im.getpixel((x,y))])
 mask=b''.join(bytes([sum((1<<(7-n)) if im.getpixel((byteidx*8+n,y))[3]<128 else 0 for n in range(8)) for byteidx in range(4)]) for y in range(31,-1,-1))
 (root/f'{name}.bin').write_bytes(head+raw+mask)
 im.save(root/f'{name}.png')
 print(name,len(head+raw+mask))
