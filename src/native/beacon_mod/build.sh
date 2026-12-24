#!/bin/sh
set -eu
cd "$(dirname "$0")"
out=${1:-../../core/launcher/embedded}
libs=${WINE_LIBS:-/usr/lib/wine/x86_64-windows}
headers=${WINE_HEADERS:-/usr/include/wine}
mkdir -p "$out"
objects=$(mktemp -d)
trap 'rm -rf "$objects"' EXIT
for source in core dll runtime; do
    clang --target=x86_64-pc-windows-msvc -std=c11 -O2 -Wall -Wextra -Werror -ffreestanding \
        -fno-stack-protector -fasynchronous-unwind-tables -isystem "$headers/msvcrt" \
        -isystem "$headers/windows" -c "$source.c" -o "$objects/$source.obj"
done
lld-link /nologo /dll /nodefaultlib /entry:DllMain /subsystem:windows /noimplib \
    "/out:$out/elden_guide_beacon.dll" "$objects/core.obj" "$objects/dll.obj" \
    "$objects/runtime.obj" \
    "$libs/libkernel32.a" "$libs/libuser32.a"
echo "$out/elden_guide_beacon.dll"
