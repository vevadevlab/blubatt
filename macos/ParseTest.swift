// 解析測試：讀 <dir>/*.txt 與同名 .expected 比對；任一不符即非零結束。
import Foundation

@main
struct ParseTest {
    static func main() {
        let dir = CommandLine.arguments.count > 1 ? CommandLine.arguments[1] : "testdata/pmset"
        let files = ((try? FileManager.default.contentsOfDirectory(atPath: dir)) ?? []).filter { $0.hasSuffix(".txt") }.sorted()
        var failed = 0
        for f in files {
            let base = String(f.dropLast(4))
            guard let input = try? String(contentsOfFile: "\(dir)/\(f)", encoding: .utf8),
                  let exp = try? String(contentsOfFile: "\(dir)/\(base).expected", encoding: .utf8) else {
                print("FAIL \(base)：讀檔失敗"); failed += 1; continue
            }
            let want = exp.trimmingCharacters(in: .newlines)
            let got = parseMenuTitle(input).expected
            if got == want { print("PASS \(base)") } else { print("FAIL \(base)：期望 [\(want)] 實得 [\(got)]"); failed += 1 }
        }
        if files.isEmpty { print("FAIL：找不到測試檔"); exit(1) }
        print("\(files.count - failed)/\(files.count) 通過")
        exit(failed == 0 ? 0 : 1)
    }
}
