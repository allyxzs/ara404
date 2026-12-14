#!/usr/bin/env python3
"""Gera assets/demo.gif e assets/print.png (820x460) do ARA 404 Desbaste.

Cena: caderno de poda de pomar — árvore à esquerda com fitas laranja
nos galhos secos, ficha de resultados à direita. Valores reais da demo:
7 arquivos, 59 linhas, 9 símbolos, 5 mortos, 1 duplicado, 3 órfãos.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
W, H = 820, 460
PAPEL = (247, 241, 223)
CARTAO = (255, 253, 244)
TINTA = (60, 47, 29)
VERDE = (74, 107, 47)
VERDE2 = (122, 154, 78)
MADEIRA = (138, 90, 51)
FITA = (228, 87, 46)
AMBAR = (201, 138, 45)
LINHA = (216, 201, 163)
CINZA = (107, 90, 62)


def fonte(tamanho, negrito=False, mono=False):
    candidatos = []
    if mono:
        candidatos = ["/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"]
    elif negrito:
        candidatos = ["/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf",
                      "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"]
    else:
        candidatos = ["/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
                      "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]
    for caminho in candidatos:
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def fita(d, x, y, angulo=-24, cor=FITA):
    """Tira de fita adesiva marcando um galho seco."""
    comp, alt = 34, 13
    a = math.radians(angulo)
    dx, dy = math.cos(a) * comp / 2, math.sin(a) * comp / 2
    px, py = -math.sin(a) * alt / 2, math.cos(a) * alt / 2
    pontos = [(x - dx - px, y - dy - py), (x + dx - px, y + dy - py),
              (x + dx + px, y + dy + py), (x - dx + px, y - dy + py)]
    d.polygon(pontos, fill=cor)


def arvore(d, fase):
    """Macieira do pomar; fase 0..1 faz as fitas aparecerem."""
    # chão e cerca
    d.line([(30, 408), (300, 408)], fill=VERDE, width=4)
    for x in range(36, 300, 44):
        d.line([(x, 392), (x, 414)], fill=MADEIRA, width=5)
    d.line([(30, 400), (300, 400)], fill=MADEIRA, width=3)
    # tronco e galhos
    d.line([(165, 408), (160, 300), (165, 190)], fill=MADEIRA, width=13)
    galhos = [((163, 300), (95, 225)), ((164, 255), (235, 185)),
              ((165, 215), (105, 140)), ((165, 190), (225, 115)),
              ((165, 190), (165, 105))]
    for a, b in galhos:
        d.line([a, b], fill=MADEIRA, width=8)
    # copa: folhas em cachos
    cachos = [(95, 215, 46), (235, 175, 50), (105, 130, 44),
              (228, 105, 46), (165, 92, 52), (165, 160, 40)]
    for i, (cx, cy, r) in enumerate(cachos):
        cor = VERDE if i % 2 else VERDE2
        for ox, oy, rr in [(-r // 2, 6, r * 2 // 3), (r // 2, 4, r * 2 // 3), (0, -r // 3, r * 3 // 4)]:
            d.ellipse([cx + ox - rr, cy + oy - rr, cx + ox + rr, cy + oy + rr], fill=cor)
    # maçãs
    for x, y in [(120, 180), (205, 140), (160, 120), (245, 200), (90, 250)]:
        d.ellipse([x - 7, y - 7, x + 7, y + 7], fill=(178, 52, 40))
    # galho seco à direita, sem folhas, com fita
    d.line([(164, 330), (262, 285)], fill=(169, 124, 80), width=7)
    d.line([(225, 303), (258, 262)], fill=(169, 124, 80), width=5)
    if fase > 0.25:
        fita(d, 238, 296, -24)
    if fase > 0.55:
        fita(d, 108, 238, -30)
    if fase > 0.8:
        fita(d, 222, 128, 22)


def ficha(d, fase):
    x0 = 330
    d.rounded_rectangle([x0, 36, 786, 424], radius=8, fill=CARTAO, outline=LINHA, width=2)
    d.text((x0 + 24, 54), "ARA 404 Desbaste", font=fonte(30, negrito=True), fill=TINTA)
    d.text((x0 + 24, 92), "Marcar antes de podar", font=fonte(17), fill=VERDE)
    d.line([(x0 + 24, 122), (762, 122)], fill=LINHA, width=2)
    d.text((x0 + 24, 132), "exemplo · 7 arquivos · 59 linhas · 9 símbolos",
           font=fonte(13, mono=True), fill=CINZA)

    cartoes = [("5", "galhos secos", FITA), ("1", "duplicado · 8 linhas", AMBAR),
               ("3", "arquivos órfãos", MADEIRA)]
    for i, (valor, rotulo, cor) in enumerate(cartoes):
        cx = x0 + 24 + i * 140
        d.rounded_rectangle([cx, 162, cx + 128, 232], radius=6, fill=PAPEL, outline=LINHA)
        d.rectangle([cx, 162, cx + 128, 170], fill=cor)
        d.text((cx + 14, 178), valor, font=fonte(34, negrito=True), fill=TINTA)
        d.text((cx + 14, 216), rotulo, font=fonte(12), fill=CINZA)

    linhas = [
        ("colheita.go:18", "galhoSecoGo — sem referência", FITA),
        ("app.js:5", "podaAntiga — sem referência", FITA),
        ("colheita.go:4 = copia.go:4", "bloco de 8 linhas · hash e16c4d0aa6f4", AMBAR),
        ("solto.js · orfa.py · copia.go", "órfãos: ninguém os alcança", MADEIRA),
    ]
    y = 246
    visiveis = 1 + int(fase * len(linhas))
    for i, (local, desc, cor) in enumerate(linhas):
        if i >= visiveis:
            break
        fita(d, x0 + 30, y + 12, -24, cor)
        d.text((x0 + 58, y), local, font=fonte(14, mono=True), fill=TINTA)
        d.text((x0 + 58, y + 20), desc, font=fonte(13), fill=CINZA)
        y += 38
    d.text((x0 + 24, 402), "só leitura · nada é apagado · 127.0.0.1:4040",
           font=fonte(13), fill=VERDE)


def quadro(fase):
    img = Image.new("RGB", (W, H), PAPEL)
    d = ImageDraw.Draw(img)
    # pauta discreta do caderno
    for y in range(28, H, 28):
        d.line([(0, y), (W, y)], fill=(238, 229, 203), width=1)
    arvore(d, fase)
    ficha(d, fase)
    return img


def main():
    assets = os.path.join(RAIZ, "assets")
    os.makedirs(assets, exist_ok=True)
    quadros = [quadro(f / 11) for f in range(12)]
    quadros[0].save(os.path.join(assets, "demo.gif"), save_all=True,
                    append_images=quadros[1:] + [quadros[-1]] * 6,
                    duration=180, loop=0)
    quadro(1.0).save(os.path.join(assets, "print.png"))
    print("assets/demo.gif e assets/print.png gerados (820x460)")


if __name__ == "__main__":
    main()
