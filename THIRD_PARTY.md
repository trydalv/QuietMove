# Third-party software and data

Third-party materials retain their own licenses. The release builder includes
the Go license, the DejaVu notice and dependency license texts in NOTICES.txt.

- Go runtime and standard library, golang.org/x/image, x/text and x/sys
- github.com/notnil/chess, including the source of the opening indexes in cmd/web/book
- github.com/fogleman/gg and github.com/golang/freetype
- github.com/go-fonts/dejavu and the font terms in assets/LICENSE-DejaVu
- fyne.io/systray for Windows and macOS desktop controls

See go.mod and go.sum for dependency versions and checksums.

Stockfish runs as a separate UCI process. The application downloads the
official engine separately on supported platforms or uses a local installation.
Stockfish is licensed under GPL version 3. Source and license for version 18
are available at https://github.com/official-stockfish/Stockfish/tree/sf_18.
