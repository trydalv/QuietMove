#!/usr/bin/env bash
# Builds Caissa and the Go core into build/mobile/<target>.
#   bash scripts/mobile.sh host              run the engine tests on this machine
#   bash scripts/mobile.sh iphoneos          static library for a phone
#   bash scripts/mobile.sh iphonesimulator   static library for the simulator
# The network and source are downloaded once at build time and checked against
# the pins below. The app itself never downloads anything.
set -euo pipefail
cd "$(dirname "$0")/.."

commit=bb725799e9b19ebdaa0d584f5433fc1c3019e349 # Caissa 2.0
net=eval-ml-8-152B-spsa
net_sha=ee9f6bbb0ef6cd1f38a13cf095340968c2ad18d0fa1359d493043e61acc829fa
min_ios=18.0

target=${1:?usage: mobile.sh host|iphoneos|iphonesimulator}
root=$PWD
deps=${QM_DEPS:-$root/build/mobile/deps}
out=$root/build/mobile/$target
mkdir -p "$deps" "$out/obj"

if [ ! -d "$deps/caissa-$commit" ]; then
  rm -rf "$deps/fetch" && git init -q "$deps/fetch"
  git -C "$deps/fetch" fetch -q --depth 1 https://github.com/Witek902/Caissa.git "$commit"
  git -C "$deps/fetch" -c advice.detachedHead=false checkout -q FETCH_HEAD
  mv "$deps/fetch" "$deps/caissa-$commit"
fi
src=$deps/caissa-$commit/src
sha256() { if command -v sha256sum >/dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d' ' -f1; }
if [ ! -f "$deps/$net.pnn" ]; then
  curl -fsSL --retry 3 -o "$deps/$net.part" "https://github.com/Witek902/Caissa-Nets/releases/download/$net/$net.pnn"
  mv "$deps/$net.part" "$deps/$net.pnn"
fi
[ "$(sha256 "$deps/$net.pnn")" = "$net_sha" ] || { echo "error: neural network checksum mismatch"; exit 1; }

case $target in
host)
  cc=(cc) cxx=(c++) arch=$(uname -m) ;;
iphoneos | iphonesimulator)
  arch=arm64
  suffix=; [ "$target" = iphonesimulator ] && suffix=-simulator
  sdk=$(xcrun --sdk "$target" --show-sdk-path)
  flags=(-target "arm64-apple-ios$min_ios$suffix" -isysroot "$sdk")
  cc=("$(xcrun --sdk "$target" -f clang)" "${flags[@]}")
  cxx=("$(xcrun --sdk "$target" -f clang++)" "${flags[@]}") ;;
*) echo "error: unknown target $target"; exit 1 ;;
esac
case $arch in
arm64 | aarch64) isa=neon simd=(-DARCHITECTURE_AARCH64 -DUSE_ARM_NEON) ;;
x86_64) isa=sse2 simd=(-DARCHITECTURE_X64 -DUSE_SSE -DUSE_SSE2) ;;
*) echo "error: unsupported architecture $arch"; exit 1 ;;
esac

common=(-O3 -DNDEBUG -DCONFIGURATION_FINAL "${simd[@]}" -fPIC)
engine=(-std=c++20 -fno-rtti -fno-exceptions -fno-math-errno -fno-trapping-math -w
  "-DCAISSA_VERSION=\"2.0\"" "-DCAISSA_EVALFILE=\"$deps/$net.pnn\"" -DINCBIN_SILENCE_BITCODE_WARNING
  -Dmain=caissa_main -Dpthread_create=qm_pthread_create "-I$src" "-I$root/mobile/engine")

rm -f "$out"/obj/*.o
pids=()
limit=$(getconf _NPROCESSORS_ONLN)
for file in "$src"/backend/*.cpp "$src"/backend/syzygy/tbprobe.cpp "$src"/frontend/UCI.cpp mobile/engine/engine.cpp; do
  "${cxx[@]}" "${common[@]}" "${engine[@]}" -c "$file" -o "$out/obj/$(basename "$file" .cpp).o" &
  pids+=($!)
  if [ ${#pids[@]} -ge "$limit" ]; then wait "${pids[0]}"; pids=("${pids[@]:1}"); fi
done
"${cc[@]}" "${common[@]}" -c mobile/engine/thread.c -o "$out/obj/thread.o"
for pid in ${pids[@]+"${pids[@]}"}; do wait "$pid"; done
rm -f "$out/libcaissa.a"
ar rcs "$out/libcaissa.a" "$out"/obj/*.o

export CGO_ENABLED=1 CGO_LDFLAGS_ALLOW='.*'
fingerprint="caissa-${commit:0:12}-net-${net_sha:0:16}-$isa"
ldflags="-X chessgif/mobile/caissa.Fingerprint=$fingerprint"
if [ "$target" = host ]; then
  stdlib=-lstdc++; [ "$(uname)" = Darwin ] && stdlib=-lc++
  CGO_LDFLAGS="$out/libcaissa.a $stdlib -lm -lpthread" go test -count=1 -v -tags caissa -ldflags "$ldflags" ./mobile/...
  exit
fi
# cgo cannot take a compiler with arguments that contain spaces, so wrap it.
printf '#!/bin/sh\nexec' > "$out/cc"; printf ' "%s"' "${cc[@]}" >> "$out/cc"; printf ' "$@"\n' >> "$out/cc"
chmod +x "$out/cc"
CC="$out/cc" CXX="$out/cc" GOOS=ios GOARCH=arm64 CGO_LDFLAGS="$out/libcaissa.a -lc++" \
  go build -trimpath -tags caissa -ldflags "-s -w $ldflags" -buildmode=c-archive -o "$out/libcore.a" ./mobile/bridge
libtool -static -no_warning_for_no_symbols -o "$out/libquietmove.a" "$out/libcore.a" "$out/libcaissa.a"
echo "$fingerprint" > "$out/fingerprint.txt"

# Bundled text for the app: the sample game and every notice it must carry.
res=ios/QuietMove/Generated
mkdir -p "$res"
cp examples/sample.pgn "$res/sample.pgn"
{
  cat LICENSE
  echo "Quiet Move uses the FreeType-Go software under the FreeType License."
  notice() { printf '\n--- %s ---\n' "$1"; cat "$2"; }
  notice "Caissa 2.0 and its neural network ($net)" "$deps/caissa-$commit/LICENSE"
  printf '\n--- Syzygy probing code ---\n'; sed -n '2,/^\*\//p' "$src/backend/syzygy/tbprobe.cpp" | sed '$d'
  printf '\n--- incbin (public domain) by Dale Weiler ---\n'
  notice "Go" "$(go env GOROOT)/LICENSE"
  notice "DejaVu" assets/LICENSE-DejaVu
  GOOS=ios GOARCH=arm64 CGO_ENABLED=0 go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}|{{.Dir}}{{end}}{{end}}' ./mobile | sort -u | while IFS='|' read -r name dir; do
    [ -n "$name" ] || continue
    file=$(find "$dir" -maxdepth 1 -iname 'LICENSE*' | sort | head -1)
    [ -n "$file" ] || { echo "error: no license for $name" >&2; exit 1; }
    notice "$name" "$file"
  done
} > "$res/NOTICES.txt"
ls -l "$out/libquietmove.a"
