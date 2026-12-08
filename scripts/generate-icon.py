#!/usr/bin/env python3
"""Render a crisp 1024x1024 RGBA GridLogic app icon matching src/ui/icons.ts."""

from pathlib import Path
from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parent.parent
OUT_PATH = ROOT / "src-tauri" / "icons" / "source-1024.png"

CANVAS = 2048
SCALE = CANVAS / 24.0


def s(v: float) -> float:
    return v * SCALE


def main() -> None:
    OUT_PATH.parent.mkdir(parents=True, exist_ok=True)
    img = Image.new("RGBA", (CANVAS, CANVAS), (0, 0, 0, 0))
    draw = ImageDraw.Draw(img)

    # Outer dark rounded-square studio badge (#0D1016 with #263042 hairline border)
    pad = s(1.0)
    draw.rounded_rectangle(
        [pad, pad, CANVAS - pad, CANVAS - pad],
        radius=s(4.6),
        fill="#0D1016",
        outline="#263042",
        width=max(2, round(s(0.7))),
    )

    # Map inner 24x24 icon coordinates comfortably inside the rounded square
    inset = s(3.2)
    inner_scale = (CANVAS - 2 * inset) / 24.0

    def ix(v: float) -> float:
        return inset + v * inner_scale

    # Top-left light module square (#E8ECF2)
    draw.rounded_rectangle(
        [ix(2.5), ix(2.5), ix(11.0), ix(11.0)],
        radius=2.0 * inner_scale,
        fill="#E8ECF2",
    )

    # Top-right amber module square (#E09132)
    draw.rounded_rectangle(
        [ix(13.0), ix(2.5), ix(21.5), ix(11.0)],
        radius=2.0 * inner_scale,
        fill="#E09132",
    )

    # Bottom container outline (#7A8699)
    draw.rounded_rectangle(
        [ix(2.5), ix(13.0), ix(21.5), ix(21.5)],
        radius=2.0 * inner_scale,
        outline="#7A8699",
        width=max(2, round(1.6 * inner_scale)),
    )

    # Bottom status line with rounded caps (#E8ECF2)
    line_y = ix(17.25)
    line_w = max(2, round(1.6 * inner_scale))
    draw.line(
        [(ix(6.5), line_y), (ix(14.5), line_y)],
        fill="#E8ECF2",
        width=line_w,
    )
    cap_r = line_w / 2.0
    for cx in (ix(6.5), ix(14.5)):
        draw.ellipse(
            [cx - cap_r, line_y - cap_r, cx + cap_r, line_y + cap_r],
            fill="#E8ECF2",
        )

    # Bottom-right active green status dot (#45B384)
    dot_cx = ix(17.5)
    dot_cy = ix(17.25)
    dot_r = 1.25 * inner_scale
    draw.ellipse(
        [dot_cx - dot_r, dot_cy - dot_r, dot_cx + dot_r, dot_cy + dot_r],
        fill="#45B384",
    )

    final_img = img.resize((1024, 1024), Image.Resampling.LANCZOS)
    final_img.save(OUT_PATH, format="PNG")
    print(f"Generated {OUT_PATH} ({final_img.size[0]}x{final_img.size[1]} RGBA)")


if __name__ == "__main__":
    main()
