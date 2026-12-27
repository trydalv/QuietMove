import Foundation
import Observation

/// Runs one review at a time and samples progress and memory while it works.
@MainActor @Observable
final class Runner {
    private(set) var running = false
    private(set) var progress: ReviewProgress?
    private(set) var peakMemory: UInt64 = 0
    /// Pause between positions while the phone is hot or saving power.
    private(set) var rest: Int32 = 0
    @ObservationIgnored private var wantsCancel = false

    func run(_ request: ReviewRequest) async throws -> Review {
        guard !running else { throw CoreError(message: "Another review is running") }
        running = true
        wantsCancel = false
        progress = nil
        peakMemory = Device.memory
        updateRest()
        let sampler = Task {
            while !Task.isCancelled {
                // Repeat the request in case the review had not started yet.
                if wantsCancel { Core.cancel() }
                updateRest()
                progress = Core.progress()
                peakMemory = max(peakMemory, Device.memory)
                try? await Task.sleep(for: .milliseconds(50))
            }
        }
        defer {
            sampler.cancel()
            running = false
        }
        return try await Core.review(request)
    }

    private func updateRest() {
        let wanted = Device.rest
        Core.rest(milliseconds: wanted)
        if rest != wanted { rest = wanted }
    }

    func cancel() {
        guard running else { return }
        wantsCancel = true
        Core.cancel()
    }
}
