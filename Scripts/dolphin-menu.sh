#!/usr/bin/env bash
# sumi in Dolphin's context menu: a KDE service menu file the user owns.
#
#   ./Scripts/dolphin-menu.sh install   写进 Dolphin 的右键菜单
#   ./Scripts/dolphin-menu.sh remove    从右键菜单里拿掉
#   ./Scripts/dolphin-menu.sh print     只把文件内容打出来，不写任何东西
#
# The entry starts the copy ./Scripts/build.sh --install puts at
# ~/.local/opt/sumi; --app <dir> (or SUMI_APP_DIR) says otherwise.
#
# Two things make this file work, and both are easy to get wrong by hand:
#
#   - The executable bit. KIO drops a .desktop in a user's own directory
#     unless it is executable (it trusts files owned by root, or files that
#     carry +x), and a dropped one shows as nothing in the menu while Dolphin
#     logs "not owned by root and executable flag not set".
#   - MimeType=all/allfiles. A list of text types is always short: the shared
#     MIME database reads an extension, so go.mod is audio/x-mod and build.ps1
#     is application/x-powershell. sumi opens any file as text, so the entry
#     is offered on all of them.
#
# Exec uses %F: one process for the whole selection, one tab per file.
set -euo pipefail

usage() {
    cat <<'EOF'
用法：
  ./Scripts/dolphin-menu.sh install   写入 Dolphin 右键项（顺带重建 KDE 的菜单缓存）
  ./Scripts/dolphin-menu.sh remove    删掉它
  ./Scripts/dolphin-menu.sh print     只把内容打到标准输出，不写任何文件

  --app <dir>        sumi 的安装目录，默认 ~/.local/opt/sumi（build.sh --install 的位置）
  --menu-dir <dir>   右键项目录，默认 $XDG_DATA_HOME/kio/servicemenus
                     等价的环境变量：SUMI_APP_DIR、SUMI_MENU_DIR
EOF
}

die() {
    printf '  [ERR] %s\n' "$1" >&2
    exit 1
}

action=''
app="${SUMI_APP_DIR:-$HOME/.local/opt/sumi}"
menu_dir="${SUMI_MENU_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/kio/servicemenus}"

while [ "$#" -gt 0 ]; do
    case "$1" in
        install | remove | print)
            [ -z "$action" ] || die "只能给一个动作：install、remove 或 print"
            action=$1
            ;;
        --app)
            [ "$#" -ge 2 ] || die "--app 后面要跟目录"
            app=$2
            shift
            ;;
        --menu-dir)
            [ "$#" -ge 2 ] || die "--menu-dir 后面要跟目录"
            menu_dir=$2
            shift
            ;;
        -h | --help)
            usage
            exit 0
            ;;
        *) die "不认识的参数：$1（--help 看用法）" ;;
    esac
    shift
done

[ -n "$action" ] || {
    usage >&2
    exit 2
}

file="$menu_dir/sumi-edit.desktop"
binary="$app/sumi"

entry() {
    cat <<EOF
[Desktop Entry]
Type=Service
X-KDE-ServiceTypes=KonqPopupMenu/Plugin
MimeType=all/allfiles;
Actions=editWithSumi;
X-KDE-Priority=TopLevel

[Desktop Action editWithSumi]
Name=Edit with sumi
Name[zh_CN]=以 sumi 编辑
Comment=Open the file in sumi, a native text editor
Comment[zh_CN]=在 sumi 里打开这个文件
Exec="$binary" %F
Icon=$app/icon.png
EOF
}

# KIO reads the directory when the menu opens, so this is only for the rest of
# KDE (Dolphin's own settings page lists what the cache holds). A machine
# without it is no reason to fail.
rebuild_cache() {
    if command -v kbuildsycoca6 >/dev/null 2>&1; then
        kbuildsycoca6 --noincremental >/dev/null 2>&1 || true
    fi
}

case "$action" in
    print)
        entry
        ;;
    install)
        [ -x "$binary" ] || die "找不到可执行的 $binary：先跑 ./Scripts/build.sh --install，或用 --app 指过去"
        mkdir -p -- "$menu_dir"
        entry >"$file.new"
        mv -f -- "$file.new" "$file"
        # KIO trusts a user's .desktop only when it is executable.
        chmod 755 -- "$file"
        rebuild_cache
        printf '  [OK] %s（右键任意文件 → 以 sumi 编辑）\n' "$file"
        ;;
    remove)
        if [ -e "$file" ]; then
            rm -f -- "$file"
            rebuild_cache
            printf '  [OK] 已删掉 %s\n' "$file"
        else
            printf '  [OK] 本来就没有 %s\n' "$file"
        fi
        ;;
esac
