import json, pathlib, sys
from PIL import Image, ImageDraw
root = pathlib.Path(__file__).parent / "assets"
m = json.loads((root / "manifest.json").read_text())
keys = sorted(k for k in m if not k.startswith("portrait"))
cell, cols = 200, 8
per = 48
for sheet in range(0, len(keys), per):
    chunk = keys[sheet:sheet + per]
    rows = (len(chunk) + cols - 1) // cols
    img = Image.new("RGB", (cols * cell, rows * (cell + 18)), "white")
    d = ImageDraw.Draw(img)
    for i, k in enumerate(chunk):
        try:
            t = Image.open(root / f"{k}.jpg").convert("RGB")
            t.thumbnail((cell - 6, cell - 6))
        except Exception:
            continue
        x, y = (i % cols) * cell, (i // cols) * (cell + 18)
        img.paste(t, (x + 3, y + 3))
        d.text((x + 4, y + cell), k, fill="black")
    out = root.parent / f"sheet-{sheet // per}.jpg"
    img.save(out, quality=70)
    print(out)
