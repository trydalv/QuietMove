import SwiftUI

/// Draws one position using the desktop artwork.
struct BoardView: View {
    let fen: String
    let played: String?
    let flipped: Bool
    var badge: String?

    private static let art: [Character: Image] = {
        var images: [Character: Image] = [:]
        for (key, data) in (try? Core.pieces()) ?? [:] {
            if let letter = key.first, let image = UIImage(data: data) { images[letter] = Image(uiImage: image) }
        }
        return images
    }()

    private static let names: [Character: String] = ["p": "pawn", "n": "knight", "b": "bishop", "r": "rook", "q": "queen", "k": "king"]

    /// Rank 8 first, matching FEN.
    private var squares: [Character?] {
        var list: [Character?] = []
        for c in fen.prefix(while: { $0 != " " }) where c != "/" {
            if let empty = c.wholeNumberValue {
                list += Array(repeating: nil, count: empty)
            } else {
                list.append(c)
            }
        }
        return list.count == 64 ? list : Array(repeating: nil, count: 64)
    }

    private func name(_ index: Int) -> String {
        "\("abcdefgh".map { String($0) }[index % 8])\(8 - index / 8)"
    }

    var body: some View {
        let squares = squares
        let moved: Set<String> = played.map { [String($0.prefix(2)), String($0.dropFirst(2).prefix(2))] } ?? []
        VStack(spacing: 0) {
            ForEach(0..<8, id: \.self) { row in
                HStack(spacing: 0) {
                    ForEach(0..<8, id: \.self) { column in
                        let index = flipped ? 63 - (row * 8 + column) : row * 8 + column
                        square(squares[index], name: name(index), light: (row + column).isMultiple(of: 2), moved: moved.contains(name(index)))
                    }
                }
            }
        }
        .aspectRatio(1, contentMode: .fit)
        .overlay {
            GeometryReader { area in
                if let badge, let spot = target {
                    let cell = area.size.width / 8
                    let size = cell * 0.46
                    let x = min((spot.column + 1) * cell, area.size.width - size / 2)
                    let y = max(spot.row * cell, size / 2)
                    // Sits on the corner of the square, inside the board.
                    BadgeView(label: badge)
                        .frame(width: size, height: size)
                        .position(x: x, y: y)
                        .id("\(fen) \(badge)")
                        .transition(.scale(scale: 0.2).combined(with: .opacity))
                }
            }
            .allowsHitTesting(false)
        }
    }

    /// Column and row of the square the last move ended on.
    private var target: (column: CGFloat, row: CGFloat)? {
        guard let end = played?.dropFirst(2).prefix(2), end.count == 2,
              let file = "abcdefgh".firstIndex(of: end.first!), let rank = end.last?.wholeNumberValue else { return nil }
        let column = "abcdefgh".distance(from: "abcdefgh".startIndex, to: file)
        return flipped ? (CGFloat(7 - column), CGFloat(rank - 1)) : (CGFloat(column), CGFloat(8 - rank))
    }

    private func square(_ piece: Character?, name: String, light: Bool, moved: Bool) -> some View {
        ZStack {
            light ? Color.boardLight : Color.boardDark
            if moved { Color.yellow.opacity(0.35) }
            if let piece, let image = Self.art[piece] {
                image.resizable().scaledToFit()
            }
        }
        .accessibilityElement()
        .accessibilityLabel(piece.map { "\(name), \($0.isUppercase ? "white" : "black") \(Self.names[Character($0.lowercased())] ?? "piece")" } ?? name)
        .accessibilityHidden(piece == nil)
    }
}
