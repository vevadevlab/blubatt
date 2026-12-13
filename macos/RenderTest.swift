// 離螢幕繪圖測試：用法 rendertest <testdata/pmset> <輸出目錄>
import AppKit

func png(_ title: String, dark: Bool, to path: String) {
    let appearance = NSAppearance(named: dark ? .darkAqua : .aqua)!
    let attr = renderMenuTitle(title)
    let h: CGFloat = 22
    let w = ceil(attr.size().width) + 16
    let rep = NSBitmapImageRep(bitmapDataPlanes: nil, pixelsWide: Int(w * 2), pixelsHigh: Int(h * 2), bitsPerSample: 8,
                               samplesPerPixel: 4, hasAlpha: true, isPlanar: false, colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0)!
    rep.size = NSSize(width: w, height: h)
    NSGraphicsContext.saveGraphicsState()
    NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: rep)
    appearance.performAsCurrentDrawingAppearance {
        (dark ? NSColor(red: 0x2B/255.0, green: 0x2B/255.0, blue: 0x2B/255.0, alpha: 1)
              : NSColor(red: 0xF2/255.0, green: 0xF2/255.0, blue: 0xF2/255.0, alpha: 1)).setFill()
        NSRect(x: 0, y: 0, width: w, height: h).fill()
        let sz = attr.size()
        attr.draw(at: NSPoint(x: 8, y: (h - sz.height) / 2))
    }
    NSGraphicsContext.restoreGraphicsState()
    try! rep.representation(using: .png, properties: [:])!.write(to: URL(fileURLWithPath: path))
}

@main
struct RenderTest {
    static func main() {
        let args = CommandLine.arguments
        let dir = args[1], out = args[2]
        try? FileManager.default.createDirectory(atPath: out, withIntermediateDirectories: true)
        for name in ["01-both-connected", "02-mouse-only", "07-low-battery"] {
            let txt = try! String(contentsOfFile: "\(dir)/\(name).txt", encoding: .utf8)
            guard case .text(let s) = parseMenuTitle(txt) else { print("\(name): 非文字"); continue }
            for dark in [false, true] {
                let p = "\(out)/\(name)-\(dark ? "dark" : "light").png"
                png(s, dark: dark, to: p)
                print("寫出 \(p)  標題=\(s)")
            }
        }
    }
}
