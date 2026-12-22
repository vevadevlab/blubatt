// 離螢幕繪圖測試：用法 rendertest <testdata/pmset> <輸出目錄>　任一檢查不符即非零結束。
import AppKit

let scale = 4
let barHeightLimit: CGFloat = 22  // 選單列高度

func bitmap(_ attr: NSAttributedString, dark: Bool) -> NSBitmapImageRep {
    let appearance = NSAppearance(named: dark ? .darkAqua : .aqua)!
    let h = barHeightLimit
    let w = ceil(attr.size().width) + 16
    let rep = NSBitmapImageRep(bitmapDataPlanes: nil, pixelsWide: Int(w) * scale, pixelsHigh: Int(h) * scale, bitsPerSample: 8,
                               samplesPerPixel: 4, hasAlpha: true, isPlanar: false, colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0)!
    rep.size = NSSize(width: w, height: h)
    NSGraphicsContext.saveGraphicsState()
    NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: rep)
    appearance.performAsCurrentDrawingAppearance {
        (dark ? NSColor(red: 0x2B/255.0, green: 0x2B/255.0, blue: 0x2B/255.0, alpha: 1)
              : NSColor(red: 0xF2/255.0, green: 0xF2/255.0, blue: 0xF2/255.0, alpha: 1)).setFill()
        NSRect(x: 0, y: 0, width: w, height: h).fill()
        let sz = attr.size()
        attr.draw(with: NSRect(x: 8, y: (h - sz.height) / 2, width: sz.width, height: sz.height), options: .usesLineFragmentOrigin)
    }
    NSGraphicsContext.restoreGraphicsState()
    return rep
}

typealias RGB = (r: Int, g: Int, b: Int)

func pixel(_ rep: NSBitmapImageRep, _ x: Int, _ y: Int) -> RGB {
    var p = [Int](repeating: 0, count: 4)
    rep.getPixel(&p, atX: x, y: y)
    return (p[0], p[1], p[2])
}

func distance(_ a: RGB, _ b: RGB) -> Int { max(abs(a.r - b.r), abs(a.g - b.g), abs(a.b - b.b)) }
func isColored(_ c: RGB) -> Bool { max(c.r, c.g, c.b) - min(c.r, c.g, c.b) > 80 }

/// 一條電量條：填色像素寬、整條（填色＋軌道）像素寬、填色中點顏色、軌道顏色
struct Bar { var fill: Int; var total: Int; var color: RGB; var track: RGB? }

/// 取彩色像素最多的那一列，把連續的非背景像素切成段；含彩色像素的段就是電量條
func bars(_ rep: NSBitmapImageRep) -> (bars: [Bar], top: Int, bottom: Int) {
    let bg = pixel(rep, 0, 0)
    let counts = (0..<rep.pixelsHigh).map { y in (0..<rep.pixelsWide).filter { isColored(pixel(rep, $0, y)) }.count }
    guard let best = counts.max(), best > 0 else { return ([], 0, 0) }
    let rows = counts.indices.filter { counts[$0] > 0 }
    let y = (rows.first! + rows.last!) / 2
    var out: [Bar] = []
    var x = 0
    while x < rep.pixelsWide {
        if distance(pixel(rep, x, y), bg) <= 20 { x += 1; continue }
        var end = x
        while end < rep.pixelsWide && distance(pixel(rep, end, y), bg) > 20 { end += 1 }
        let seg = (x..<end).map { pixel(rep, $0, y) }
        let colored = seg.filter(isColored)
        if !colored.isEmpty {
            let gray = seg.filter { !isColored($0) }
            out.append(Bar(fill: colored.count, total: seg.count, color: colored[colored.count / 2],
                           track: gray.count > scale ? gray[gray.count / 2] : nil))
        }
        x = end
    }
    return (out, rows.first!, rows.last!)
}

var failed = 0
func check(_ ok: Bool, _ what: String) {
    if ok { print("PASS \(what)") } else { print("FAIL \(what)"); failed += 1 }
}

let green: RGB = (46, 204, 80), yellow: RGB = (240, 180, 40), red: RGB = (230, 70, 60)

let lightBlue: RGB = (100, 195, 255)

/// 接近指定顏色的像素外框與數量
func region(_ rep: NSBitmapImageRep, _ c: RGB) -> (minX: Int, minY: Int, maxX: Int, maxY: Int, n: Int) {
    var r = (minX: Int.max, minY: Int.max, maxX: -1, maxY: -1, n: 0)
    for y in 0..<rep.pixelsHigh {
        for x in 0..<rep.pixelsWide where distance(pixel(rep, x, y), c) <= 40 {
            r = (min(r.minX, x), min(r.minY, y), max(r.maxX, x), max(r.maxY, y), r.n + 1)
        }
    }
    return r
}

func colorCount(_ rep: NSBitmapImageRep) -> Int {
    var n = 0
    for y in 0..<rep.pixelsHigh { for x in 0..<rep.pixelsWide where isColored(pixel(rep, x, y)) { n += 1 } }
    return n
}

func styleChecks() {
    check(MenuStyle(stored: nil) == .numberAndBar && MenuStyle(stored: "x") == .numberAndBar && MenuStyle(stored: "numberAndBar") == .numberAndBar
          && MenuStyle(stored: "number") == .number && MenuStyle(stored: "battery") == .battery, "樣式值解析")
    check(batteryTooltip("⌨80 🖱15⚠", .zh) == "鍵盤 80%\n滑鼠 15%", "中文 tooltip：\(batteryTooltip("⌨80 🖱15⚠", .zh))")
    check(batteryTooltip("⌨80 🖱15⚠", .en) == "Keyboard 80%\nMouse 15%", "英文 tooltip：\(batteryTooltip("⌨80 🖱15⚠", .en))")
    check(MenuStyle.allCases.map { $0.label(.zh) } == ["只顯示數字", "數字加電量條", "只顯示電池圖形"], "中文樣式名稱")
    check(MenuStyle.allCases.map { $0.label(.en) } == ["Number only", "Number and bar", "Battery graphic only"], "英文樣式名稱")
    check(UILanguage.zh.styleMenu == "樣式" && UILanguage.zh.quit == "結束 blubatt", "中文選單")
    check(UILanguage.en.styleMenu == "Style" && UILanguage.en.quit == "Quit blubatt", "英文選單")
    check(UILanguage(preferred: ["zh-Hant-TW", "en-TW"]) == .zh && UILanguage(preferred: ["zh-Hans-CN"]) == .zh
          && UILanguage(preferred: ["en-TW", "zh-Hant-TW"]) == .en && UILanguage(preferred: ["ja-JP"]) == .en
          && UILanguage(preferred: []) == .en, "語言判斷")
    for dark in [false, true] {
        let mode = dark ? "深色" : "淺色"
        // 只顯示數字：文字加 SF Symbols，沒有任何彩色；⚠ 保留
        let orig = renderMenuTitle("⌨80 🖱15⚠", style: .number)
        check(colorCount(bitmap(orig, dark: dark)) == 0, "\(mode) 只顯示數字：無彩色電量條")
        check(orig.string.filter { $0 == "\u{FFFC}" }.count == 3 && orig.string.contains("80") && orig.string.contains("15"),
              "\(mode) 只顯示數字：兩個圖示加 ⚠ 與數字")
        // 只顯示電池圖形：直立電量槽由下往上填
        var full = 0, bottom = 0
        for (p, want) in [(100, lightBlue), (80, lightBlue), (35, lightBlue), (21, lightBlue), (20, red), (15, red), (0, red)] {
            let attr = renderMenuTitle("⌨\(p)" + (p <= 20 ? "⚠" : ""), style: .battery)
            let rep = bitmap(attr, dark: dark)
            let f = region(rep, want)
            guard f.n > 0 else { check(false, "\(mode) B \(p)%：沒有填色"); continue }
            let h = f.maxY - f.minY + 1
            if p == 100 {
                full = h; bottom = f.maxY
                check(h > f.maxX - f.minX + 1, "\(mode) B：電量槽直立 \(h)x\(f.maxX - f.minX + 1)")
            } else {
                let expect = max(Double(full) * Double(p) / 100, Double(scale))
                check(abs(Double(h) - expect) <= Double(scale) && abs(f.maxY - bottom) <= 1, "\(mode) B \(p)%：填色高 \(h)/\(full)")
            }
            check(region(rep, want.r == red.r ? lightBlue : red).n == 0, "\(mode) B \(p)%：沒有另一色")
            check(attr.string == "\u{FFFC}", "\(mode) B \(p)%：只有一張圖（無數字、無 ⚠）")
            check(attr.size().height <= barHeightLimit, "\(mode) B \(p)%：高度 \(attr.size().height)")
            // 左側字母：填色左邊要有與背景對比的墨色
            let bg = pixel(rep, 0, 0)
            var ink = 0
            for y in 0..<rep.pixelsHigh { for x in 0..<max(0, f.minX - 2 * scale) where distance(pixel(rep, x, y), bg) > 110 { ink += 1 } }
            check(ink > 100, "\(mode) B \(p)%：直排字母清楚（\(ink) 像素）")
        }
        check(renderMenuTitle("⌨80", style: .battery).size().width > 0
              && bitmap(renderMenuTitle("⌨80", style: .battery), dark: dark).tiffRepresentation
                 != bitmap(renderMenuTitle("🖱80", style: .battery), dark: dark).tiffRepresentation,
              "\(mode) B：KBD 與 MSE 不同")
    }
}

@main
struct RenderTest {
    static func main() {
        let args = CommandLine.arguments
        let dir = args[1], out = args[2]
        try? FileManager.default.createDirectory(atPath: out, withIntermediateDirectories: true)

        for dark in [false, true] {
            let mode = dark ? "深色" : "淺色"
            for (p, want) in [(100, green), (80, green), (41, green), (40, yellow), (35, yellow), (21, yellow), (20, red), (15, red), (0, red)] {
                let title = "⌨\(p)" + (p <= 20 ? "⚠" : "")
                let attr = renderMenuTitle(title, style: .numberAndBar)
                let rep = bitmap(attr, dark: dark)
                let r = bars(rep)
                guard r.bars.count == 1, let b = r.bars.first else { check(false, "\(mode) \(p)%：應有一條電量條，實得 \(r.bars.count)"); continue }
                check(distance(b.color, want) <= 40, "\(mode) \(p)%：顏色 \(b.color)")
                let ratio = Double(b.fill) / Double(b.total)
                if p == 0 {
                    check(b.fill >= 2 * scale && ratio < 0.2, "\(mode) 0%：有最小可見寬度 \(b.fill)/\(b.total)")
                } else {
                    check(abs(ratio - Double(p) / 100) <= 0.05, "\(mode) \(p)%：填色比例 \(b.fill)/\(b.total)")
                }
                if p < 100 {
                    let bg = pixel(rep, 0, 0)
                    check(b.track.map { distance($0, bg) >= 30 } ?? false, "\(mode) \(p)%：軌道可見 \(String(describing: b.track)) 背景 \(bg)")
                }
                // 圖示與數字：電量條上方要有與背景對比足夠的灰階像素
                let bg = pixel(rep, 0, 0)
                var ink = 0
                for y in 0..<r.top { for x in 0..<rep.pixelsWide where distance(pixel(rep, x, y), bg) > 110 { ink += 1 } }
                check(ink > 100, "\(mode) \(p)%：圖示與數字清楚（\(ink) 像素）")
                check(attr.size().height <= barHeightLimit, "\(mode) \(p)%：高度 \(attr.size().height)")
                check(r.bottom < rep.pixelsHigh - 1 && r.top > 0, "\(mode) \(p)%：電量條未被裁切")
            }
            let two = bars(bitmap(renderMenuTitle("⌨80 🖱15⚠", style: .numberAndBar), dark: dark)).bars
            check(two.count == 2 && distance(two[0].color, green) <= 40 && distance(two[1].color, red) <= 40,
                  "\(mode) 鍵盤＋滑鼠各一條、顏色各自獨立（\(two.count) 條）")
        }

        styleChecks()

        for name in ["01-both-connected", "02-mouse-only", "07-low-battery"] {
            let txt = try! String(contentsOfFile: "\(dir)/\(name).txt", encoding: .utf8)
            guard case .text(let s) = parseMenuTitle(txt) else { check(false, "\(name)：非文字"); continue }
            for dark in [false, true] {
                let p = "\(out)/\(name)-\(dark ? "dark" : "light").png"
                try! bitmap(renderMenuTitle(s, style: .numberAndBar), dark: dark).representation(using: .png, properties: [:])!.write(to: URL(fileURLWithPath: p))
                print("寫出 \(p)  標題=\(s)")
            }
        }
        print(failed == 0 ? "RenderTest 全部通過" : "RenderTest 失敗 \(failed) 項")
        exit(failed == 0 ? 0 : 1)
    }
}
