// 純函式：解析 `pmset -g accps` 輸出，供 app 與測試共用（不 import AppKit）。
import Foundation

enum MenuTitle: Equatable {
    case hidden          // 沒有任何鍵盤或滑鼠：不顯示項目
    case error           // 讀取異常：顯示 ?
    case text(String)    // 顯示字串

    /// 對應測試檔 .expected 的單行內容
    var expected: String {
        switch self {
        case .hidden: return "<hidden>"
        case .error: return "?"
        case .text(let s): return s
        }
    }
}

enum Kind { case keyboard, mouse, other }

/// 名稱規則（轉大寫後比對）
func kind(of name: String) -> Kind {
    let u = name.uppercased()
    if u.contains("KEYS") || u.contains("KEYBOARD") || startsWithLetterDigit(u, "K") { return .keyboard }
    if u.contains("MOUSE") || u.contains("ANYWHERE") || u.contains("MASTER") || startsWithLetterDigit(u, "M") { return .mouse }
    return .other
}

private func startsWithLetterDigit(_ s: String, _ letter: Character) -> Bool {
    let c = Array(s)
    return c.count >= 2 && c[0] == letter && c[1].isASCII && c[1].isNumber
}

/// tab 之後第一個「數字%」；超出 0–100 或找不到回傳 nil
private func percent(in line: Substring) -> Int? {
    guard let tab = line.firstIndex(of: "\t") else { return nil }
    var digits = ""
    for ch in line[line.index(after: tab)...] {
        if ch.isASCII && ch.isNumber { digits.append(ch); continue }
        if ch == "%" && !digits.isEmpty {
            guard let n = Int(digits), n <= 100 else { return nil }
            return n
        }
        digits = ""
    }
    return nil
}

func parseMenuTitle(_ output: String) -> MenuTitle {
    let lines = output.split(separator: "\n", omittingEmptySubsequences: false)
    guard let first = lines.first(where: { !$0.trimmingCharacters(in: .whitespaces).isEmpty }),
          first.hasPrefix("Now drawing from") else { return .error }

    var keyboards: [Int] = []
    var mice: [Int] = []
    for line in lines where line.hasPrefix(" -") {
        let rest = line.dropFirst(2)
        guard let r = rest.range(of: " (id=", options: .backwards) else { continue }
        let name = String(rest[rest.startIndex..<r.lowerBound])
        if name.trimmingCharacters(in: .whitespaces).isEmpty { continue }  // 空名行（如 AirPods 充電盒）
        let k = kind(of: name)
        if k == .other { continue }
        guard let p = percent(in: line) else { return .error }
        if k == .keyboard { keyboards.append(p) } else { mice.append(p) }
    }

    let parts = keyboards.map { "⌨\($0)" + ($0 <= 20 ? "⚠" : "") }
              + mice.map { "🖱\($0)" + ($0 <= 20 ? "⚠" : "") }
    return parts.isEmpty ? .hidden : .text(parts.joined(separator: " "))
}
