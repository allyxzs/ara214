#!/usr/bin/env python3
"""Gera print.png/demo.gif (PIL) refletindo a UI: roxo vidro, agenda em
blocos, confirmados em número grande."""
import os
from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
W, H = 1200, 750
TXT, MUT = (245,243,255), (183,168,224)

def fonte(tam, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans%s.ttf" % ("-Bold" if bold else "")
    return ImageFont.truetype(p, tam) if os.path.exists(p) else ImageFont.load_default()

EVS = [("08:00","19/12 · 180 min","Mutirão da horta comunitária","presencial · quase-cheio",85,(245,158,11)),
       ("19:30","19/12 · 90 min","Clube de leitura — capítulo final","online · lotado",100,(52,211,153)),
       ("10:00","20/12 · 240 min","Feira de trocas de fim de ano","presencial · aberto",72,(167,139,250)),
       ("19:00","22/12 · 120 min","Assembleia de planejamento 2027","hibrido · excedido",105,(251,113,133)),
       ("20:00","23/12 · 120 min","Sarau de poesia aberta","presencial · aberto",42,(167,139,250))]

def quadro(total=248, destaque=0):
    img = Image.new("RGB", (W, H), (18,8,38)); d = ImageDraw.Draw(img, "RGBA")
    for cx, cy, cor in [(120,0,(76,29,149)), (1150,30,(112,26,117))]:
        for i in range(260):
            d.ellipse([cx-340+i, cy-300+i, cx+340-i, cy+300-i], fill=cor+(2,))
    d.text((44,34), "ARA 214 · Eventos Comunitários", font=fonte(36,True), fill=TXT)
    d.text((44,84), "Associação do Bairro Girassol (fictícia) · referência 2026-12-16", font=fonte(18), fill=MUT)
    for i,f in enumerate(["todos","presencial","online","hibrido"]):
        x = 800+i*96
        d.rounded_rectangle([x,36,x+88,74],19, fill=(139,92,246) if i==0 else (255,255,255,22),
                            outline=(255,255,255,45))
        d.text((x+44,55), f, font=fonte(14,True), fill=TXT, anchor="mm")
    d.rounded_rectangle([44,126,400,706],24, fill=(255,255,255,18), outline=(255,255,255,42))
    d.text((72,150), "confirmados no total", font=fonte(18), fill=MUT)
    d.text((68,182), str(total), font=fonte(118,True), fill=(216,180,254))
    d.text((72,322), "6 evento(s) · 12 na lista de espera", font=fonte(17), fill=MUT)
    d.text((72,372), "Próximo encontro", font=fonte(18,True), fill=TXT)
    d.text((72,400), "Mutirão da horta", font=fonte(18), fill=TXT)
    d.text((72,426), "19/12 às 08:00 (presencial)", font=fonte(16), fill=MUT)
    d.rounded_rectangle([72,478,372,560],16, fill=(245,158,11,26), outline=(245,158,11,120))
    d.text((90,494), "⚠ Conflito: Feira de trocas", font=fonte(16,True), fill=(252,211,77))
    d.text((90,520), "sobrepõe Oficina de compostagem", font=fonte(15), fill=(252,211,77))
    d.rounded_rectangle([424,126,1156,706],24, fill=(255,255,255,15), outline=(255,255,255,42))
    d.text((452,146), "Agenda em blocos", font=fonte(24,True), fill=TXT)
    for i,(hora,dia,titulo,meta,pct,cor) in enumerate(EVS):
        y = 196+i*100
        d.text((540,y+6), hora, font=fonte(22,True), fill=(221,214,254), anchor="ra")
        d.text((540,y+38), dia, font=fonte(13), fill=MUT, anchor="ra")
        sel = i == destaque
        d.rounded_rectangle([560,y,1128,y+86],18, fill=(255,255,255,26 if sel else 14),
                            outline=cor if sel else (255,255,255,36), width=3 if sel else 1)
        d.rounded_rectangle([560,y,568,y+86],4, fill=cor)
        d.text((588,y+12), titulo, font=fonte(19,True), fill=TXT)
        d.text((588,y+42), meta, font=fonte(15), fill=MUT)
        d.rounded_rectangle([588,y+64,1030,y+76],6, fill=(255,255,255,30))
        d.rounded_rectangle([588,y+64,588+int(442*min(100,pct)/100),y+76],6, fill=(192,132,252))
        d.text((1108,y+58), f"{pct}%", font=fonte(17,True), fill=cor, anchor="ra")
    return img

os.makedirs(os.path.join(RAIZ,"assets"), exist_ok=True)
quadro().save(os.path.join(RAIZ,"assets","print.png"))
qs = [quadro(248, i) for i in range(5)]
qs[0].save(os.path.join(RAIZ,"assets","demo.gif"), save_all=True,
           append_images=qs[1:]+[qs[0]], duration=900, loop=0)
print("print.png e demo.gif gerados")
