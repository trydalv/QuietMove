import SwiftUI

/// The first screen after a review: result, accuracy, turning points, badges.
struct RecapView: View {
    let model: ReviewModel
    let game: Game
    let report: Report
    let summary: Summary

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                VStack(alignment: .leading, spacing: 2) {
                    Text(result).font(.title2.weight(.bold))
                    Text(ending).font(.subheadline).foregroundStyle(.secondary)
                }
                HStack(spacing: 10) {
                    accuracy(game.info.white, summary.white.accuracy)
                    accuracy(game.info.black, summary.black.accuracy)
                }
                graph.frame(height: 150)
                counts
            }
            .padding(16)
        }
        .safeAreaInset(edge: .bottom) {
            Button { open(0) } label: {
                Text("Step through the game").fontWeight(.semibold).foregroundStyle(Color.paper).frame(maxWidth: .infinity)
            }
            .buttonStyle(.borderedProminent)
            .controlSize(.large)
            .padding(.horizontal, 16)
            .padding(.vertical, 8)
            .background(Color.paper)
        }
    }

    private func open(_ ply: Int) {
        model.go(to: ply)
        model.showsRecap = false
    }

    private var result: String {
        switch game.info.result {
        case "1-0": "White won"
        case "0-1": "Black won"
        case "1/2-1/2": "Draw"
        default: "Game review"
        }
    }

    private var ending: String {
        let moves = game.positions.count / 2
        return switch game.positions.last?.terminal {
        case "checkmate"?: "Checkmate on move \(moves)"
        case "stalemate"?: "Stalemate on move \(moves)"
        default: moves == 1 ? "1 move" : "\(moves) moves"
        }
    }

    private func accuracy(_ name: String, _ value: Double?) -> some View {
        VStack(alignment: .leading, spacing: 0) {
            Text(value.map { String(format: "%.1f", $0) } ?? "–").font(.title.weight(.bold)).monospacedDigit()
            Text(name.isEmpty ? "Unknown player" : name).font(.caption).foregroundStyle(.secondary).lineLimit(1)
        }
        .padding(12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Color.card, in: .rect(cornerRadius: 12))
        .accessibilityElement(children: .combine)
        .accessibilityLabel("\(name), accuracy \(value.map { String(format: "%.1f", $0) } ?? "not available")")
    }

    // MARK: Graph

    private var graph: some View {
        GeometryReader { area in
            let size = area.size
            ZStack {
                Path { path in
                    path.move(to: CGPoint(x: 0, y: size.height))
                    for i in summary.advantage.indices { path.addLine(to: point(i, in: size)) }
                    path.addLine(to: CGPoint(x: size.width, y: size.height))
                }
                .fill(Color.accentColor.opacity(0.15))
                Path { path in
                    path.move(to: CGPoint(x: 0, y: size.height / 2))
                    path.addLine(to: CGPoint(x: size.width, y: size.height / 2))
                }
                .stroke(Color.secondary.opacity(0.5), style: StrokeStyle(lineWidth: 1, dash: [4, 4]))
                Path { path in
                    for i in summary.advantage.indices {
                        i == 0 ? path.move(to: point(i, in: size)) : path.addLine(to: point(i, in: size))
                    }
                }
                .stroke(Color.accentColor, lineWidth: 2)
                ForEach(markers(in: size)) { marker in
                    Button { open(marker.ply) } label: {
                        BadgeView(label: marker.label).frame(width: 24, height: 24).frame(width: 32, height: 32).contentShape(.circle)
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel("\(game.positions[marker.ply].after), \(marker.label)")
                    .position(marker.point)
                }
            }
        }
    }

    private func point(_ i: Int, in size: CGSize) -> CGPoint {
        CGPoint(x: size.width * Double(i) / Double(max(summary.advantage.count - 1, 1)), y: size.height * (0.5 - 0.4 * summary.advantage[i]))
    }

    private struct Marker: Identifiable {
        let ply: Int
        let label: String
        let point: CGPoint
        var id: Int { ply }
    }

    /// Key moments, with neighbors moved apart so that no badge hides another.
    private func markers(in size: CGSize) -> [Marker] {
        var placed: [Marker] = []
        let offsets: [CGFloat] = [0, 27, -27, 54, -54]
        for ply in report.positions.indices where ply < summary.advantage.count {
            guard let label = model.grade(at: ply), Grade.key.contains(label) else { continue }
            let home = point(ply, in: size)
            let x = min(max(home.x, 12), size.width - 12)
            // A long game can run out of room. The ribbon still shows them all.
            for offset in offsets {
                let spot = CGPoint(x: x, y: home.y + offset)
                guard spot.y >= 12, spot.y <= size.height - 12,
                      !placed.contains(where: { hypot($0.point.x - spot.x, $0.point.y - spot.y) < 25 }) else { continue }
                placed.append(Marker(ply: ply, label: label, point: spot))
                break
            }
        }
        return placed
    }

    // MARK: Badge counts

    private var counts: some View {
        Grid(horizontalSpacing: 14, verticalSpacing: 9) {
            GridRow {
                Text("White").frame(maxWidth: .infinity, alignment: .trailing)
                Color.clear.frame(width: 26, height: 1)
                Text("Black").frame(maxWidth: .infinity, alignment: .leading)
            }
            .font(.caption).foregroundStyle(.secondary)
            ForEach(Grade.all.filter { total($0) > 0 }, id: \.self) { label in
                GridRow {
                    HStack {
                        Text(label).foregroundStyle(.secondary)
                        Spacer()
                        Text("\(summary.white.counts[label] ?? 0)").monospacedDigit()
                    }
                    BadgeView(label: label).frame(width: 26, height: 26)
                    Text("\(summary.black.counts[label] ?? 0)").monospacedDigit().frame(maxWidth: .infinity, alignment: .leading)
                }
                .font(.subheadline)
            }
        }
    }

    private func total(_ label: String) -> Int { (summary.white.counts[label] ?? 0) + (summary.black.counts[label] ?? 0) }
}
