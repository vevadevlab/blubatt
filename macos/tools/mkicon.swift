// 產生簡單電池圖示的 iconset：swiftc tools/mkicon.swift -o mkicon && ./mkicon <iconset 目錄>
import AppKit

@main
struct MkIcon {
    static func main() {
        let out = CommandLine.arguments[1]
        try? FileManager.default.createDirectory(atPath: out, withIntermediateDirectories: true)
        let sizes: [(String, Int)] = [("16x16", 16), ("16x16@2x", 32), ("32x32", 32), ("32x32@2x", 64),
            ("128x128", 128), ("128x128@2x", 256), ("256x256", 256), ("256x256@2x", 512), ("512x512", 512), ("512x512@2x", 1024)]
        for (name, px) in sizes {
            let rep = NSBitmapImageRep(bitmapDataPlanes: nil, pixelsWide: px, pixelsHigh: px, bitsPerSample: 8, samplesPerPixel: 4,
                hasAlpha: true, isPlanar: false, colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0)!
            NSGraphicsContext.saveGraphicsState()
            NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: rep)
            let s = CGFloat(px)
            NSColor(calibratedRed: 0.13, green: 0.16, blue: 0.22, alpha: 1).setFill()
            NSBezierPath(roundedRect: NSRect(x: 0, y: 0, width: s, height: s), xRadius: s * 0.22, yRadius: s * 0.22).fill()
            let body = NSRect(x: s * 0.15, y: s * 0.32, width: s * 0.62, height: s * 0.36)
            NSColor.white.setStroke()
            let bp = NSBezierPath(roundedRect: body, xRadius: s * 0.05, yRadius: s * 0.05)
            bp.lineWidth = s * 0.04
            bp.stroke()
            NSColor.white.setFill()
            NSBezierPath(roundedRect: NSRect(x: s * 0.79, y: s * 0.42, width: s * 0.06, height: s * 0.16), xRadius: s * 0.02, yRadius: s * 0.02).fill()
            NSColor(calibratedRed: 0.25, green: 0.65, blue: 1, alpha: 1).setFill()
            NSBezierPath(roundedRect: NSRect(x: s * 0.21, y: s * 0.38, width: s * 0.38, height: s * 0.24), xRadius: s * 0.02, yRadius: s * 0.02).fill()
            NSGraphicsContext.restoreGraphicsState()
            try? rep.representation(using: .png, properties: [:])!.write(to: URL(fileURLWithPath: "\(out)/icon_\(name).png"))
        }
    }
}
