# iPhone prototype

This app answers one question for [IP-03](../docs/iphone.md): can the shared Go code and an embedded engine review games well on an iPhone? It opens a PGN, shows the board, reviews with Caissa 2.0 and measures itself. It is not the final design.

## Install from Windows without a paid developer account

1. Open the latest successful [iPhone prototype run](https://github.com/trydalv/QuietMove/actions/workflows/ios.yml). Sign in to GitHub and download **QuietMove-unsigned-ipa** at the bottom. Extract the `.ipa` from the ZIP.
2. Install a sideloading tool that signs with a free Apple Account, such as Sideloadly or AltStore. These are third-party tools that need your Apple Account login. Prefer a separate account. Download them only from their official sites.
3. Connect the phone by USB, tap **Trust**, and install the `.ipa`.
4. On the phone, turn on **Settings → Privacy & Security → Developer Mode** and restart. The option can appear only after the first install attempt.
5. Trust your certificate under **Settings → General → VPN & Device Management**. This needs a connection once.

The signature expires after seven days. Install again with the same account to renew it.

## Measure

Open **Measure**. Unplug the phone and note whether Low Power Mode is on.

1. Close the app from the app switcher, open it and choose **Run checks**. Share the results.
2. Turn on airplane mode and run the checks again.
3. Choose **Run for 10 minutes**, keep the screen open, then share the results.
4. In **Review**, start a review, switch to another app for a minute and return. It should continue where it stopped.

## Build on a Mac

Requires Xcode 16 or newer and Go 1.26 or newer.

```sh
bash scripts/mobile.sh iphoneos          # or iphonesimulator
open ios/QuietMove.xcodeproj
```

Select your team under Signing & Capabilities and run. `bash scripts/mobile.sh host` tests the embedded engine on macOS or Linux without an iPhone.

## How it fits together

| Part | Role |
| --- | --- |
| [mobile/engine](../mobile/engine) | Runs unmodified Caissa in process, with larger thread stacks than the Apple default |
| [mobile/caissa](../mobile/caissa) | Connects that engine to the shared UCI adapter |
| [mobile/core.go](../mobile/core.go) | Opens games and runs one cancellable review at a time |
| [mobile/bridge](../mobile/bridge) | JSON calls exported to Swift |
| [scripts/mobile.sh](../scripts/mobile.sh) | Downloads the pinned engine source and network at build time and verifies both |
