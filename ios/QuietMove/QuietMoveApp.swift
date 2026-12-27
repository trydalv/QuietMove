import SwiftUI

extension Color {
    static let paper = Color(red: 0x14 / 255, green: 0x1c / 255, blue: 0x19 / 255)
    static let card = Color(red: 0x20 / 255, green: 0x2b / 255, blue: 0x27 / 255)
    static let boardLight = Color(red: 242 / 255, green: 218 / 255, blue: 182 / 255)
    static let boardDark = Color(red: 177 / 255, green: 124 / 255, blue: 86 / 255)
}

@main
struct QuietMoveApp: App {
    @State private var model: ReviewModel
    @State private var measurements: Measurements
    @State private var timed = false
    @Environment(\.scenePhase) private var phase

    init() {
        let runner = Runner()
        _model = State(initialValue: ReviewModel(runner: runner))
        _measurements = State(initialValue: Measurements(runner: runner))
    }

    var body: some Scene {
        WindowGroup {
            TabView {
                Tab("Review", systemImage: "checkerboard.rectangle") {
                    NavigationStack { ReviewView(model: model).navigationTitle("Quiet Move").navigationBarTitleDisplayMode(.inline) }
                }
                Tab("Measure", systemImage: "gauge.with.needle") {
                    NavigationStack { MeasurementsView(measurements: measurements) }
                }
                Tab("Notices", systemImage: "doc.text") { NavigationStack { NoticesView() } }
            }
            .tint(Color(red: 0x99 / 255, green: 0xdd / 255, blue: 0xbb / 255))
            .preferredColorScheme(.dark)
            .task {
                if !timed {
                    timed = true
                    measurements.launchSeconds = Device.sinceLaunch
                }
                if CommandLine.arguments.contains("-selftest") { await selfTest() }
            }
        }
        .onChange(of: phase) { _, phase in
            switch phase {
            case .background where measurements.activity != nil: measurements.stop()
            case .background: model.leave()
            case .active: Task { await model.returned() }
            default: break
            }
        }
    }

    /// Lets the build server run the same checks in the simulator.
    private func selfTest() async {
        let passed = await measurements.runChecks()
        for line in measurements.lines { print("SELFTEST \(line)") }
        let problem = await model.selfTest()
        print("SELFTEST Review screen: \(problem ?? "OK, \(model.alternatives.count) comparisons, \(BadgeView.count) badges")")
        if !passed || problem != nil { print("SELFTEST FAILED") }
        fflush(stdout)
        exit(passed && problem == nil ? 0 : 1)
    }
}

struct NoticesView: View {
    private let text: String = {
        guard let url = Bundle.main.url(forResource: "NOTICES", withExtension: "txt") else { return "Missing notices" }
        return (try? String(contentsOf: url, encoding: .utf8)) ?? "Missing notices"
    }()

    var body: some View {
        ScrollView { Text(text).font(.caption.monospaced()).padding() }
            .navigationTitle("Notices")
    }
}
