# Third-party software and data

Third-party materials retain their own licenses. The release builder includes
the Go license, the DejaVu notice and dependency license texts in NOTICES.txt.

- Go runtime and standard library, golang.org/x/image, x/text and x/sys
- github.com/notnil/chess, including the source of the opening indexes in cmd/quietmove/book
- github.com/fogleman/gg and github.com/golang/freetype
- github.com/go-fonts/dejavu and the font terms in assets/LICENSE-DejaVu
- github.com/wailsapp/wails/v3 for native windows, WebView integration, dialogs and system tray
- github.com/ebitengine/purego, github.com/go-ole/go-ole and github.com/godbus/dbus/v5 for platform integration
- golang.org/x/term

See go.mod and go.sum for dependency versions and checksums.

Stockfish runs as a separate UCI process. The application downloads the
official engine separately on supported platforms or uses a local installation.
Stockfish is licensed under GPL version 3. Source and license for version 18
are available at https://github.com/official-stockfish/Stockfish/tree/sf_18.

The developer-only engine benchmark includes main lines extracted from the
PGN fixtures in github.com/notnil/chess v1.10.0. See the
[fixture license](cmd/enginebench/testdata/LICENSE-notnil). The benchmark
uses a separately obtained local engine. Neither Caissa nor its network is
distributed in desktop releases.

The iPhone prototype links these at build time and shows their notices in the
app. The sources and network are pinned in scripts/mobile.sh.

- Caissa 2.0, MIT, https://github.com/Witek902/Caissa/tree/2.0
- The eval-ml-8-152B-spsa network, MIT, https://github.com/Witek902/Caissa-Nets.
  Its author states that about 1% of the training data comes from Stockfish
  games played on Fishtest. Review this before App Store distribution.
- Syzygy probing code by Ronald de Man, basil00 and Jon Dart, MIT
- incbin by Dale Weiler, public domain
