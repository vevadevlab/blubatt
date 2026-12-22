// 顯示端：把 Parse 產生的標題字串依樣式轉成 NSAttributedString。
import AppKit

/// 介面語言：系統偏好語言第一順位是中文用繁體中文，其他一律英文。
enum UILanguage {
    case zh, en

    init(preferred: [String]) { self = preferred.first?.lowercased().hasPrefix("zh") == true ? .zh : .en }

    var styleMenu: String { self == .zh ? "樣式" : "Style" }
    var quit: String { self == .zh ? "結束 blubatt" : "Quit blubatt" }
    var keyboard: String { self == .zh ? "鍵盤" : "Keyboard" }
    var mouse: String { self == .zh ? "滑鼠" : "Mouse" }
}

/// 選單可切換的樣式；rawValue 即存在 UserDefaults 的值。順序即選單順序。
enum MenuStyle: String, CaseIterable {
    case number, numberAndBar, battery

    /// 缺少或不認得一律為 numberAndBar
    init(stored: String?) { self = stored.flatMap(MenuStyle.init(rawValue:)) ?? .numberAndBar }

    func label(_ lang: UILanguage) -> String {
        switch self {
        case .number: return lang == .zh ? "只顯示數字" : "Number only"
        case .numberAndBar: return lang == .zh ? "數字加電量條" : "Number and bar"
        case .battery: return lang == .zh ? "只顯示電池圖形" : "Battery graphic only"
        }
    }
}

private let symbolNames: [Character: String] = ["⌨": "keyboard", "🖱": "computermouse", "⚠": "exclamationmark.triangle"]

// 版面（點）：整張圖高 18，低於選單列高度；電量條貼底，數字基線在其上方
private let itemHeight: CGFloat = 18
private let barHeight: CGFloat = 3
private let baseline: CGFloat = 6
private let symbolMaxHeight: CGFloat = 13  // 超過就縮小，避免壓到電量條

private let trackColor = NSColor(srgbRed: 0.5, green: 0.5, blue: 0.5, alpha: 0.45)  // 淺色、深色背景都看得到

private func rgb(_ r: CGFloat, _ g: CGFloat, _ b: CGFloat) -> NSColor { NSColor(srgbRed: r / 255, green: g / 255, blue: b / 255, alpha: 1) }

private func barColor(_ percent: Int) -> NSColor {
    if percent > 40 { return rgb(46, 204, 80) }
    if percent > 20 { return rgb(240, 180, 40) }
    return rgb(230, 70, 60)
}

func menuBarTitleFont() -> NSFont {
    let base = NSFont.menuBarFont(ofSize: 0)
    return NSFont.monospacedDigitSystemFont(ofSize: base.pointSize, weight: .regular)
}

/// 非 template 圖：每次繪製時才以當下外觀的 labelColor 上色，所以淺深色與選單列顏色變化都不用重繪。
private func deviceAttachment(_ token: String, font: NSFont) -> NSTextAttachment {
    let attrs: [NSAttributedString.Key: Any] = [.font: font, .foregroundColor: NSColor.labelColor]
    let config = NSImage.SymbolConfiguration(pointSize: font.pointSize, weight: .regular)
    var parts: [(width: CGFloat, draw: (CGFloat) -> Void)] = []
    for ch in token {
        if let name = symbolNames[ch],
           let sym = NSImage(systemSymbolName: name, accessibilityDescription: nil)?.withSymbolConfiguration(config) {
            let scale = min(1, symbolMaxHeight / sym.size.height)
            let w = sym.size.width * scale, h = sym.size.height * scale
            // 先在獨立圖內上色（sourceIn 不可波及其他內容），圖示垂直置中於數字高度
            let tinted = NSImage(size: NSSize(width: w, height: h), flipped: false) { rect in
                sym.draw(in: rect)
                NSColor.labelColor.set()
                rect.fill(using: .sourceIn)
                return true
            }
            parts.append((w, { x in tinted.draw(in: NSRect(x: x, y: baseline + (font.capHeight - h) / 2, width: w, height: h)) }))
        } else {
            let s = NSAttributedString(string: String(ch), attributes: attrs)
            parts.append((s.size().width, { x in s.draw(at: NSPoint(x: x, y: baseline + font.descender)) }))
        }
    }
    let width = ceil(parts.reduce(0) { $0 + $1.width })
    let percent = percentOf(token)

    let img = NSImage(size: NSSize(width: width, height: itemHeight), flipped: false) { _ in
        var x: CGFloat = 0
        for p in parts { p.draw(x); x += p.width }
        let bar = NSRect(x: 0, y: 0, width: width, height: barHeight)
        NSBezierPath(roundedRect: bar, xRadius: barHeight / 2, yRadius: barHeight / 2).addClip()
        trackColor.setFill()
        bar.fill(using: .sourceOver)
        barColor(percent).setFill()
        NSRect(x: 0, y: 0, width: max(barHeight, width * CGFloat(percent) / 100), height: barHeight).fill()
        return true
    }
    img.isTemplate = false
    let a = NSTextAttachment()
    a.image = img
    a.bounds = CGRect(x: 0, y: -baseline, width: width, height: itemHeight)
    return a
}

private func percentOf(_ token: String) -> Int { Int(token.filter { $0.isASCII && $0.isNumber }) ?? 0 }

/// 「只顯示數字」樣式的圖示：SF Symbols 單獨成一個附件，數字維持一般文字。
private func symbolAttachment(_ name: String, font: NSFont) -> NSTextAttachment? {
    let config = NSImage.SymbolConfiguration(pointSize: font.pointSize, weight: .regular)
    guard let sym = NSImage(systemSymbolName: name, accessibilityDescription: nil)?.withSymbolConfiguration(config) else { return nil }
    let size = sym.size
    let img = NSImage(size: size, flipped: false) { rect in
        sym.draw(in: rect)
        NSColor.labelColor.set()
        rect.fill(using: .sourceIn)
        return true
    }
    img.isTemplate = false
    let a = NSTextAttachment()
    a.image = img
    // 圖示垂直置中於數字高度（cap height）
    let scale = min(1, font.capHeight * 1.5 / size.height)  // 滑鼠符號偏高，縮到不超過數字高度的 1.5 倍
    let w = size.width * scale, h = size.height * scale
    a.bounds = CGRect(x: 0, y: (font.capHeight - h) / 2, width: w, height: h)
    return a
}

private func numberTitle(_ s: String, font: NSFont, attrs: [NSAttributedString.Key: Any]) -> NSAttributedString {
    let out = NSMutableAttributedString()
    for ch in s {
        if let name = symbolNames[ch], let a = symbolAttachment(name, font: font) {
            out.append(NSAttributedString(attachment: a))
            out.addAttributes(attrs, range: NSRange(location: out.length - 1, length: 1))
        } else {
            out.append(NSAttributedString(string: String(ch), attributes: attrs))
        }
    }
    return out
}

/// 「只顯示電池圖形」樣式：左側直排三字母代號，右側直立圓角電量槽由下往上填。
private func batteryAttachment(_ token: String, font: NSFont) -> NSTextAttachment {
    let code = token.hasPrefix("⌨") ? "KBD" : "MSE"
    let percent = percentOf(token)
    let letterWidth: CGFloat = 6, gap: CGFloat = 2, bodyWidth: CGFloat = 8
    let width = letterWidth + gap + bodyWidth
    let img = NSImage(size: NSSize(width: width, height: itemHeight), flipped: false) { _ in
        let letterFont = NSFont.systemFont(ofSize: 7, weight: .bold)
        let attrs: [NSAttributedString.Key: Any] = [.font: letterFont, .foregroundColor: NSColor.labelColor]
        let row = itemHeight / 3
        for (i, ch) in code.enumerated() {
            let l = NSAttributedString(string: String(ch), attributes: attrs)
            let y = itemHeight - row * CGFloat(i + 1) + (row - letterFont.capHeight) / 2 + letterFont.descender
            l.draw(at: NSPoint(x: (letterWidth - l.size().width) / 2, y: y))
        }
        let body = NSRect(x: letterWidth + gap, y: 0, width: bodyWidth, height: itemHeight).insetBy(dx: 0.5, dy: 0.5)
        let outline = NSBezierPath(roundedRect: body, xRadius: 3, yRadius: 3)
        outline.lineWidth = 1
        NSColor.labelColor.setStroke()
        outline.stroke()
        let inner = body.insetBy(dx: 1.5, dy: 1.5)
        NSBezierPath(roundedRect: inner, xRadius: 1.5, yRadius: 1.5).addClip()
        (percent <= 20 ? barColor(percent) : rgb(100, 195, 255)).setFill()
        NSRect(x: inner.minX, y: inner.minY, width: inner.width, height: max(1, inner.height * CGFloat(percent) / 100)).fill()
        return true
    }
    img.isTemplate = false
    let a = NSTextAttachment()
    a.image = img
    a.bounds = CGRect(x: 0, y: (font.capHeight - itemHeight) / 2, width: width, height: itemHeight)
    return a
}

/// 「只顯示電池圖形」樣式不畫數字，百分比放在 tooltip。
func batteryTooltip(_ s: String, _ lang: UILanguage) -> String {
    s.split(separator: " ").map { "\($0.hasPrefix("⌨") ? lang.keyboard : lang.mouse) \(percentOf(String($0)))%" }.joined(separator: "\n")
}

/// 輸入是 Parse 的標題（裝置之間以空格分隔，如 "⌨80 🖱15⚠"）
func renderMenuTitle(_ s: String, style: MenuStyle) -> NSAttributedString {
    let font = menuBarTitleFont()
    let attrs: [NSAttributedString.Key: Any] = [.font: font, .foregroundColor: NSColor.labelColor]
    if style == .number { return numberTitle(s, font: font, attrs: attrs) }
    let out = NSMutableAttributedString()
    for token in s.split(separator: " ") {
        if out.length > 0 { out.append(NSAttributedString(string: "  ", attributes: attrs)) }  // 兩格空白，讓兩個裝置分得開
        let a = style == .battery ? batteryAttachment(String(token), font: font) : deviceAttachment(String(token), font: font)
        out.append(NSAttributedString(attachment: a))
        out.addAttributes(attrs, range: NSRange(location: out.length - 1, length: 1))
    }
    return out
}
