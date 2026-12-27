import SwiftUI
import UniformTypeIdentifiers

struct ReviewView: View {
    @Bindable var model: ReviewModel
    @State private var importing = false
    @State private var reading = false

    var body: some View {
        Group {
            if model.showsRecap, let game = model.game, let report = model.report, let summary = model.summary {
                RecapView(model: model, game: game, report: report, summary: summary)
            } else {
                board
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Color.paper)
        .fileImporter(isPresented: $importing, allowedContentTypes: [UTType(filenameExtension: "pgn"), .plainText].compactMap { $0 }) {
            model.openFile($0)
        }
        .sheet(isPresented: $reading) { DetailView(model: model) }
        .toolbar {
            if model.report != nil, !model.showsRecap {
                ToolbarItem(placement: .topBarLeading) {
                    Button("Recap", systemImage: "chart.xyaxis.line") { model.showsRecap = true }
                }
            }
            ToolbarItem(placement: .topBarTrailing) {
                Menu("Game", systemImage: "ellipsis.circle") {
                    Button("Open from Files", systemImage: "folder") { importing = true }
                    Button("Open the sample game", systemImage: "book") { model.openSample() }
                    Button("Flip board", systemImage: "arrow.up.arrow.down") { model.flipped.toggle() }
                }
            }
        }
        // Ordinary moves stay silent so the big ones stand out.
        .sensoryFeedback(trigger: model.ply) { _, _ in
            guard !model.showsRecap, let grade = model.badge, Grade.striking.contains(grade) else { return nil }
            return grade == "Brilliant" ? .success : .warning
        }
    }

    private var board: some View {
        VStack(spacing: 0) {
            if let game = model.game, let position = model.position {
                player(top: true, game)
                BoardView(fen: position.fen, played: position.played, flipped: model.flipped, badge: model.badge)
                    .animation(.spring(duration: 0.3, bounce: 0.45), value: position.fen)
                    .contentShape(.rect)
                    .gesture(DragGesture(minimumDistance: 25).onEnded { drag in
                        guard abs(drag.translation.width) > abs(drag.translation.height) else { return }
                        model.move(by: drag.translation.width < 0 ? 1 : -1)
                    })
                player(top: false, game)
                MoveRibbon(model: model, game: game)
                if let alternative = model.alternative { options(alternative) }
                explanation(position)
                navigation
            }
            status
        }
    }

    private func player(top: Bool, _ game: Game) -> some View {
        let white = top == model.flipped
        let name = white ? game.info.white : game.info.black
        let accuracy = white ? model.summary?.white.accuracy : model.summary?.black.accuracy
        return HStack {
            Text(name.isEmpty ? "Unknown player" : name).font(.subheadline.weight(.semibold)).lineLimit(1)
            Spacer()
            if let accuracy {
                Text("Accuracy").font(.caption).foregroundStyle(.secondary)
                Text(String(format: "%.1f", accuracy)).font(.subheadline.weight(.semibold)).monospacedDigit()
            }
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 6)
    }

    // MARK: Played against recommended

    private func options(_ alternative: Alternative) -> some View {
        HStack(spacing: 8) {
            option(.played, title: "Played", grade: model.review?.label ?? "", choice: alternative.played)
            option(.best, title: "Engine", grade: "Best", choice: alternative.best)
        }
        .padding(.horizontal, 12)
        .padding(.top, 6)
    }

    private func option(_ side: ReviewModel.Side, title: String, grade: String, choice: Choice) -> some View {
        let selected = model.side == side
        return Button { selected ? model.closeLine() : model.choose(side) } label: {
            HStack(spacing: 8) {
                BadgeView(label: grade).frame(width: 24, height: 24)
                VStack(alignment: .leading, spacing: 0) {
                    Text(title).font(.caption2).foregroundStyle(.secondary)
                    Text(choice.steps.first?.after ?? "").font(.subheadline.weight(.semibold))
                }
                Spacer(minLength: 0)
                Text(choice.score.text).font(.caption).monospacedDigit().foregroundStyle(.secondary)
            }
            .lineLimit(1)
            .minimumScaleFactor(0.8)
            .padding(.horizontal, 10)
            .frame(maxWidth: .infinity, minHeight: 44)
            .background(Color.card, in: .rect(cornerRadius: 10))
            .overlay { RoundedRectangle(cornerRadius: 10).stroke(selected ? BadgeView.color(grade) : .clear, lineWidth: 2) }
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(selected ? .isSelected : [])
        .accessibilityHint(selected ? "Returns to the game" : "Shows this line on the board")
    }

    // MARK: Explanation

    @ViewBuilder private func explanation(_ position: BoardPosition) -> some View {
        if model.report == nil {
            Text(model.message.isEmpty ? "Review the game to see how good each move was." : model.message)
                .font(.footnote).foregroundStyle(.secondary)
                .frame(maxWidth: .infinity, minHeight: 44, maxHeight: .infinity)
                .padding(.horizontal, 14)
                .layoutPriority(-1)
        } else {
            Button { reading = true } label: {
                VStack(alignment: .leading, spacing: 4) {
                    // The Played and Engine buttons already name the first move.
                    if model.alternative == nil || model.step > 0 { MoveHeading(model: model, position: position) }
                    // Show everything if it fits. Otherwise invite a tap.
                    ViewThatFits(in: .vertical) {
                        VStack(alignment: .leading, spacing: 4) {
                            Text(model.explanation).fixedSize(horizontal: false, vertical: true)
                            if model.side == nil, model.review?.detail != nil {
                                Text("Details").font(.caption.weight(.semibold)).foregroundStyle(Color.accentColor)
                            }
                        }
                        VStack(alignment: .leading, spacing: 2) {
                            Text(model.explanation).lineLimit(2)
                            Text("Tap to read more").font(.caption.weight(.semibold)).foregroundStyle(Color.accentColor)
                        }
                        Text("Tap to read more").font(.caption.weight(.semibold)).foregroundStyle(Color.accentColor)
                    }
                    .font(.footnote)
                    .foregroundStyle(.secondary)
                    Spacer(minLength: 0)
                }
                .padding(10)
                .frame(maxWidth: .infinity, minHeight: 60, maxHeight: .infinity, alignment: .topLeading)
                .background(Color.card, in: .rect(cornerRadius: 12))
                .contentShape(.rect)
            }
            .buttonStyle(.plain)
            .accessibilityHint("Opens the full explanation")
            .padding(.horizontal, 12)
            .padding(.top, 6)
            .layoutPriority(-1)
        }
    }

    // MARK: Controls

    private var navigation: some View {
        HStack(spacing: 0) {
            if model.side == nil {
                jump("Previous key moment", "backward.end.fill", -1)
            } else {
                Button("Back to game", systemImage: "arrow.uturn.backward") { model.closeLine() }
                    .labelStyle(.iconOnly).frame(maxWidth: .infinity, minHeight: 44)
            }
            Button("Previous move", systemImage: "chevron.left") { model.move(by: -1) }
                .labelStyle(.iconOnly).frame(maxWidth: .infinity, minHeight: 44).disabled(!model.canMove(by: -1))
            Button("Next move", systemImage: "chevron.right") { model.move(by: 1) }
                .labelStyle(.iconOnly).frame(maxWidth: .infinity, minHeight: 44).disabled(!model.canMove(by: 1))
            jump("Next key moment", "forward.end.fill", 1)
        }
        .font(.title3)
    }

    private func jump(_ title: String, _ icon: String, _ direction: Int) -> some View {
        let target = model.keyMoment(after: direction)
        return Button(title, systemImage: icon) { if let target { model.go(to: target) } }
            .labelStyle(.iconOnly).frame(maxWidth: .infinity, minHeight: 44).disabled(target == nil)
    }

    @ViewBuilder private var status: some View {
        if model.runner.running {
            VStack(spacing: 4) {
                if model.runner.rest > 0 {
                    Text(ProcessInfo.processInfo.isLowPowerModeEnabled ? "Working more slowly to save power." : "Working more slowly while the phone cools down.")
                        .font(.footnote).foregroundStyle(.secondary)
                }
                HStack {
                    ProgressView(value: Double(model.runner.progress?.done ?? 0), total: Double(max(model.runner.progress?.total ?? 1, 1)))
                    Button("Pause") { model.runner.cancel() }.buttonStyle(.bordered)
                }
            }
            .padding(.horizontal, 14)
            .padding(.bottom, 8)
        } else if model.report == nil {
            HStack {
                PasteButton(payloadType: String.self) { strings in
                    guard let text = strings.first else { return }
                    Task { @MainActor in model.open(text) }
                }
                Button { Task { await model.review() } } label: {
                    Text("Review game").fontWeight(.semibold).foregroundStyle(Color.paper).frame(maxWidth: .infinity)
                }
                .buttonStyle(.borderedProminent)
                .disabled(model.game == nil)
            }
            .padding(.horizontal, 14)
            .padding(.bottom, 8)
        }
    }
}

/// The game's moves under their badges, or the steps of a selected line.
private struct MoveRibbon: View {
    let model: ReviewModel
    let game: Game

    var body: some View {
        ScrollViewReader { proxy in
            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: 4) {
                    if let line = model.line {
                        ForEach(line.steps.indices, id: \.self) { step in
                            chip(line.steps[step].after, badge: nil, selected: step == model.step) { model.show(step: step) }
                                .id("line \(step)")
                        }
                    } else {
                        ForEach(game.positions.indices.dropFirst(), id: \.self) { ply in
                            chip(game.positions[ply].after, badge: model.grade(at: ply), selected: ply == model.ply) { model.go(to: ply) }
                                .id("game \(ply)")
                        }
                    }
                }
                .padding(.horizontal, 12)
            }
            .frame(height: model.report == nil || model.line != nil ? 40 : 60)
            .onChange(of: model.ply) { center(proxy) }
            .onChange(of: model.step) { center(proxy) }
            .onChange(of: model.side) { center(proxy) }
            .onAppear { center(proxy, animated: false) }
        }
    }

    private func center(_ proxy: ScrollViewProxy, animated: Bool = true) {
        let id = model.side == nil ? "game \(max(model.ply, 1))" : "line \(model.step)"
        withAnimation(animated ? .snappy : nil) { proxy.scrollTo(id, anchor: .center) }
    }

    private func chip(_ title: String, badge: String?, selected: Bool, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            VStack(spacing: 3) {
                if let badge { BadgeView(label: badge).frame(width: 24, height: 24) }
                Text(title).font(.footnote.weight(selected ? .semibold : .regular)).foregroundStyle(selected ? .primary : .secondary).fixedSize()
            }
            .padding(.horizontal, 8)
            .frame(minWidth: 52, maxHeight: .infinity)
            .background(selected ? Color.accentColor.opacity(0.25) : .clear, in: .rect(cornerRadius: 10))
            .contentShape(.rect)
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(selected ? .isSelected : [])
    }
}

/// The move, its grade and the score after it.
struct MoveHeading: View {
    let model: ReviewModel
    let position: BoardPosition

    var body: some View {
        HStack(spacing: 8) {
            Text(position.after).font(.headline)
            if let badge = model.badge {
                Text(model.side == .best ? "Engine’s pick" : badge).font(.subheadline.weight(.semibold)).foregroundStyle(.secondary)
            }
            Spacer()
            if let line = model.line {
                if model.step == 0 { Text(line.score.text).monospacedDigit() }
            } else if let report = model.report {
                Text(report.positions[model.ply].score).monospacedDigit()
            }
        }
    }
}

/// The short explanation with the tactic, scores and lines behind it.
struct ExplanationText: View {
    let model: ReviewModel

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(model.explanation)
            if model.side == nil, let tactic = model.review?.tactic {
                Text("\(Text(tactic.name).fontWeight(.semibold)). \(tactic.detail)")
            }
            if model.side == nil, let detail = model.review?.detail {
                Text(detail).font(.footnote).foregroundStyle(.secondary)
            }
        }
        .fixedSize(horizontal: false, vertical: true)
        .multilineTextAlignment(.leading)
    }
}

/// The whole explanation, in a panel that grows with the text.
private struct DetailView: View {
    let model: ReviewModel
    @State private var height: CGFloat = 240

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                if let position = model.position { MoveHeading(model: model, position: position) }
                ExplanationText(model: model)
                if model.side == nil, let label = model.badge {
                    HStack(alignment: .top, spacing: 10) {
                        BadgeView(label: label).frame(width: 26, height: 26)
                        Text("\(Text(label).fontWeight(.semibold)). \(Grade.meaning(label))").font(.footnote).foregroundStyle(.secondary)
                    }
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(20)
            .padding(.top, 8)
            .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
        }
        .scrollBounceBehavior(.basedOnSize)
        .presentationDetents([.height(height), .large])
        .presentationDragIndicator(.visible)
        .presentationBackground(Color.card)
    }
}
