import Foundation
import Observation

@MainActor @Observable
final class ReviewModel {
    private(set) var game: Game?
    private(set) var report: Report?
    private(set) var summary: Summary?
    private(set) var message = ""
    var ply = 0
    var flipped = false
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
            ply = 0
            report = nil
            summary = nil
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
            message = result.cached ? "Loaded the saved review." : String(format: "Reviewed in %.1f s.", Double(result.wallMS) / 1000)
        } catch {
            message = error.localizedDescription
        }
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
        let url = URL.cachesDirectory.appending(path: "Reviews")
        try? FileManager.default.createDirectory(at: url, withIntermediateDirectories: true, attributes: [.protectionKey: FileProtectionType.complete])
        return url.path(percentEncoded: false)
    }
}
