// 顯示端：把 Parse 產生的標題字串轉成 NSAttributedString（⌨／🖱 換成 SF Symbols，顏色跟隨選單列）。
import AppKit

private let symbolNames: [Character: String] = ["⌨": "keyboard", "🖱": "computermouse", "⚠": "exclamationmark.triangle"]

func menuBarTitleFont() -> NSFont {
    let base = NSFont.menuBarFont(ofSize: 0)
    return NSFont.monospacedDigitSystemFont(ofSize: base.pointSize, weight: .regular)
}

/// 非 template 圖：每次繪製時才以當下外觀的 labelColor 上色，所以淺深色與選單列顏色變化都不用重繪。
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

func renderMenuTitle(_ s: String) -> NSAttributedString {
    let font = menuBarTitleFont()
    let attrs: [NSAttributedString.Key: Any] = [.font: font, .foregroundColor: NSColor.labelColor]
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
