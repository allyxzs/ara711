#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 711.

A cena é a estufa de mudas com os dados REAIS da demo (15 símbolos,
10 documentados, cobertura de 66,7%): cada prateleira é um arquivo de
exemplo/, cada vaso é um símbolo — muda alta com flor quando tem
documentação, broto pálido quando falta a etiqueta. O GIF anima o
crescimento das mudas enquanto o regador atravessa a estufa.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
LARGURA, ALTURA = 820, 460

# Dados reais da demo (`./bin/ara711 demo`), na ordem das prateleiras.
PRATELEIRAS = [
    ("exemplo/pedido.go", "66,7%", [
        ("Item", True), ("Pedido", True), ("NovoPedido", True),
        ("Adicionar", True), ("Total", False), ("formatarMoeda", False),
    ]),
    ("exemplo/estoque.py", "80,0%", [
        ("Estoque", True), ("__init__", True), ("reservar", True),
        ("liberar", False), ("nivel", True),
    ]),
    ("exemplo/carrinho.js", "50,0%", [
        ("criarCarrinho", True), ("aplicarCupom", True),
        ("fecharCompra", False), ("limparCarrinho", False),
    ]),
]

def fonte(tamanho, negrito=False):
    nome = "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"
    for pasta in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/TTF/"):
        caminho = os.path.join(pasta, nome)
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()

def folha(d, cx, cy, comp, angulo, cor):
    """Folha como losango curvo aproximado por polígono."""
    dx, dy = math.cos(angulo), math.sin(angulo)
    px, py = -dy, dx
    ponta = (cx + dx * comp, cy + dy * comp)
    meio = (cx + dx * comp * 0.5, cy + dy * comp * 0.5)
    d.polygon([(cx, cy),
               (meio[0] + px * comp * 0.28, meio[1] + py * comp * 0.28),
               ponta,
               (meio[0] - px * comp * 0.28, meio[1] - py * comp * 0.28)],
              fill=cor)

def vaso(d, cx, base_y, nome, documentado, crescimento):
    altura = (54 if documentado else 22) * crescimento
    cor_caule = (46, 125, 50) if documentado else (180, 155, 94)
    cor_folha = (67, 160, 71) if documentado else (205, 184, 119)
    topo = base_y - 34 - altura
    d.line([(cx, base_y - 32), (cx, topo + 6)], fill=cor_caule, width=5)
    folha(d, cx, topo + altura * 0.45, 26 * crescimento + 4, math.radians(215), cor_folha)
    folha(d, cx, topo + altura * 0.65, 26 * crescimento + 4, math.radians(-35), cor_folha)
    if documentado and crescimento > 0.55:
        r = 9
        d.ellipse([cx - r, topo - r, cx + r, topo + r], fill=(242, 169, 59))
        d.ellipse([cx - 4, topo - 4, cx + 4, topo + 4], fill=(255, 243, 176))
    # terra e pote de barro
    d.ellipse([cx - 30, base_y - 38, cx + 30, base_y - 28], fill=(93, 63, 32))
    d.polygon([(cx - 32, base_y - 34), (cx + 32, base_y - 34),
               (cx + 23, base_y), (cx - 23, base_y)], fill=(168, 84, 48))
    d.rectangle([cx - 35, base_y - 40, cx + 35, base_y - 31], fill=(201, 111, 69))
    # etiqueta espetada no vaso
    f = fonte(11, negrito=True)
    larg = max(58, d.textlength(nome, font=f) + 10)
    x0, y0 = cx - larg / 2, base_y - 26
    d.rectangle([x0, y0, x0 + larg, y0 + 17],
                fill=(255, 251, 233) if documentado else (246, 239, 219),
                outline=(203, 184, 119), width=1)
    d.text((cx, y0 + 8), nome, font=f, fill=(74, 58, 26), anchor="mm")

def regador(d, cx, cy, regando):
    d.polygon([(cx - 26, cy), (cx + 26, cy), (cx + 20, cy + 30), (cx - 20, cy + 30)],
              fill=(84, 130, 110))
    d.polygon([(cx + 22, cy + 6), (cx + 52, cy - 8), (cx + 56, cy - 2), (cx + 24, cy + 16)],
              fill=(70, 112, 94))
    d.arc([cx - 34, cy - 16, cx + 6, cy + 22], start=90, end=270, fill=(60, 96, 80), width=5)
    if regando:
        for i in range(5):
            x = cx + 56 + i * 7
            d.line([(x, cy + 2 + i * 3), (x + 4, cy + 20 + i * 5)],
                   fill=(90, 150, 200), width=3)

def cena(crescimento, regador_x):
    img = Image.new("RGB", (LARGURA, ALTURA), (223, 240, 220))
    d = ImageDraw.Draw(img)
    # vidros da estufa
    for x in range(20, LARGURA, 118):
        d.line([(x, 0), (x, ALTURA)], fill=(169, 200, 173), width=3)
    for y in range(0, ALTURA, 118):
        d.line([(0, y), (LARGURA, y)], fill=(185, 214, 188), width=3)
    d.rounded_rectangle([8, 8, LARGURA - 9, ALTURA - 9], radius=60,
                        outline=(76, 107, 79), width=6)
    # placa de madeira
    d.rounded_rectangle([28, 20, 560, 78], radius=10, fill=(125, 85, 46))
    d.text((44, 30), "ARA 711 — Documentação Viva", font=fonte(25, True),
           fill=(255, 247, 230))
    d.text((44, 58), "cada função é uma muda, cada doc é a etiqueta",
           font=fonte(14), fill=(255, 233, 189))
    # higrômetro da cobertura
    cx, cy, r = 730, 52, 40
    d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=(255, 253, 242),
              outline=(138, 106, 53), width=5)
    ang = math.radians(180 - 180 * 0.667 * crescimento)
    d.line([(cx, cy), (cx + 30 * math.cos(ang), cy - 30 * math.sin(ang))],
           fill=(179, 55, 42), width=4)
    d.ellipse([cx - 5, cy - 5, cx + 5, cy + 5], fill=(107, 77, 34))
    d.text((cx, cy + 20), "66,7%", font=fonte(15, True), fill=(46, 91, 42), anchor="mm")
    d.text((cx, cy + 52), "10 de 15 com etiqueta", font=fonte(12),
           fill=(60, 90, 58), anchor="mm")
    if regador_x is not None:
        regador(d, regador_x, 88, regando=True)
    # prateleiras
    for i, (arquivo, cobertura, simbolos) in enumerate(PRATELEIRAS):
        base_y = 196 + i * 108
        d.text((30, base_y - 84), arquivo, font=fonte(14, True), fill=(44, 74, 42))
        d.text((30, base_y - 64), cobertura, font=fonte(16, True), fill=(30, 91, 34))
        for j, (nome, documentado) in enumerate(simbolos):
            vaso(d, 222 + j * 102, base_y, nome, documentado, crescimento)
        d.rectangle([24, base_y, LARGURA - 24, base_y + 13], fill=(164, 116, 63))
        d.rectangle([24, base_y, LARGURA - 24, base_y + 3], fill=(190, 142, 84))
    d.text((46, ALTURA - 31),
           "verde com flor = documentado · broto pálido = sem documentação",
           font=fonte(13), fill=(60, 90, 58))
    return img

def main():
    assets = os.path.join(RAIZ, "assets")
    os.makedirs(assets, exist_ok=True)
    cena(1.0, None).save(os.path.join(assets, "print.png"))
    quadros = []
    total = 12
    for i in range(total):
        t = i / (total - 1)
        crescimento = 0.25 + 0.75 * t
        x = 130 + int(520 * t)
        quadros.append(cena(crescimento, x))
    quadros[0].save(os.path.join(assets, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets/print.png e assets/demo.gif gerados (820x460, 12 quadros)")

if __name__ == "__main__":
    main()
