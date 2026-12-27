import SwiftUI

struct MeasurementsView: View {
    let measurements: Measurements

    var body: some View {
        List {
            Section {
                if let activity = measurements.activity {
                    HStack { ProgressView(); Text(activity) }
                    Button("Stop", role: .destructive) { measurements.stop() }
                } else {
                    Button("Run checks (about 30 seconds)") { Task { await measurements.runChecks() } }
                    Button("Run for 10 minutes (heat and battery)") { Task { await measurements.runSustained(minutes: 10) } }
                }
            } footer: {
                Text("Unplug the phone for battery readings and keep this screen open. Results stay on this phone unless you share them.")
            }
            if !measurements.lines.isEmpty {
                Section("Results") {
                    Text(measurements.text).font(.footnote.monospaced()).textSelection(.enabled)
                    if measurements.activity == nil { ShareLink("Share results", item: measurements.text) }
                }
            }
        }
        .navigationTitle("Measurements")
        .onChange(of: measurements.activity != nil) { _, busy in UIApplication.shared.isIdleTimerDisabled = busy }
    }
}
