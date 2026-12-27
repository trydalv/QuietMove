import SwiftUI
import UniformTypeIdentifiers

struct ReviewView: View {
    @Bindable var model: ReviewModel
    @State private var importing = false

    var body: some View {
        VStack(spacing: 12) {
            if let game = model.game {
                let position = game.positions[model.ply]
                player(game.info.black, accuracy: model.summary?.black.accuracy)
                BoardView(fen: position.fen, played: position.played, flipped: model.flipped)
                    .layoutPriority(1) // The move list takes what is left.
                player(game.info.white, accuracy: model.summary?.white.accuracy)
                navigation(last: game.positions.count - 1)
                caption(position)
                moves(game)
            }
            status
        }
        .padding(.horizontal)
        .background(Color.paper)
        .fileImporter(isPresented: $importing, allowedContentTypes: [UTType(filenameExtension: "pgn"), .plainText].compactMap { $0 }) {
            model.openFile($0)
        }
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Menu("Game", systemImage: "ellipsis.circle") {
                    Button("Open from Files", systemImage: "folder") { importing = true }
                    Button("Open the sample game", systemImage: "book") { model.openSample() }
                    Button("Flip board", systemImage: "arrow.up.arrow.down") { model.flipped.toggle() }
                }
            }
        }
    }

    private func player(_ name: String, accuracy: Double?) -> some View {
        HStack {
            Text(name.isEmpty ? "Unknown player" : name).font(.headline).lineLimit(1)
            Spacer()
            if let accuracy {
                Text("Accuracy").font(.caption).foregroundStyle(.secondary)
                Text(String(format: "%.1f", accuracy)).monospacedDigit()
            }
        }
    }

    private func navigation(last: Int) -> some View {
        HStack {
            step("First move", "backward.end.fill", to: 0, enabled: model.ply > 0)
            step("Previous move", "chevron.left", to: model.ply - 1, enabled: model.ply > 0)
            step("Next move", "chevron.right", to: model.ply + 1, enabled: model.ply < last)
            step("Last move", "forward.end.fill", to: last, enabled: model.ply < last)
        }
    }

    private func step(_ title: String, _ icon: String, to ply: Int, enabled: Bool) -> some View {
        Button(title, systemImage: icon) { model.ply = ply }
            .labelStyle(.iconOnly)
            .frame(maxWidth: .infinity, minHeight: 44)
            .disabled(!enabled)
    }

    @ViewBuilder private func caption(_ position: BoardPosition) -> some View {
        let evaluation = model.report?.positions[model.ply]
        HStack(alignment: .firstTextBaseline) {
            Text(position.after).font(.headline)
            if let review = evaluation?.review {
                Text(review.label).foregroundStyle(Color.accentColor)
                if let best = review.recommended, review.label != "Best" { Text("Best: \(best)").foregroundStyle(.secondary) }
            }
            Spacer()
            if let evaluation { Text(evaluation.score).monospacedDigit() }
        }
    }

    private func moves(_ game: Game) -> some View {
        ScrollViewReader { proxy in
            ScrollView {
                LazyVGrid(columns: [GridItem(.flexible()), GridItem(.flexible())], alignment: .leading, spacing: 4) {
                    ForEach(1..<game.positions.count, id: \.self) { ply in
                        Button { model.ply = ply } label: {
                            HStack {
                                Text(game.positions[ply].after)
                                Spacer()
                                Text(model.report?.positions[ply].review?.label ?? "").font(.caption).foregroundStyle(.secondary)
                            }
                            .padding(8)
                            .background(ply == model.ply ? Color.accentColor.opacity(0.25) : .clear, in: .rect(cornerRadius: 6))
                        }
                        .buttonStyle(.plain)
                        .id(ply)
                    }
                }
            }
            .onChange(of: model.ply) { proxy.scrollTo(model.ply) }
        }
        .frame(minHeight: 88)
    }

    @ViewBuilder private var status: some View {
        if !model.message.isEmpty { Text(model.message).font(.footnote).foregroundStyle(.secondary) }
        if model.runner.running, model.runner.rest > 0 {
            Text(ProcessInfo.processInfo.isLowPowerModeEnabled ? "Working more slowly to save power." : "Working more slowly while the phone cools down.")
                .font(.footnote).foregroundStyle(.secondary)
        }
        HStack {
            if model.runner.running {
                ProgressView(value: Double(model.runner.progress?.done ?? 0), total: Double(max(model.runner.progress?.total ?? 1, 1)))
                Button("Pause") { model.runner.cancel() }.buttonStyle(.bordered)
            } else {
                PasteButton(payloadType: String.self) { strings in
                    guard let text = strings.first else { return }
                    Task { @MainActor in model.open(text) }
                }
                Button { Task { await model.review() } } label: { Text("Review game").fontWeight(.semibold).foregroundStyle(Color.paper).frame(maxWidth: .infinity) }
                    .buttonStyle(.borderedProminent)
                    .disabled(model.game == nil)
            }
        }
        .padding(.bottom, 8)
    }
}
