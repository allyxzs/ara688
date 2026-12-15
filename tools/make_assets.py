#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif com PIL.

Cena: a estação meteorológica caseira da UI — tábua de madeira,
relógio, barômetro, termômetro e a fileira de pinos de gatilho.
No GIF o ponteiro avança e os pinos acendem um a um (dados da demo).
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
L, A = 960, 540


def fonte(tamanho, negrito=False):
    nome = "DejaVuSerif-Bold.ttf" if negrito else "DejaVuSerif.ttf"
    caminho = "/usr/share/fonts/truetype/dejavu/" + nome
    if os.path.exists(caminho):
        return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def cena(quadro=11):
    """quadro 0..11: progresso da animação (11 = cena completa)."""
    img = Image.new("RGB", (L, A), (46, 31, 18))
    dr = ImageDraw.Draw(img)
    # tábua
    dr.rounded_rectangle([26, 22, L - 26, A - 22], 20, fill=(122, 78, 43),
                         outline=(93, 58, 30), width=5)
    for x in range(120, L - 60, 118):
        dr.line([(x, 30), (x, A - 30)], fill=(111, 69, 37), width=2)
    # placa
    dr.rounded_rectangle([230, 42, 730, 118], 12, fill=(244, 234, 210),
                         outline=(93, 58, 30), width=3)
    dr.text((480, 66), "ARA 688 · Gatilhos Contextuais", font=fonte(27, True),
            fill=(58, 38, 18), anchor="mm")
    dr.text((480, 97), "estação meteorológica caseira", font=fonte(17),
            fill=(122, 92, 61), anchor="mm")

    # relógio (ponteiros avançam com o quadro: 06:00 -> 07:10)
    cx, cy, r = 205, 262, 104
    dr.ellipse([cx - r, cy - r, cx + r, cy + r], fill=(247, 239, 219),
               outline=(74, 47, 24), width=10)
    for i in range(12):
        a = i * math.pi / 6
        r1, r2 = 86, 70 if i % 3 == 0 else 78
        dr.line([(cx + r1 * math.sin(a), cy - r1 * math.cos(a)),
                 (cx + r2 * math.sin(a), cy - r2 * math.cos(a))],
                fill=(74, 47, 24), width=4 if i % 3 == 0 else 2)
    minutos = 360 + quadro * 70 / 11
    ah = (minutos % 720) / 720 * 2 * math.pi
    am = (minutos % 60) / 60 * 2 * math.pi
    dr.line([(cx, cy), (cx + 54 * math.sin(ah), cy - 54 * math.cos(ah))],
            fill=(58, 38, 18), width=8)
    dr.line([(cx, cy), (cx + 78 * math.sin(am), cy - 78 * math.cos(am))],
            fill=(179, 84, 46), width=5)
    dr.ellipse([cx - 8, cy - 8, cx + 8, cy + 8], fill=(138, 90, 51),
               outline=(74, 47, 24), width=2)
    dr.text((cx, cy + 52), "07:10", font=fonte(20, True), fill=(74, 47, 24), anchor="mm")
    dr.text((cx, cy + r + 24), "RELÓGIO", font=fonte(15, True),
            fill=(244, 234, 210), anchor="mm")

    # barômetro (agulha desliza para "chuva")
    cx, cy, r = 480, 262, 104
    dr.ellipse([cx - r, cy - r, cx + r, cy + r], fill=(247, 239, 219),
               outline=(74, 47, 24), width=10)
    dr.text((cx - 62, cy - 18), "chuva", font=fonte(15), fill=(74, 47, 24), anchor="mm")
    dr.text((cx, cy - 66), "variável", font=fonte(15), fill=(74, 47, 24), anchor="mm")
    dr.text((cx + 58, cy - 18), "bom tempo", font=fonte(15), fill=(74, 47, 24), anchor="mm")
    ang = math.radians(55 - quadro / 11 * 95)  # termina apontando chuva
    dr.line([(cx, cy + 34), (cx - 74 * math.sin(ang) * -1, cy + 34 - 74 * math.cos(ang))],
            fill=(179, 84, 46), width=5)
    dr.ellipse([cx - 8, cy + 26, cx + 8, cy + 42], fill=(138, 90, 51),
               outline=(74, 47, 24), width=2)
    dr.text((cx, cy + 72), "6 mm de chuva", font=fonte(17, True),
            fill=(74, 47, 24), anchor="mm")
    dr.text((cx, cy + r + 24), "BARÔMETRO", font=fonte(15, True),
            fill=(244, 234, 210), anchor="mm")

    # termômetro (coluna sobe até 18 °C)
    x = 735
    dr.rounded_rectangle([x - 42, 158, x + 42, 366], 42, fill=(247, 239, 219),
                         outline=(74, 47, 24), width=6)
    dr.rounded_rectangle([x - 7, 182, x + 7, 330], 7, fill=(229, 215, 184),
                         outline=(185, 155, 107), width=1)
    altura = 20 + quadro / 11 * 62
    dr.rectangle([x - 4, 330 - altura, x + 4, 330], fill=(179, 84, 46))
    dr.ellipse([x - 19, 322, x + 19, 360], fill=(179, 84, 46),
               outline=(138, 90, 51), width=3)
    dr.text((x, 341), "18°", font=fonte(13, True), fill=(251, 244, 223), anchor="mm")
    for rotulo, y in (("40°", 190), ("20°", 252), ("0°", 314)):
        dr.text((x + 16, y), rotulo, font=fonte(13), fill=(74, 47, 24))
    dr.text((x, 390), "TERMÔMETRO", font=fonte(15, True),
            fill=(244, 234, 210), anchor="mm")

    # fileira de pinos: as 3 regras que disparam acendem em sequência
    regras = [("Sair na chuva", True), ("Manhã fria", True),
              ("Antes do trabalho", True), ("Dia de sol", False),
              ("Casa vazia", False)]
    dr.rounded_rectangle([70, 428, L - 70, 498], 12, fill=(244, 234, 210),
                         outline=(93, 58, 30), width=3)
    for i, (nome, disparou) in enumerate(regras):
        px = 150 + i * 170
        aceso = disparou and quadro >= 4 + i * 3
        cor = (232, 161, 58) if aceso else (229, 215, 184)
        if aceso:
            dr.ellipse([px - 21, 442, px + 21, 484], outline=(232, 161, 58), width=3)
        dr.ellipse([px - 13, 450, px + 13, 476], fill=cor,
                   outline=(138, 90, 51), width=2)
        if aceso:
            dr.text((px, 463), "⚡", font=fonte(15, True), fill=(58, 38, 18), anchor="mm")
        dr.text((px, 490), nome, font=fonte(13), fill=(74, 47, 24), anchor="mm")
    return img


def main():
    assets = os.path.join(RAIZ, "assets")
    os.makedirs(assets, exist_ok=True)
    cena(11).save(os.path.join(assets, "print.png"))
    quadros = [cena(i).resize((720, 405)) for i in range(12)]
    quadros[0].save(os.path.join(assets, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets gerados: print.png, demo.gif")


if __name__ == "__main__":
    main()
