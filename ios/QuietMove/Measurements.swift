import Foundation
import Observation

/// The IP-03 checks. Every run uses a fresh cache so nothing is reused.
@MainActor @Observable
final class Measurements {
    private(set) var lines: [String] = []
    private(set) var activity: String?
    let runner: Runner
    @ObservationIgnored var launchSeconds = 0.0
    @ObservationIgnored private var stopped = false

    init(runner: Runner) { self.runner = runner }

    var text: String { lines.joined(separator: "\n") }

    func stop() {
        stopped = true
        runner.cancel()
    }

    /// About half a minute on a phone. Returns whether every check passed.
    func runChecks() async -> Bool {
        await measure {
            _ = try await self.review("Engine start and 2 short positions", pgn: "1. e4", SearchSettings(hashMB: 32, milliseconds: 150))
            let timed = try await self.review("Sample game, 150 ms per position", SearchSettings(hashMB: 32, milliseconds: 150))
            let fixed = try await self.review("Sample game, 50,000 nodes per position", SearchSettings(hashMB: 32, milliseconds: 150, nodes: 50_000))
            let again = try await self.review("The same 50,000 nodes again", SearchSettings(hashMB: 32, milliseconds: 150, nodes: 50_000))
            self.log("Same first choice, timed and fixed: \(Self.agreement(timed, fixed))")
            self.log("Same first choice, fixed twice: \(Self.agreement(fixed, again))")
            guard Self.moves(fixed) == Self.moves(again) else { throw CoreError(message: "Fixed-node runs differed") }
            try await self.checkCancellation()
        }
    }

    /// Repeats full reviews to show heat, memory growth and battery use.
    func runSustained(minutes: Double) async -> Bool {
        await measure {
            let end = Date().addingTimeInterval(minutes * 60)
            var round = 1
            while Date() < end {
                _ = try await self.review("Round \(round)", SearchSettings(hashMB: 32, milliseconds: 150))
                round += 1
            }
        }
    }

    private func measure(_ body: () async throws -> Void) async -> Bool {
        guard activity == nil, !runner.running else { return false }
        stopped = false
        activity = "Starting"
        defer { activity = nil }
        let version = ProcessInfo.processInfo.operatingSystemVersion
        lines = [
            "Quiet Move measurements \(Date().formatted(.iso8601))",
            "\(Device.model), iOS \(version.majorVersion).\(version.minorVersion).\(version.patchVersion)",
            String(format: "Launch to first screen: %.2f s", launchSeconds),
            "Low Power Mode: \(ProcessInfo.processInfo.isLowPowerModeEnabled ? "on" : "off")",
            conditions("Before"),
        ]
        do {
            try await body()
            log(conditions("After"))
            log("PASSED")
            return true
        } catch {
            log(conditions("After"))
            log(stopped ? "STOPPED" : "FAILED: \(error.localizedDescription)")
            return false
        }
    }

    private func conditions(_ when: String) -> String {
        "\(when): heat \(Device.heat), battery \(Device.battery), memory \(Self.mb(Device.memory))"
    }

    private func log(_ line: String) { lines.append(line) }

    private static func mb(_ bytes: UInt64) -> String { String(format: "%.0f MB", Double(bytes) / 1_048_576) }

    private static func moves(_ r: Report) -> [String] { r.positions.map { $0.bestMove ?? "" } }

    private static func agreement(_ a: Report, _ b: Report) -> String {
        "\(zip(moves(a), moves(b)).filter { $0 == $1 }.count)/\(a.positions.count)"
    }

    private func request(_ pgn: String?, _ settings: SearchSettings, _ cache: URL) -> ReviewRequest {
        ReviewRequest(pgn: pgn ?? ReviewModel.sample, settings: settings, cacheDir: cache.path(percentEncoded: false))
    }

    private func withCache<T>(_ body: (URL) async throws -> T) async throws -> T {
        let cache = URL.temporaryDirectory.appending(path: UUID().uuidString)
        defer { try? FileManager.default.removeItem(at: cache) }
        return try await body(cache)
    }

    private func review(_ name: String, pgn: String? = nil, _ settings: SearchSettings) async throws -> Report {
        activity = name
        let result = try await withCache { try await runner.run(request(pgn, settings, $0)) }
        guard let report = result.report.value, !result.cancelled else { throw CoreError(message: "The review did not finish") }
        let depths = report.positions.filter { $0.bestMove != nil }.map(\.depth).sorted()
        log("\(name): \(result.wallMS) ms, median depth \(depths.isEmpty ? 0 : depths[depths.count / 2]), peak memory \(Self.mb(runner.peakMemory)), heat \(Device.heat)\(runner.rest > 0 ? ", resting \(runner.rest) ms" : "")")
        if lines.count(where: { $0.hasPrefix("Engine: ") }) == 0 {
            log("Engine: \(report.engine), \(report.engineFingerprint ?? "unknown build")")
        }
        return report
    }

    private func checkCancellation() async throws {
        activity = "Cancelling and resuming"
        try await withCache { cache in
            let settings = SearchSettings(hashMB: 32, milliseconds: 150)
            var worst = 0
            for round in 1...5 {
                Task {
                    try? await Task.sleep(for: .milliseconds(round * 170))
                    runner.cancel()
                }
                let result = try await runner.run(request(nil, settings, cache))
                guard result.cancelled else { throw CoreError(message: "Cancellation was ignored") }
                worst = max(worst, result.cancelMS)
                if stopped { throw CoreError(message: "Stopped") }
            }
            log("Slowest of 5 cancellations: \(worst) ms")
            let result = try await runner.run(request(nil, settings, cache))
            guard !result.cancelled, result.report.value != nil else { throw CoreError(message: "The review did not resume") }
            log("Resumed the interrupted review: \(result.wallMS) ms")
            guard worst < 500 else { throw CoreError(message: "Cancellation took longer than 500 ms") }
        }
    }
}
