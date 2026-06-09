"""
Traitement duotone Violet Tempest pour les 9 gravures du Panthéon ulk.
Protocole : docs/design-site/ILLUSTRATIONS.md

Sortie :
  {sphere}-duotone.png  — PNG RGBA, long side ≤ 1600px, prêt pour mix-blend-mode: screen
  {sphere}-thumb.webp   — WebP RGB 400×400, fond #1A0033, duotone intégré
"""

import os
import sys
import numpy as np
from PIL import Image

SHADOW       = (0x1A, 0x00, 0x33)   # #1A0033 — améthyste cosmique
COOL_HL      = (0x00, 0xE5, 0xFF)   # #00E5FF — cyan électrique
WARM_HL      = (0xA7, 0x8B, 0xFA)   # #A78BFA — lavande (sphères chaudes)

WARM_SPHERES = {'souverains', 'forgerons', 'juges'}

MAX_SIDE     = 1600   # nocheck
THUMB_SIZE   = 400    # vignette carrée

HERE     = os.path.dirname(os.path.abspath(__file__))
RAW_DIR  = os.path.join(HERE, 'raw')
OUT_DIR  = HERE

SPHERES = [
    ('souverains', 'jpg'),
    ('oracles',    'jpg'),
    ('forgerons',  'jpg'),
    ('juges',      'jpg'),
    ('scribes',    'jpg'),
    ('gardiens',   'jpg'),
    ('messagers',  'jpg'),
    ('intendants', 'jpg'),
    ('economes',   'jpg'),
]


def resize_if_needed(img: Image.Image, max_side: int) -> Image.Image:
    w, h = img.size
    if max(w, h) <= max_side:
        return img
    ratio = max_side / max(w, h)
    return img.resize((int(w * ratio), int(h * ratio)), Image.LANCZOS)


def make_duotone_rgba(img: Image.Image, shadow: tuple, highlight: tuple) -> Image.Image:
    """
    Mappe les niveaux de gris entre shadow (noir) et highlight (blanc).
    Alpha = luminance : les zones sombres deviennent transparentes pour screen blend.
    """
    gray = img.convert('L')
    arr  = np.array(gray, dtype=np.float32) / 255.0

    r = shadow[0] + arr * (highlight[0] - shadow[0])
    g = shadow[1] + arr * (highlight[1] - shadow[1])
    b = shadow[2] + arr * (highlight[2] - shadow[2])
    a = arr * 255  # luminance → alpha

    rgba = np.stack([
        np.clip(r, 0, 255).astype(np.uint8),
        np.clip(g, 0, 255).astype(np.uint8),
        np.clip(b, 0, 255).astype(np.uint8),
        np.clip(a, 0, 255).astype(np.uint8),
    ], axis=2)

    return Image.fromarray(rgba, 'RGBA')


def make_thumb(duotone_rgba: Image.Image, shadow: tuple, size: int) -> Image.Image:
    """Recadrage carré centré, fond shadow, duotone collé dessus."""
    w, h = duotone_rgba.size
    side = min(w, h)
    left = (w - side) // 2
    top  = (h - side) // 2
    cropped = duotone_rgba.crop((left, top, left + side, top + side))
    resized = cropped.resize((size, size), Image.LANCZOS)

    bg = Image.new('RGBA', (size, size), (*shadow, 255))
    bg.paste(resized, (0, 0), resized)
    return bg.convert('RGB')


def process(sphere: str, ext: str) -> None:
    src = os.path.join(RAW_DIR, f'{sphere}.{ext}')
    if not os.path.exists(src):
        print(f'  ✗ {sphere} — fichier source introuvable : {src}')
        return

    highlight = WARM_HL if sphere in WARM_SPHERES else COOL_HL

    img      = Image.open(src).convert('RGB')
    img      = resize_if_needed(img, MAX_SIDE)
    duotone  = make_duotone_rgba(img, SHADOW, highlight)

    out_png  = os.path.join(OUT_DIR, f'{sphere}-duotone.png')
    out_webp = os.path.join(OUT_DIR, f'{sphere}-thumb.webp')


    duotone.save(out_png, 'PNG', optimize=True)

    # Version WebP RGBA (alpha) — beaucoup plus légère pour usage web
    out_webp_full = os.path.join(OUT_DIR, f'{sphere}-duotone.webp')
    duotone.save(out_webp_full, 'WEBP', quality=85, method=6, lossless=False)

    thumb = make_thumb(duotone, SHADOW, THUMB_SIZE)
    thumb.save(out_webp, 'WEBP', quality=85, method=6)

    png_kb      = os.path.getsize(out_png)       // 1024
    webp_full_kb = os.path.getsize(out_webp_full) // 1024
    webp_kb     = os.path.getsize(out_webp)       // 1024
    hl_name = 'lavande' if sphere in WARM_SPHERES else 'cyan'
    print(f'  ✓ {sphere:<12} HL={hl_name:<8}  PNG {png_kb:>4}KB  WebP {webp_full_kb:>3}KB  thumb {webp_kb:>3}KB')


if __name__ == '__main__':
    print(f'Duotone Violet Tempest — {len(SPHERES)} sphères\n')
    for sphere, ext in SPHERES:
        process(sphere, ext)
    print('\nFini.')
