#!/usr/bin/env bash
# sumi build script
#   ./Scripts/build.sh            -> build/<os>-<arch>/sumi with viva build
#   ./Scripts/build.sh --test     -> gofmt -l, go vet and go test before building
#   ./Scripts/build.sh --clean    -> delete build/ first
#   ./Scripts/build.sh --install  -> also install it for a Linux desktop:
#                                    ~/.local/opt/sumi and a menu entry
#   ./Scripts/build.sh --package  -> distribution packages only, into dist/
#   ./Scripts/build.sh --expect 0.1.0
#                                 -> assert viva.toml's version is that string
#
# The version comes from viva.toml alone. Build and package both go through
# `go tool viva`, the command the go.mod tool line pins to the Viva version the
# app builds against.
set -euo pipefail

usage() {
    cat <<'EOF'
用法：
  ./Scripts/build.sh            用 viva build 编译到 build/<os>-<arch>/sumi
  ./Scripts/build.sh --test     编译前先跑 gofmt -l、go vet 与 go test
  ./Scripts/build.sh --clean    先删掉 build 目录再编译
  ./Scripts/build.sh --package  只出分发包到 dist/（不装到本机）
  ./Scripts/build.sh --install  再装到本机（Linux 桌面）：~/.local/opt/sumi 与菜单项
  ./Scripts/build.sh --expect 0.1.0
                                断言 viva.toml 里的版本就是这一串

平台取自 go env GOOS / GOARCH。
Linux 上可用 SUMI_LINUX_BACKEND=gtk 或 xcb 指定窗口后端。
默认仅在 Wayland 桌面本机安装且检测到 GTK 3 时选用 gtk，菜单启动优先使用 X11。
EOF
}

clean=0
test=0
package=0
install=0
expect=''
while [ "$#" -gt 0 ]; do
    case "$1" in
        --clean) clean=1 ;;
        --test) test=1 ;;
        --package) package=1 ;;
        --install) install=1 ;;
        --expect)
            if [ "$#" -lt 2 ]; then
                printf '  [ERR] --expect 后面要跟版本号（不带 v）。\n' >&2
                exit 2
            fi
            expect=$2
            shift
            ;;
        -h | --help)
            usage
            exit 0
            ;;
        *)
            printf '  [ERR] 不认识的参数：%s（用 --help 看用法）\n' "$1" >&2
            exit 2
            ;;
    esac
    shift
done

script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
root=$(dirname -- "$script_dir")
build_dir="$root/build"

if ! command -v go >/dev/null 2>&1; then
    printf '  [ERR] 找不到 go，请先安装 Go 1.26+。\n' >&2
    exit 1
fi

if [ ! -f "$root/viva.toml" ]; then
    printf '  [ERR] 找不到 %s：版本、应用标识与图标都在它里面。\n' "$root/viva.toml" >&2
    exit 1
fi
target=$(awk '
    /^\[/ { inapp = ($0 == "[app]") ; next }
    inapp && /^[[:space:]]*version[[:space:]]*=/ {
        line = $0
        sub(/^[^"]*"/, "", line)
        sub(/".*$/, "", line)
        print line
        exit
    }
' "$root/viva.toml")
if ! printf '%s' "$target" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$'; then
    printf '  [ERR] viva.toml 的 version 要是不带 v 的三段数字（tag 去掉 v）：%s\n' "$target" >&2
    exit 1
fi
if [ -n "$expect" ] && [ "$expect" != "$target" ]; then
    printf '  [ERR] 版本对不上：--expect 是 %s，viva.toml 里是 %s。\n' "$expect" "$target" >&2
    exit 1
fi
if [ "$package" -eq 1 ] && [ "$install" -eq 1 ]; then
    printf '  [ERR] --package 只出分发包，--install 装到本机：只能挑一个。\n' >&2
    exit 2
fi

goos=$(go env GOOS)
goarch=$(go env GOARCH)
platform="$goos/$goarch"
exe="$build_dir/$goos-$goarch/sumi"
if [ "$goos" = "windows" ]; then
    exe="$exe.exe"
fi

# Only a local install knows its desktop. Keep distribution builds independent
# of the display server and shared libraries on the build machine.
build_flags=()
if [ "$goos" = linux ]; then
    backend=${SUMI_LINUX_BACKEND:-auto}
    if [ "$backend" = auto ]; then
        backend=xcb
        if [ "$install" -eq 1 ] && [ -n "${WAYLAND_DISPLAY:-}" ] &&
            { ldconfig -p 2>/dev/null | grep -F 'libgtk-3.so.0 ' >/dev/null || pkg-config --exists gtk+-3.0 2>/dev/null; }; then
            backend=gtk
        fi
    fi
    case "$backend" in
        gtk) build_flags=(-tags vivagtk) ;;
        xcb) ;;
        *) printf '  [ERR] SUMI_LINUX_BACKEND 只支持 auto、gtk、xcb。\n' >&2; exit 2 ;;
    esac
    printf '  Linux 窗口后端：%s\n' "$backend"
fi

if [ "$clean" -eq 1 ] && [ -d "$build_dir" ]; then
    rm -rf -- "$build_dir"
fi

cd -- "$root"
# Keep the pinned module cache immutable. Drop this workaround once Viva
# computes individual Pango caret positions without building the whole table.
if [ "$goos" = linux ]; then
    viva_src=$(go list -m -f '{{.Dir}}' github.com/vivaui/viva)
    scratch=$(mktemp -d)
    trap 'chmod -R u+w "$scratch" && rm -rf -- "$scratch"' EXIT
    cp -R "$viva_src" "$scratch/viva"
    chmod u+w "$scratch/viva/internal/platform/linux"{,/text_engine_linux.go}
    patch -s --batch --fuzz=0 -d "$scratch/viva" -p1 < Scripts/viva-linux-caret.patch
    cp go.mod "$scratch/sumi.mod"
    cp go.sum "$scratch/sumi.sum"
    go mod edit -modfile="$scratch/sumi.mod" -replace="github.com/vivaui/viva=$scratch/viva"
    export GOFLAGS="${GOFLAGS:-} -modfile=$scratch/sumi.mod"
fi

if [ "$test" -eq 1 ]; then
    unformatted=$(git ls-files -z -- '*.go' | while IFS= read -r -d '' file; do
        [ -f "$file" ] && gofmt -l "$file"
    done)
    if [ -n "$unformatted" ]; then
        printf '  [ERR] 需要 gofmt：\n%s\n' "$unformatted" >&2
        exit 1
    fi
    go vet "${build_flags[@]}" ./... || {
        printf '  [ERR] go vet 失败。\n' >&2
        exit 1
    }
    go test "${build_flags[@]}" ./... || {
        printf '  [ERR] 测试失败。\n' >&2
        exit 1
    }
fi

if [ "$package" -eq 1 ]; then
    case "$goos" in
        darwin) formats="app,zip,dmg" ;;
        windows) formats="nsis,zip" ;;
        linux) formats="tar.gz,deb" ;;
        *)
            printf '  [ERR] 不认识的目标：%s\n' "$goos" >&2
            exit 1
            ;;
    esac
    go tool viva package "${build_flags[@]}" --target "$goos" --arch "$goarch" --format "$formats" -o "$root/dist" || {
        printf '  [ERR] 打包失败。\n' >&2
        exit 1
    }
    printf '  [OK] %s v%s\n' "$root/dist" "$target"
    exit 0
fi

mkdir -p -- "$(dirname -- "$exe")"
go tool viva build "${build_flags[@]}" --target "$goos" --arch "$goarch" -o "$exe" || {
    printf '  [ERR] 编译失败。\n' >&2
    exit 1
}
bytes=$(wc -c <"$exe" | tr -d ' ')
printf '  [OK] %s v%s (%d MB)\n' "$exe" "$target" "$((bytes / 1048576))"

if [ "$install" -eq 1 ]; then
    if [ "$goos" != linux ]; then
        printf '  [ERR] --install 只装 Linux 桌面（macOS 出 .app，Windows 出安装器）。\n' >&2
        exit 1
    fi
    app_dir="$HOME/.local/opt/sumi"
    menu_dir="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
    mkdir -p -- "$app_dir" "$menu_dir"
    # Rename over the old file instead of writing it: a running sumi holds the
    # binary open and Linux refuses in-place writes (ETXTBSY).
    cp -f -- "$exe" "$app_dir/sumi.new"
    mv -f -- "$app_dir/sumi.new" "$app_dir/sumi"
    cp -f -- "$root/resources/icon.png" "$app_dir/icon.png"
    # data/ makes the installed copy portable: settings and sessions live in
    # data/config beside it. Keep what is there on upgrade, and take over the
    # user's old files when this is the first portable install.
    data_dir="$app_dir/data"
    mkdir -p -- "$data_dir/config"
    if [ ! -f "$data_dir/README.txt" ] && [ -f "$root/resources/data/README.txt" ]; then
        cp -f -- "$root/resources/data/README.txt" "$data_dir/README.txt"
    fi
    user_config="${XDG_CONFIG_HOME:-$HOME/.config}/sumi"
    config_files=()
    if [ ! -e "$data_dir/config/settings.json" ] && [ ! -e "$data_dir/config/sumi.toml" ]; then
        config_files=(settings.json sumi.toml state.json history.json)
    fi
    for file in "${config_files[@]}" last.sumisession locale window-state.json recent-documents.json; do
        if [ ! -e "$data_dir/config/$file" ] && [ -f "$user_config/$file" ]; then
            cp -p -- "$user_config/$file" "$data_dir/config/$file"
        fi
    done
    # viva's packaging only writes the English Comment, so the installed menu
    # entry takes its translation from the catalog the window already reads.
    comment_zh=$(awk '
        /^[[:space:]]*"mygo\.appDescription"[[:space:]]*:/ {
            line = $0
            sub(/^[^"]*"[^"]*"[^:]*:[[:space:]]*"/, "", line)
            sub(/"[[:space:]]*,?[[:space:]]*$/, "", line)
            print line
            exit
        }
    ' "$root/locales/zh-Hans.json")
    if [ -z "$comment_zh" ]; then
        printf '  [ERR] locales/zh-Hans.json 里找不到 mygo.appDescription。\n' >&2
        exit 1
    fi
    # GTK on XWayland handled live resizing better in our KWin tests.
    # Let GDK fall back when the session has no X server.
    launcher=''
    if [ "$backend" = gtk ]; then
        launcher='/usr/bin/env GDK_BACKEND=x11,wayland '
    fi
    cat >"$app_dir/sumi.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=sumi
Comment=A lightweight native text editor with tabs, syntax highlighting, and a file tree
Comment[zh_CN]=$comment_zh
Exec=${launcher}"$app_dir/sumi" %U
Icon=$app_dir/icon.png
Terminal=false
Categories=Utility;TextEditor;
MimeType=text/plain;text/x-go;text/x-python;text/x-shellscript;text/markdown;application/json;text/x-log;
StartupWMClass=com.sumi.desktop
EOF
    cp -f -- "$app_dir/sumi.desktop" "$menu_dir/sumi.desktop"
    if command -v update-desktop-database >/dev/null 2>&1; then
        update-desktop-database "$menu_dir" >/dev/null 2>&1 || true
    fi
    if command -v kbuildsycoca6 >/dev/null 2>&1; then
        kbuildsycoca6 --noincremental >/dev/null 2>&1 || true
    elif command -v kbuildsycoca5 >/dev/null 2>&1; then
        kbuildsycoca5 --noincremental >/dev/null 2>&1 || true
    fi
    printf '  [OK] 已装 v%s 到 %s（菜单项 %s）\n' "$target" "$app_dir" "$menu_dir/sumi.desktop"
fi
