#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real UI: dark board, tilted yellow picket placards on sticks.
"""
import math
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
YELLOW = (250, 204, 21)
DARK = (20, 16, 5)


def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else \
        "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()


SIGNS = [
    ("HOSPITAL / HEALTH", "86%", "NOT READY YET", "notice 96h / required 72h", -2.2),
    ("PUBLIC TRANSPORT", "100%", "READY", "notice 96h / required 72h", 1.8),
    ("RETAIL", "86%", "ALMOST READY", "notice 72h / required 48h", -0.8),
]


def sign(w, h, title, score, verdict, meta, tilt):
    img = Image.new("RGBA", (w, h + 90), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    d.rectangle([w // 2 - 9, h - 6, w // 2 + 9, h + 84], fill=(201, 138, 43))
    d.rounded_rectangle([4, 4, w - 4, h], 16, fill=YELLOW, outline=(113, 63, 18), width=5)
    d.text((26, 24), title, font=font(19, True), fill=(113, 63, 18))
    d.text((24, 56), score, font=font(72, True), fill=(36, 26, 2))
    d.text((26, h - 78), verdict, font=font(27, True), fill=(36, 26, 2))
    d.text((26, h - 40), meta, font=font(19, True), fill=(90, 64, 10))
    return img.rotate(tilt, resample=Image.BICUBIC, expand=True)


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), DARK)
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(20 + int(14 * y / H), 16 + int(10 * y / H), 5 + int(4 * y / H)))
    d.ellipse([-200, -240, 430, 300], fill=YELLOW + (48,))
    d.ellipse([840, 440, 1380, 920], fill=(245, 158, 11) + (40,))
    d.rounded_rectangle([48, 34, 520, 90], 28, fill=(255, 255, 255, 18), outline=YELLOW + (110,))
    d.text((74, 48), "ARA 1548 · Strike Rights", font=font(26, True), fill=(254, 249, 195))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 34, x + 60, 90], 28, fill=YELLOW if i == 0 else (255, 255, 255, 20))
        d.text((x + 15, 50), lab, font=font(20, True), fill=(42, 30, 2) if i == 0 else (253, 230, 138))
    d.text((52, 112), "The picket board · requirements checklist", font=font(30, True), fill=(254, 249, 195))
    for i, (title, score, verdict, meta, tilt) in enumerate(SIGNS):
        bob = int(6 * math.sin(t * 6.28 + i * 2.1))
        s = sign(340, 270, title, score, verdict, meta, tilt + 1.2 * math.sin(t * 6.28 + i))
        img.paste(s, (52 + i * 382, 190 + bob), s)
    d.rounded_rectangle([48, 628, 1152, 706], 20, fill=YELLOW + (34,), outline=YELLOW + (150,), width=2)
    d.text((72, 646), "Educational explainer only — not legal advice. Check official sources.",
           font=font(24, True), fill=(254, 243, 199))
    return img


def main():
    assets = os.path.join(ROOT, "assets")
    os.makedirs(assets, exist_ok=True)
    frame(0.0).save(os.path.join(assets, "print.png"))
    frames = [frame(i / 12) for i in range(12)]
    frames[0].save(os.path.join(assets, "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("wrote assets/print.png and assets/demo.gif")


if __name__ == "__main__":
    main()
