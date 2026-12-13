// blubatt：選單列顯示連在本機的 Logitech 鍵盤與滑鼠電量（解析見 Parse.swift）。
import AppKit

let pollInterval: TimeInterval = 15  // 輪詢間隔（秒），單一常數

func readPmset() -> MenuTitle {
    let p = Process()
    p.executableURL = URL(fileURLWithPath: ProcessInfo.processInfo.environment["BLUBATT_PMSET"] ?? "/usr/bin/pmset")
    p.arguments = ["-g", "accps"]
    let pipe = Pipe()
    p.standardOutput = pipe
    p.standardError = FileHandle.nullDevice
    do { try p.run() } catch { return .error }
    let data = pipe.fileHandleForReading.readDataToEndOfFile()  // 先讀完再等結束
    p.waitUntilExit()
    guard p.terminationStatus == 0 else { return .error }
    return parseMenuTitle(String(decoding: data, as: UTF8.self))
}

final class AppDelegate: NSObject, NSApplicationDelegate {
    let statusItem = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
    var timer: Timer?

    func applicationDidFinishLaunching(_ notification: Notification) {
        let menu = NSMenu()
        menu.addItem(NSMenuItem(title: "結束 blubatt", action: #selector(NSApplication.terminate(_:)), keyEquivalent: ""))
        statusItem.menu = menu
        refresh()
        timer = Timer.scheduledTimer(withTimeInterval: pollInterval, repeats: true) { [weak self] _ in self?.refresh() }
    }

    func refresh() {
        switch readPmset() {
        case .hidden:
            statusItem.isVisible = false
        case .error:
            statusItem.button?.title = "?"
            statusItem.isVisible = true
        case .text(let s):
            statusItem.button?.attributedTitle = renderMenuTitle(s)
            statusItem.isVisible = true
        }
    }
}

@main
struct Main {
    static func main() {
        let app = NSApplication.shared
        app.setActivationPolicy(.accessory)
        let delegate = AppDelegate()
        app.delegate = delegate
        app.run()
    }
}
