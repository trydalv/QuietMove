import Foundation

struct GameInfo: Decodable {
    let white: String
    let black: String
    let result: String
}

struct BoardPosition: Decodable {
    let fen: String
    let after: String
    let played: String?
    var terminal: String?
    /// Set only for a move inside a compared line.
    var note: String?
}

struct Game: Decodable {
    let info: GameInfo
    let positions: [BoardPosition]
}

struct SearchSettings: Codable, Equatable {
    var threads = 1
    var hashMB = 32
    var milliseconds = 150
    var nodes = 0

    /// A fixed number of nodes gives the same review on every phone.
    static let balanced = SearchSettings(hashMB: 16, nodes: 25_000)
}

struct ReviewRequest: Encodable {
    let pgn: String
    let settings: SearchSettings
    let cacheDir: String
}

struct Tactic: Decodable {
    let name: String
    let detail: String
}

struct MoveReview: Decodable {
    let label: String
    let reason: String?
    let detail: String?
    let tactic: Tactic?
}

struct Score: Decodable {
    let unit: String
    let value: Int

    var text: String {
        if unit == "mate" { return value == 0 ? "#" : (value < 0 ? "−M\(-value)" : "M\(value)") }
        return String(format: "%+.2f", Double(value) / 100)
    }
}

/// One move with the line the engine expects after it.
struct Choice: Decodable {
    let score: Score
    let why: String
    let steps: [BoardPosition]
}

/// A costly move next to the engine's pick, both from the same position.
struct Alternative: Decodable {
    let ply: Int
    let before: Score
    let played: Choice
    let best: Choice
}

struct BadgeArt: Decodable {
    let label: String
    let fill: [Int]
    let icon: Data
}

struct Evaluation: Decodable {
    let unit: String
    let value: Int
    let depth: Int
    let bestMove: String?
    let review: MoveReview?

    var score: String { Score(unit: unit, value: value).text }
}

struct Report: Decodable {
    let engine: String
    let engineFingerprint: String?
    let positions: [Evaluation]
}

struct PlayerStats: Decodable {
    let accuracy: Double?
    let counts: [String: Int]
}

struct Summary: Decodable {
    let white: PlayerStats
    let black: PlayerStats
    /// From -1 for Black to +1 for White, one value per position.
    let advantage: [Double]
}

struct Review: Decodable {
    let report: ReportOrEmpty
    let summary: SummaryOrEmpty
    let alternatives: [Alternative]?
    let cached: Bool
    let cancelled: Bool
    let cancelMS: Int
    let wallMS: Int
}

// A cancelled review has no positions, which Go encodes as null.
struct ReportOrEmpty: Decodable {
    let value: Report?
    init(from decoder: Decoder) throws { value = try? Report(from: decoder) }
}

struct SummaryOrEmpty: Decodable {
    let value: Summary?
    init(from decoder: Decoder) throws { value = try? Summary(from: decoder) }
}

struct ReviewProgress: Decodable, Equatable {
    let phase: String
    let done: Int
    let total: Int
}

struct CoreError: LocalizedError {
    let message: String
    var errorDescription: String? { message }
}

/// Typed access to the shared Go code.
enum Core {
    private struct Envelope<T: Decodable>: Decodable {
        let value: T?
        let error: String?
    }

    private static let queue = DispatchQueue(label: "quietmove.review", qos: .userInitiated)

    private static func decode<T: Decodable>(_ raw: UnsafeMutablePointer<CChar>?) throws -> T {
        guard let raw else { throw CoreError(message: "No reply from the chess core") }
        defer { QMFree(raw) }
        let reply = try JSONDecoder().decode(Envelope<T>.self, from: Data(bytes: raw, count: strlen(raw)))
        if let value = reply.value { return value }
        throw CoreError(message: reply.error ?? "Empty reply from the chess core")
    }

    private static func call(_ text: String, _ function: (UnsafeMutablePointer<CChar>?) -> UnsafeMutablePointer<CChar>?) -> UnsafeMutablePointer<CChar>? {
        text.withCString { function(UnsafeMutablePointer(mutating: $0)) }
    }

    static func game(_ pgn: String) throws -> Game {
        try decode(call(pgn) { QMGame($0) })
    }

    static func pieces() throws -> [String: Data] { try decode(QMPieces()) }

    static func badges() throws -> [BadgeArt] { try decode(QMBadges()) }

    static func progress() -> ReviewProgress? { try? decode(QMProgress()) }

    static func cancel() { QMCancel() }

    static func rest(milliseconds: Int32) { QMRest(milliseconds) }

    /// Runs on its own queue because the call blocks until the review ends.
    static func review(_ request: ReviewRequest) async throws -> Review {
        let text = String(decoding: try JSONEncoder().encode(request), as: UTF8.self)
        return try await withCheckedThrowingContinuation { continuation in
            queue.async {
                continuation.resume(with: Result { try decode(call(text) { QMReview($0) }) })
            }
        }
    }
}
