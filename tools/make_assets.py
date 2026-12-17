#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic)."""
import math, os
from PIL import Image, ImageDraw, ImageFont
ROOT=os.path.join(os.path.dirname(os.path.abspath(__file__)),"..")
def font(s,b=False):
    p="/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if b else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p,s) if os.path.exists(p) else ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2],16) for i in (1,3,5))
def frame(t=0.0):
    W,H=1200,750; img=Image.new("RGB",(W,H),BG); d=ImageDraw.Draw(img,"RGBA")
    for y in range(H):
        d.line([(0,y),(W,y)],fill=tuple(int(BG[i]+(BG2[i]-BG[i])*y/H) for i in range(3)))
    for cx,cy,r,col in GLOWS: d.ellipse([cx-r,cy-r,cx+r,cy+r],fill=hx(col)+(42,))
    d.rounded_rectangle([48,34,640,92],28,fill=(255,255,255,18),outline=(255,255,255,50))
    d.text((72,49),TITLE,font=font(25,True),fill=(255,250,240))
    for i,lab in enumerate(["EN","PT","ES"]):
        x=930+i*72; d.rounded_rectangle([x,34,x+60,92],28,fill=hx(ACCENT) if i==0 else (255,255,255,20))
        d.text((x+16,50),lab,font=font(20,True),fill=(20,14,6) if i==0 else (240,235,225))
    d.text((52,112),HEADLINE,font=font(31,True),fill=(255,252,246))
    hero(d,t)
    for i,(lab,val) in enumerate(CARDS):
        y=180+i*132; d.rounded_rectangle([790,y,1152,y+112],28,fill=(255,255,255,18),outline=(255,255,255,48))
        d.text((818,y+18),lab,font=font(18,True),fill=hx(ACCENT)); d.text((818,y+48),val,font=font(36,True),fill=(255,255,255))
    return img

BG=(23,16,6); BG2=(46,29,8); ACCENT="#fbbf24"; TITLE="ARA 1300 · Local History Curator"; HEADLINE="Sepia archive · timeline 1887-2011"
GLOWS=[(120,90,260,"#92400e"),(1080,640,280,"#78350f")]
CARDS=[("ITEMS / ITENS","8"),("SPAN / AMPLITUDE","124 yrs"),("URGENT / URGENTES","3")]
def hero(d,t):
    d.rounded_rectangle([48,170,752,692],32,fill=(255,244,214,16),outline=(253,230,138,90),width=2)
    d.line([(92,430),(708,430)],fill=hx("#f59e0b"),width=6)
    items=[(1887,"Ata 1887",26),(1903,"Sino",18),(1924,"Estação",24),(1952,"Mapa",19),(1965,"Foto aérea",20),(1978,"Depoimento",27),(1998,"Cartaz",16),(2011,"Vídeo",22)]
    for i,(yr,lab,r) in enumerate(items):
        x=92+(yr-1887)/124*616; up=i%2==0
        d.line([(x,430),(x,430-84 if up else 430+84)],fill=hx("#d97706"),width=3)
        d.ellipse([x-r,430-r,x+r,430+r],fill=hx(ACCENT if i%2 else "#d97706"),outline=(255,247,230),width=3)
        ty=430-138 if up else 430+96
        d.text((x-52,ty),str(yr),font=font(22,True),fill=hx("#fde68a"))
        d.text((x-52,ty+28),lab,font=font(17),fill=(231,211,172))
    sx=92+int(616*t); d.ellipse([sx-8,422,sx+8,438],fill=(255,255,255))
    d.text((84,612),"1887 ———————— 2011",font=font(24,True),fill=hx("#fde68a"))

def main():
    os.makedirs(os.path.join(ROOT,"assets"),exist_ok=True)
    frame(0.35).save(os.path.join(ROOT,"assets","print.png"))
    fr=[frame(i/11) for i in range(12)]
    fr[0].save(os.path.join(ROOT,"assets","demo.gif"),save_all=True,append_images=fr[1:],duration=140,loop=0)
    print("assets ok")
if __name__=="__main__": main()
