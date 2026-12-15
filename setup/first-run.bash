#!/usr/bin/env bash
# Manual installation and offline PortMaster installation on R36S / dArkOSen.
# Leave the frontend's controller and library environment intact for the game.
set -e
ports="$(cd -- "$(dirname -- "$0")" && pwd -P)"
root="$ports/c2r36s"

first_run() (
    set +eu
    cd "$root" || exit 1
    for controlfolder in /opt/system/Tools/PortMaster /opt/tools/PortMaster \
        "${XDG_DATA_HOME:-$HOME/.local/share}/PortMaster" "$ports/PortMaster" /roms/ports/PortMaster; do
        if [ -f "$controlfolder/control.txt" ]; then
            source "$controlfolder/control.txt"
            break
        fi
    done
    if declare -F pm_message >/dev/null; then
        pm_message "Carmageddon II | Preparing your GOG files. Keep the card inserted." || true
    fi
    if ! "$root/app/bin/prepare" >"$root/setup.log" 2>&1; then
        message="Copy the installed GOG game to ports/c2r36s/data and launch again. $(tail -n 1 "$root/setup.log" | cut -c 1-170)"
        printf '%s\n' "$message" >&2
        if declare -F pm_message >/dev/null; then
            pm_message "$message" || true
            sleep 9
        fi
        exit 1
    fi
    exit 0
)

if [[ ! -f "$root/gamedata/DATA.TWT" || ! -d "$root/gamedata/DATA" ]]; then
    first_run || exit 21
fi

# PortMaster reads gameinfo.xml. Also support themes that look in images/.
# No change to the user's global gamelist.xml or existing custom art.
if [[ -f "$root/cover.png" && ! -L "$ports/images" ]]; then
    if mkdir -p "$ports/images"; then
        for pair in "cover:image" "thumb:thumb"; do
            src="$root/${pair%:*}.png"
            dst="$ports/images/Carmageddon II - R36S-${pair#*:}.png"
            if [[ -f "$src" && ! -e "$dst" && ! -L "$dst" ]]; then
                cp -n -- "$src" "$dst" || true
            fi
        done
    fi
fi
exec bash "$root/app/run.bash" "$@"
