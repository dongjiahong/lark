#!/usr/bin/env bash
set -euo pipefail

SRC="${1:-resources/icon.png}"
OUT="${2:-resources/icon.icns}"

TMPDIR="$(mktemp -d)"
trap 'rm -rf "$TMPDIR"' EXIT

swift - "$SRC" "$TMPDIR" <<'SWIFT'
import AppKit
import Foundation

let args = CommandLine.arguments
let srcPath = args[1]
let outDir = args[2]

guard let srcImg = NSImage(contentsOfFile: srcPath) else {
  fputs("Failed to load image: \(srcPath)\n", stderr)
  exit(1)
}

let sizes: [(String, Int)] = [
  ("icon_16x16.png", 16), ("icon_16x16@2x.png", 32),
  ("icon_32x32.png", 32), ("icon_32x32@2x.png", 64),
  ("icon_128x128.png", 128), ("icon_128x128@2x.png", 256),
  ("icon_256x256.png", 256), ("icon_256x256@2x.png", 512),
  ("icon_512x512.png", 512), ("icon_512x512@2x.png", 1024),
]

for (name, px) in sizes {
  let s = CGFloat(px)
  let rep = NSBitmapImageRep(
    bitmapDataPlanes: nil, pixelsWide: px, pixelsHigh: px,
    bitsPerSample: 8, samplesPerPixel: 4, hasAlpha: true, isPlanar: false,
    colorSpaceName: .calibratedRGB, bytesPerRow: 0, bitsPerPixel: 0
  )!
  rep.size = NSSize(width: s, height: s)

  NSGraphicsContext.saveGraphicsState()
  NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: rep)
  let ctx = NSGraphicsContext.current!.cgContext
  ctx.setAllowsAntialiasing(true)
  ctx.setShouldAntialias(true)
  ctx.interpolationQuality = .high

  let inset = s * (56.0 / 1024.0)
  let rect = CGRect(x: inset, y: inset, width: s - inset * 2, height: s - inset * 2)
  let radius = rect.width * 0.2237
  let path = NSBezierPath(roundedRect: rect, xRadius: radius, yRadius: radius)

  ctx.saveGState()
  let shadow = NSShadow()
  shadow.shadowColor = NSColor(white: 0, alpha: 0.28)
  shadow.shadowOffset = NSSize(width: 0, height: -s * (10.0 / 1024.0))
  shadow.shadowBlurRadius = s * (18.0 / 1024.0)
  shadow.set()
  ctx.beginTransparencyLayer(auxiliaryInfo: nil)
  path.addClip()
  srcImg.draw(in: rect, from: .zero, operation: .sourceOver, fraction: 1.0)
  ctx.endTransparencyLayer()
  ctx.restoreGState()
  NSGraphicsContext.restoreGraphicsState()

  let outData = rep.representation(using: .png, properties: [:])!
  try outData.write(to: URL(fileURLWithPath: "\(outDir)/\(name)"))
}
SWIFT

python3 - "$TMPDIR" "$OUT" <<'PY'
import os, struct, sys

base, out_path = sys.argv[1], sys.argv[2]
mapping = [
    (b"icp4", "icon_16x16.png"),
    (b"icp5", "icon_32x32.png"),
    (b"icp6", "icon_32x32@2x.png"),
    (b"ic07", "icon_128x128.png"),
    (b"ic08", "icon_256x256.png"),
    (b"ic09", "icon_512x512.png"),
    (b"ic10", "icon_512x512@2x.png"),
    (b"ic11", "icon_16x16@2x.png"),
    (b"ic12", "icon_32x32@2x.png"),
    (b"ic13", "icon_128x128@2x.png"),
    (b"ic14", "icon_256x256@2x.png"),
]
chunks = []
for ostype, fname in mapping:
    with open(os.path.join(base, fname), "rb") as f:
        data = f.read()
    chunks.append(ostype + struct.pack(">I", len(data) + 8) + data)

body = b"".join(chunks)
icns = b"icns" + struct.pack(">I", len(body) + 8) + body
with open(out_path, "wb") as f:
    f.write(icns)
PY
