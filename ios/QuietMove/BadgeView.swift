import SwiftUI

/// The desktop badge: a colored disc with an ivory rim and the grade's symbol.
struct BadgeView: View {
    let label: String

    private static let art: [String: (fill: Color, icon: Image)] = {
        var found: [String: (fill: Color, icon: Image)] = [:]
        for badge in (try? Core.badges()) ?? [] where badge.fill.count == 3 {
            guard let image = UIImage(data: badge.icon) else { continue }
            let fill = Color(red: Double(badge.fill[0]) / 255, green: Double(badge.fill[1]) / 255, blue: Double(badge.fill[2]) / 255)
            found[badge.label] = (fill, Image(uiImage: image))
        }
        return found
    }()

    static var count: Int { art.count }

    static func color(_ label: String) -> Color { art[label]?.fill ?? .gray }

    var body: some View {
        if let badge = Self.art[label] {
            GeometryReader { area in
                ZStack {
                    Circle().fill(Color(red: 247 / 255, green: 243 / 255, blue: 232 / 255))
                    Circle().fill(badge.fill).padding(area.size.width * 0.055)
                    badge.icon.resizable().scaledToFit()
                }
            }
            .aspectRatio(1, contentMode: .fit)
            .accessibilityElement()
            .accessibilityLabel(label)
        }
    }
}

enum Grade {
    /// Best first, matching the desktop order.
    static let all = ["Brilliant", "Great", "Only Move", "Best", "Excellent", "Good", "Forced", "Inaccuracy", "Mistake", "Missed Chance", "Missed Win", "Blunder"]
    static let key: Set = ["Brilliant", "Great", "Only Move", "Mistake", "Missed Chance", "Missed Win", "Blunder"]
    static let striking: Set = ["Brilliant", "Missed Chance", "Missed Win", "Blunder"]

    static func meaning(_ label: String) -> String {
        switch label {
        case "Brilliant": "A sound piece sacrifice that the engine confirms."
        case "Great": "Clearly better than the next best move."
        case "Only Move": "The one move that keeps a win or avoids a likely loss."
        case "Best": "The engine’s first choice, or checkmate."
        case "Excellent": "Costs less than 2% of the expected score."
        case "Good": "Costs 2 to 5% of the expected score."
        case "Forced": "There was only one legal move."
        case "Inaccuracy": "Costs 5 to 10% of the expected score."
        case "Mistake": "Costs 10 to 20% of the expected score."
        case "Missed Chance": "Lets a winning advantage slip."
        case "Missed Win": "Lets a forced checkmate slip."
        case "Blunder": "Costs 20% or more of the expected score."
        default: ""
        }
    }
}
