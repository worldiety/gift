#!/usr/bin/env python3
"""make-icons.py - draws the launcher icon of harbour-giftdemo.

    python3 make-icons.py OUTDIR

writes OUTDIR/<N>x<N>/apps/harbour-giftdemo.png for the sizes Harbour asks for
(86, 108, 128, 172). Only the standard library: the shapes are signed
distance functions, sampled 4x4 per pixel for antialiasing.
"""
import math
import os
import struct
import sys
import zlib

SIZES = (86, 108, 128, 172)
NAME = "harbour-giftdemo"


def rounded_box(px, py, cx, cy, hw, hh, r):
    # Signed distance to a rounded rectangle centred at (cx, cy).
    qx = abs(px - cx) - hw + r
    qy = abs(py - cy) - hh + r
    outside = math.hypot(max(qx, 0.0), max(qy, 0.0))
    return outside + min(max(qx, qy), 0.0) - r


def sample(u, v):
    """Colour (r, g, b, a) at u, v in [0, 1]."""
    # Background: a circle, as Sailfish launcher icons are, with a diagonal
    # gradient from teal to indigo.
    d = math.hypot(u - 0.5, v - 0.5) - 0.47
    if d > 0:
        return (0, 0, 0, 0)
    t = (u + v) / 2
    bg = (int(0x12 + (0x4a - 0x12) * t), int(0xb5 + (0x3f - 0xb5) * t), int(0xcb + (0xd9 - 0xcb) * t))
    white = (255, 255, 255)
    ribbon = (0xff, 0xc8, 0x3d)
    # The gift: a box, a lid and a ribbon cross.
    box = rounded_box(u, v, 0.5, 0.62, 0.20, 0.15, 0.03)
    lid = rounded_box(u, v, 0.5, 0.42, 0.24, 0.06, 0.03)
    vstrip = abs(u - 0.5) - 0.035
    if (box < 0 or lid < 0) and vstrip < 0:
        return ribbon + (255,)
    if box < 0 or lid < 0:
        return white + (255,)
    # The bow: two loops above the lid.
    for sx in (-1, 1):
        loop = math.hypot((u - (0.5 + sx * 0.075)) / 1.4, v - 0.31) - 0.05
        hole = math.hypot((u - (0.5 + sx * 0.075)) / 1.4, v - 0.31) - 0.022
        if loop < 0 < hole:
            return ribbon + (255,)
    return bg + (255,)


def render(size):
    ss = 4
    rows = []
    for y in range(size):
        row = bytearray([0])  # PNG filter: none
        for x in range(size):
            acc = [0, 0, 0, 0]
            for j in range(ss):
                for i in range(ss):
                    r, g, b, a = sample((x + (i + 0.5) / ss) / size, (y + (j + 0.5) / ss) / size)
                    # Premultiply while averaging so edges do not darken.
                    acc[0] += r * a
                    acc[1] += g * a
                    acc[2] += b * a
                    acc[3] += a
            a = acc[3] / (ss * ss)
            if acc[3]:
                row += bytes((round(acc[0] / acc[3]), round(acc[1] / acc[3]), round(acc[2] / acc[3]), round(a)))
            else:
                row += bytes(4)
        rows.append(bytes(row))
    return png(size, size, b"".join(rows))


def png(w, h, raw):
    def chunk(kind, data):
        return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data) & 0xFFFFFFFF)

    return (b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 6, 0, 0, 0))
            + chunk(b"IDAT", zlib.compress(raw, 9)) + chunk(b"IEND", b""))


def main():
    out = sys.argv[1] if len(sys.argv) > 1 else "icons"
    for s in SIZES:
        d = os.path.join(out, "%dx%d" % (s, s), "apps")
        os.makedirs(d, exist_ok=True)
        with open(os.path.join(d, NAME + ".png"), "wb") as f:
            f.write(render(s))


if __name__ == "__main__":
    main()
