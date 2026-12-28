import Foundation
import NaturalLanguage

/// Convert each input independently. The application never receives a model key.
func vector(_ text: String, embedding: NLEmbedding) -> [Double]? {
    var current = text[...]
    var total = [Double](repeating: 0, count: embedding.dimension)
    while !current.isEmpty {
        let part = current.prefix(128)
        guard let values = embedding.vector(for: String(part)) else { return nil }
        for i in total.indices { total[i] += values[i] * Double(part.count) }
        current = current.dropFirst(part.count)
    }
    let length = sqrt(total.reduce(0) { $0 + $1 * $1 })
    guard length.isFinite, length > 0 else { return nil }
    return total.map { $0 / length }
}

let root = URL(fileURLWithPath: CommandLine.arguments[1], isDirectory: true)
guard let model = NLEmbedding.sentenceEmbedding(for: .simplifiedChinese),
      vector("一份本机测试文档", embedding: model) != nil else { exit(2) }
let ready = root.appendingPathComponent("dimension")
try String(model.dimension).write(to: ready, atomically: true, encoding: .utf8)
while !FileManager.default.fileExists(atPath: root.appendingPathComponent("stop").path) {
    let entries = try FileManager.default.contentsOfDirectory(at: root, includingPropertiesForKeys: nil)
    for item in entries where item.pathExtension == "request" {
        let output = item.deletingPathExtension().appendingPathExtension("response")
        if FileManager.default.fileExists(atPath: output.path) { continue }
        guard let data = try? Data(contentsOf: item),
              let input = try? JSONDecoder().decode([String].self, from: data) else { continue }
        let result = input.compactMap { vector($0, embedding: model) }
        try JSONEncoder().encode(result).write(to: output, options: .atomic)
    }
    Thread.sleep(forTimeInterval: 0.1)
}
