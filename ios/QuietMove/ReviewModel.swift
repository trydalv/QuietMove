import Foundation
import Observation

@MainActor @Observable
final class ReviewModel {
    private(set) var game: Game?
    private(set) var report: Report?
    private(set) var summary: Summary?
    private(set) var message = ""
    private(set) var alternatives: [Int: Alternative] = [:]
    private(set) var ply = 0
    /// The line on the board instead of the game, if one is selected.
    private(set) var side: Side?
    private(set) var step = 0
    var showsRecap = false
    var flipped = false

    enum Side { case played, best }

    let runner: Runner
    @ObservationIgnored private var pgn = ""
    @ObservationIgnored private var resumeOnReturn = false

    init(runner: Runner) {
        self.runner = runner
        openSample()
    }

    static var sample: String {
        guard let url = Bundle.main.url(forResource: "sample", withExtension: "pgn") else { return "" }
        return (try? String(contentsOf: url, encoding: .utf8)) ?? ""
    }

    func openSample() { open(Self.sample) }

    /// A bad import reports an error and leaves the open game alone.
    func open(_ text: String) {
        guard !runner.running else { return }
        do {
            game = try Core.game(text)
            pgn = text
            go(to: 0)
            report = nil
            summary = nil
            alternatives = [:]
            showsRecap = false
            message = ""
        } catch {
            message = error.localizedDescription
        }
    }

    func openFile(_ result: Result<URL, Error>) {
        do {
            let url = try result.get()
            let scoped = url.startAccessingSecurityScopedResource()
            defer { if scoped { url.stopAccessingSecurityScopedResource() } }
            guard let file = try? FileHandle(forReadingFrom: url) else { throw CoreError(message: "Could not read that file") }
            defer { try? file.close() }
            let data = try file.read(upToCount: 1_048_577) ?? Data()
            guard data.count <= 1_048_576 else { throw CoreError(message: "This file is larger than 1 MB") }
            open(String(decoding: data, as: UTF8.self))
        } catch {
            message = error.localizedDescription
        }
    }

    func review() async {
        message = ""
        do {
            let result = try await runner.run(ReviewRequest(pgn: pgn, settings: .balanced, cacheDir: Self.cacheDirectory()))
            if result.cancelled {
                message = "Paused. Review again to continue where it stopped."
                return
            }
            report = result.report.value
            summary = result.summary.value
            alternatives = Dictionary((result.alternatives ?? []).map { ($0.ply, $0) }) { first, _ in first }
            showsRecap = report != nil
            message = result.cached ? "Loaded the saved review." : String(format: "Reviewed in %.1f s.", Double(result.wallMS) / 1000)
        } catch {
            message = error.localizedDescription
        }
    }

    /// What to say about the board, including each step of a selected line.
    var explanation: String {
        if let line, let position {
            return step == 0 ? line.why : (position.note ?? "\(position.after) continues the engine’s line.")
        }
        if let reason = review?.reason, !reason.isEmpty { return reason }
        return "The starting position. Swipe the board or tap a move to begin."
    }

    /// Reviews the sample and visits every move and line, like a person would.
    func selfTest() async -> String? {
        openSample()
        await review()
        guard let game, report != nil, showsRecap else { return "no review: \(message)" }
        guard BadgeView.count == Grade.all.count else { return "only \(BadgeView.count) badges" }
        for ply in game.positions.indices.dropFirst() {
            go(to: ply)
            guard badge != nil, review?.reason?.isEmpty == false else { return "move \(ply) has no explanation" }
            guard alternative != nil else { continue }
            for side in [Side.played, .best] {
                choose(side)
                guard let line, !line.steps.isEmpty, !line.why.isEmpty else { return "move \(ply) has an empty line" }
                while canMove(by: 1) { move(by: 1) }
                guard step == line.steps.count - 1 else { return "move \(ply) stopped early" }
            }
        }
        return alternatives.isEmpty ? "no comparisons in the sample game" : nil
    }

    // MARK: Navigation

    var alternative: Alternative? { alternatives[ply] }

    /// The selected line, or nil while the game itself is on the board.
    var line: Choice? {
        guard let alternative, let side else { return nil }
        return side == .played ? alternative.played : alternative.best
    }

    var position: BoardPosition? {
        if let line, line.steps.indices.contains(step) { return line.steps[step] }
        guard let game, game.positions.indices.contains(ply) else { return nil }
        return game.positions[ply]
    }

    var review: MoveReview? {
        guard let report, report.positions.indices.contains(ply) else { return nil }
        return report.positions[ply].review
    }

    func grade(at ply: Int) -> String? {
        guard let report, report.positions.indices.contains(ply) else { return nil }
        return report.positions[ply].review?.label
    }

    /// Only the first move of a line has been graded.
    var badge: String? {
        guard side != nil else { return review?.label }
        return step == 0 ? (side == .best ? "Best" : review?.label) : nil
    }

    func go(to ply: Int) {
        self.ply = min(max(ply, 0), (game?.positions.count ?? 1) - 1)
        side = nil
        step = 0
    }

    func choose(_ side: Side) {
        guard alternative != nil else { return }
        self.side = side
        step = 0
    }

    func closeLine() {
        side = nil
        step = 0
    }

    func show(step: Int) {
        guard let line else { return }
        self.step = min(max(step, 0), line.steps.count - 1)
    }

    func canMove(by offset: Int) -> Bool {
        if let line { return line.steps.indices.contains(step + offset) }
        return game?.positions.indices.contains(ply + offset) ?? false
    }

    func move(by offset: Int) {
        guard canMove(by: offset) else { return }
        if side != nil { show(step: step + offset) } else { go(to: ply + offset) }
    }

    func keyMoment(after direction: Int) -> Int? {
        guard let report else { return nil }
        let found = report.positions.indices.filter { Grade.key.contains(grade(at: $0) ?? "") }
        return direction > 0 ? found.first { $0 > ply } : found.last { $0 < ply }
    }

    /// iOS suspends the app soon after it leaves the screen.
    func leave() {
        resumeOnReturn = resumeOnReturn || runner.running
        runner.cancel()
    }

    func returned() async {
        guard resumeOnReturn else { return }
        while runner.running { try? await Task.sleep(for: .milliseconds(50)) }
        resumeOnReturn = false
        await review()
    }

    /// Unreadable while the phone is locked, and never part of a backup.
    private static func cacheDirectory() -> String {
        let url = URL.cachesDirectory.appending(path: "Reviews-2")
        // The first prototype saved reviews without the lines shown now.
        try? FileManager.default.removeItem(at: URL.cachesDirectory.appending(path: "Reviews"))
        try? FileManager.default.createDirectory(at: url, withIntermediateDirectories: true, attributes: [.protectionKey: FileProtectionType.complete])
        return url.path(percentEncoded: false)
    }
}
