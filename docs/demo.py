"""Draws docs/demo.svg from docs/demo.txt, what a plain run on Windows prints, with long lists cut.

    python3 docs/demo.py < docs/demo.txt > docs/demo.svg
"""
import sys
from html import escape

LINE, SIZE, PAD, TOP = 21, 14, 24, 58
FG, DIM, RED, GREEN = "#e6e6e6", "#8b8f98", "#ff6b6b", "#5fd38d"

out, y = [], TOP
lines = sys.stdin.read().rstrip("\n").split("\n")
for line in lines:
    y += LINE
    text = line.strip(" ")
    if not text:
        continue
    x = PAD + (len(line) - len(text)) * 8.43
    color, weight, mark = FG, 400, ""
    if text[0] in "●○✓✗":
        mark, text = text[0], text[2:]
        shade = {"●": RED, "○": DIM, "✓": GREEN, "✗": RED}[mark]
        out.append(f'<text x="{x:.1f}" y="{y}" fill="{shade}">{mark}</text>')
        x += 2 * 8.43
    elif text.startswith("$"):
        out.append(f'<text x="{x:.1f}" y="{y}" fill="{GREEN}">$</text>')
        x, text, weight = x + 2 * 8.43, text[2:], 700
    elif line.startswith("  ") and not line.startswith("   ") and "  " not in text:
        weight = 700
    elif text.startswith("…"):
        color = DIM
    out.append(f'<text x="{x:.1f}" y="{y}" fill="{color}" font-weight="{weight}">{escape(text)}</text>')
height = y + PAD
print(f'''<svg xmlns="http://www.w3.org/2000/svg" width="760" height="{height}" viewBox="0 0 760 {height}" font-family="ui-monospace,SFMono-Regular,Menlo,Consolas,monospace" font-size="{SIZE}">
<rect width="760" height="{height}" rx="10" fill="#16181d"/>
<circle cx="26" cy="24" r="6" fill="#3a3e47"/><circle cx="46" cy="24" r="6" fill="#3a3e47"/><circle cx="66" cy="24" r="6" fill="#3a3e47"/>
{chr(10).join(out)}
</svg>''')
