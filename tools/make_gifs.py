#!/usr/bin/env python3
"""Gera assets/demo.gif e assets/print.png (820x460) do ARA 404 Desbaste.

Cena: pomar em poda — céu claro em degradê, árvore desenhada à mão no
centro, galhos secos nus marcados com fita vermelha e etiqueta de
papel amarrada com barbante (nomes reais da demo), tesoura de poda
encostada no tronco, placa e cerca de madeira. Valores reais da demo:
7 arquivos, 59 linhas, 9 símbolos, 5 mortos, 1 duplicado, 3 órfãos.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
W, H = 820, 460
TINTA = (51, 36, 15)
VERDE = (63, 101, 38)
VERDE2 = (127, 174, 86)
MADEIRA = (124, 74, 33)
MADEIRA2 = (154, 101, 53)
MADEIRA3 = (93, 55, 23)
FITA = (193, 39, 45)
FITA_ESCURA = (125, 20, 26)
PAPEL = (255, 248, 226)
BARBANTE = (138, 109, 59)
SECO = (176, 154, 122)

# Galhos secos da demo, na ordem em que as fitas são amarradas:
# (ponta do galho seco, nome real do símbolo morto)
MORTOS = [
    ((652, 104), "galhoSecoGo"),
    ((168, 124), "podaAntiga"),
    ((476, 42), "colheitaCopiada"),
    ((238, 296), "muda_abandonada"),
    ((600, 306), "enxertoEsquecido"),
]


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


def ceu(img):
    """Degradê suave de céu claro até o verde do pomar."""
    topo, meio, base = (168, 216, 238), (234, 247, 220), (207, 227, 164)
    d = ImageDraw.Draw(img)
    for y in range(H):
        t = y / H
        if t < 0.62:
            u = t / 0.62
            cor = tuple(int(topo[i] + (meio[i] - topo[i]) * u) for i in range(3))
        else:
            u = (t - 0.62) / 0.38
            cor = tuple(int(meio[i] + (base[i] - meio[i]) * u) for i in range(3))
        d.line([(0, y), (W, y)], fill=cor)
    # sol e nuvens
    d.ellipse([716, 22, 782, 88], fill=(255, 229, 138))
    d.ellipse([728, 34, 770, 76], fill=(255, 239, 170))
    for cx, cy, r in [(96, 54, 30), (132, 44, 38), (170, 56, 26),
                      (640, 66, 22), (668, 58, 28)]:
        d.ellipse([cx - r, cy - r * 2 // 3, cx + r, cy + r * 2 // 3],
                  fill=(255, 255, 255))


def fundo(d):
    """Morros, fileiras do pomar, cerca de madeira e grama."""
    d.ellipse([-220, 330, 380, 500], fill=(181, 214, 140))
    d.ellipse([470, 336, 1040, 506], fill=(168, 204, 126))
    for cx, cy, r in [(70, 352, 34), (168, 368, 27), (664, 368, 27), (756, 350, 35)]:
        d.line([(cx, cy + r - 6), (cx, cy + r + 26)], fill=MADEIRA, width=8)
        d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=(127, 174, 86))
    d.line([(0, 398), (W, 398)], fill=(138, 90, 43), width=7)
    d.line([(0, 420), (W, 420)], fill=(138, 90, 43), width=6)
    for x in (36, 150, 646, 760):
        d.polygon([(x, 384), (x + 10, 370), (x + 20, 384), (x + 20, 440), (x, 440)],
                  fill=MADEIRA2, outline=MADEIRA3)
    d.polygon([(0, 424), (W, 424), (W, H), (0, H)], fill=(134, 180, 92))
    for x in (90, 210, 610, 724):
        for dx in (-7, 0, 7):
            d.line([(x + dx, 448), (x + dx * 2, 432)], fill=(93, 138, 56), width=3)


def arvore(d):
    """Macieira central: tronco, copa em cachos, maçãs e galhos secos."""
    cx = 410
    # escada encostada à esquerda
    d.line([(306, 436), (372, 238)], fill=(168, 116, 58), width=8)
    d.line([(342, 438), (404, 246)], fill=(168, 116, 58), width=8)
    for t in (0.18, 0.42, 0.66, 0.88):
        x1, y1 = 306 + 66 * t, 436 - 198 * t
        x2, y2 = 342 + 62 * t, 438 - 192 * t
        d.line([(x1, y1), (x2, y2)], fill=(138, 90, 43), width=6)
    # galhos vivos
    for destino, largura in [((292, 168), 17), ((528, 158), 17),
                             ((356, 104), 14), ((478, 98), 14), ((410, 88), 15)]:
        d.line([(cx, 262), destino], fill=(110, 69, 29), width=largura)
    # tronco com casca e raízes
    d.polygon([(392, 442), (400, 258), (420, 258), (430, 442)], fill=MADEIRA)
    d.line([(396, 440), (366, 450)], fill=MADEIRA3, width=9)
    d.line([(426, 440), (458, 450)], fill=MADEIRA3, width=9)
    for x in (404, 414):
        d.line([(x, 428), (x - 2, 300)], fill=MADEIRA3, width=3)
    # copa
    cachos = [(268, 158, 96, 68, (93, 138, 56)), (552, 150, 100, 70, (93, 138, 56)),
              (352, 96, 96, 64, (109, 156, 66)), (478, 90, 94, 62, (109, 156, 66)),
              (410, 132, 112, 78, VERDE2), (322, 216, 82, 54, (109, 156, 66)),
              (502, 210, 84, 54, (109, 156, 66)), (410, 196, 96, 60, (134, 180, 92))]
    for ex, ey, rx, ry, cor in cachos:
        d.ellipse([ex - rx, ey - ry, ex + rx, ey + ry], fill=cor)
    for x, y in [(322, 176), (410, 112), (500, 168), (452, 218), (362, 238),
                 (576, 118), (252, 124)]:
        d.ellipse([x - 10, y - 10, x + 10, y + 10], fill=FITA)
        d.ellipse([x - 5, y - 6, x, y - 1], fill=(255, 217, 212))
    # galhos secos: nus e pálidos, espetando para fora da copa
    secos = [((512, 190), (652, 104)), ((318, 196), (168, 124)),
             ((428, 110), (476, 42)), ((402, 300), (238, 296)),
             ((420, 312), (600, 306))]
    for a, b in secos:
        d.line([a, b], fill=SECO, width=10)
    for a, b in [((596, 134), (626, 94)), ((232, 156), (204, 112)),
                 ((452, 72), (488, 48)), ((300, 298), (272, 262)),
                 ((536, 309), (566, 274))]:
        d.line([a, b], fill=SECO, width=6)


def tesoura_e_caixote(d):
    """Tesoura de poda encostada no tronco e caixote de maçãs."""
    d.polygon([(452, 356), (438, 288), (450, 284), (458, 352)],
              fill=(207, 214, 218), outline=(125, 135, 141))
    d.polygon([(458, 356), (482, 292), (492, 298), (466, 360)],
              fill=(227, 233, 236), outline=(125, 135, 141))
    d.ellipse([450, 350, 464, 364], fill=MADEIRA3)
    d.line([(454, 360), (436, 404)], fill=FITA, width=11)
    d.line([(462, 360), (484, 402)], fill=(163, 31, 36), width=11)
    d.ellipse([424, 396, 448, 420], outline=FITA, width=7)
    d.ellipse([472, 394, 498, 418], outline=(163, 31, 36), width=7)
    d.polygon([(528, 402), (626, 402), (616, 442), (538, 442)],
              fill=(176, 124, 68), outline=MADEIRA3)
    d.line([(532, 416), (622, 416)], fill=MADEIRA, width=4)
    d.line([(536, 430), (618, 430)], fill=MADEIRA, width=4)
    for x, y in [(552, 396), (578, 390), (604, 396)]:
        d.ellipse([x - 12, y - 12, x + 12, y + 12], fill=FITA)
    d.ellipse([568, 372, 590, 382], fill=(76, 117, 44))


def fita_e_etiqueta(img, x, y, nome, inclinacao):
    """Fita vermelha amarrada no galho seco + etiqueta de papel no barbante."""
    d = ImageDraw.Draw(img)
    d.polygon([(x, y), (x - 17, y + 32), (x - 4, y + 28), (x - 1, y + 42),
               (x + 9, y + 8)], fill=FITA)
    d.polygon([(x, y), (x + 21, y + 26), (x + 8, y + 27), (x + 14, y + 40),
               (x - 2, y + 9)], fill=(163, 31, 36))
    d.ellipse([x - 7, y - 7, x + 7, y + 7], fill=FITA_ESCURA)
    # barbante até a etiqueta
    d.line([(x, y + 6), (x - 3, y + 34)], fill=BARBANTE, width=3)
    # etiqueta de papel, levemente torta como quem amarrou à mão
    f = fonte(13, mono=True)
    largura = int(d.textlength(nome, font=f)) + 22
    tag = Image.new("RGBA", (largura, 34), (0, 0, 0, 0))
    td = ImageDraw.Draw(tag)
    td.rounded_rectangle([1, 1, largura - 2, 32], radius=4, fill=PAPEL + (255,),
                         outline=(203, 178, 122, 255), width=2)
    td.rectangle([1, 1, largura - 2, 9], fill=FITA + (255,))
    td.ellipse([largura // 2 - 4, 3, largura // 2 + 4, 11],
               fill=(205, 238, 247, 255), outline=(168, 137, 79, 255))
    td.text((11, 13), nome, font=f, fill=TINTA)
    tag = tag.rotate(inclinacao, expand=True, resample=Image.BICUBIC)
    img.paste(tag, (x - tag.width // 2, y + 32), tag)


def placa(d):
    """Placa de madeira pendurada por cordas, no canto do pomar."""
    for x, dx in [(52, -10), (268, 10)]:
        d.line([(x + dx, 0), (x, 30)], fill=BARBANTE, width=3)
    d.rounded_rectangle([28, 28, 302, 104], radius=7, fill=(160, 106, 56),
                        outline=MADEIRA3, width=3)
    for y in (52, 78):
        d.line([(32, y), (298, y)], fill=(150, 98, 47), width=3)
    for x in (40, 290):
        d.ellipse([x - 4, 36, x + 4, 44], fill=(109, 109, 109))
    d.text((48, 42), "ARA 404 Desbaste", font=fonte(25, negrito=True),
           fill=(255, 243, 214))
    d.text((48, 76), "Marcar antes de podar", font=fonte(16, ),
           fill=(255, 233, 184))


def faixa_resumo(d):
    """Tábua de cerca com os valores reais da demo."""
    d.rectangle([0, 424, W, H], fill=(138, 90, 43))
    for x in range(54, W, 58):
        d.line([(x, 424), (x, H)], fill=(110, 69, 29), width=4)
    d.line([(0, 424), (W, 424)], fill=MADEIRA3, width=4)
    texto = ("7 arquivos · 59 linhas · 9 símbolos — 5 galhos secos · "
             "1 duplicado de 8 linhas · 3 órfãos")
    f = fonte(16, negrito=True)
    d.text(((W - d.textlength(texto, font=f)) / 2, 430), texto, font=f,
           fill=(255, 243, 214))


def quadro(fase):
    img = Image.new("RGB", (W, H), (168, 216, 238))
    ceu(img)
    d = ImageDraw.Draw(img)
    fundo(d)
    arvore(d)
    tesoura_e_caixote(d)
    placa(d)
    # as fitas são amarradas uma a uma, como na varredura
    visiveis = min(len(MORTOS), int(fase * (len(MORTOS) + 1)))
    for i, ((x, y), nome) in enumerate(MORTOS[:visiveis]):
        fita_e_etiqueta(img, x, y, nome, inclinacao=7 if i % 2 else -8)
    faixa_resumo(ImageDraw.Draw(img))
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
