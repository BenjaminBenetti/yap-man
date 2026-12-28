#!/usr/bin/env bash
# Installs Yap Man with Local AI, or updates it:
#
#   curl -fsSL https://raw.githubusercontent.com/BenjaminBenetti/yap-man/main/install.sh | bash
#
#   check the computer ─► extension ─► turn it on ─► models ─► log out and back in
#
# Options go after "bash -s --":
#
#   --small      smaller models, for a weaker computer. Without it, it picks by itself
#   --no-models  only the extension, for those who have a server
set -euo pipefail

readonly UUID=yap-man@benjaminbenetti.github.com
readonly PACKAGE=https://github.com/BenjaminBenetti/yap-man/releases/latest/download/yap-man-gnome-extension.zip
# The GNOME that the extension is for: see extension/src/metadata.json.
readonly GNOME=50

readonly EXTENSION=${XDG_DATA_HOME:-$HOME/.local/share}/gnome-shell/extensions/$UUID
readonly CONFIG=${XDG_CONFIG_HOME:-$HOME/.config}/yap-man/config.json

# ===========================================
# Talking to the user
# ===========================================

# say TEXT...: prints a step.
say() {
  printf '\033[33m▸\033[0m %s\n' "$*"
}

# fail TEXT...: says what is wrong, and ends.
fail() {
  printf '\033[31m✗\033[0m %s\n' "$*" >&2
  exit 1
}

# gigabytes BYTES: prints a size as people say it.
gigabytes() {
  local tenths=$(($1 / 100000000))
  printf '%d.%d GB' $((tenths / 10)) $((tenths % 10))
}

# show_progress: reads what "yap-man local install" tells, and shows it on one line.
show_progress() {
  local line so_far total filled bar
  while IFS= read -r line; do
    if [[ $line == *'"trying"'* ]]; then
      [ ! -t 1 ] || printf '\r\033[K'
      say "Trying it. This can take a minute."
    elif [ -t 1 ] && [[ $line =~ \"total\":([0-9]+) ]]; then
      total=${BASH_REMATCH[1]}
      so_far=0
      [[ ! $line =~ \"done\":([0-9]+) ]] || so_far=${BASH_REMATCH[1]}
      filled=$((so_far * 30 / total))
      printf -v bar '%*s' "$filled" ''
      printf '\r  %s%*s  %s of %s\033[K' "${bar// /█}" $((30 - filled)) '' "$(gigabytes "$so_far")" "$(gigabytes "$total")"
    fi
  done
}

# ===========================================
# The computer
# ===========================================

# check_computer: ends if Yap Man cannot run here.
check_computer() {
  local version
  [ "$(id -u)" != 0 ] || fail "Run this as yourself, without sudo."
  case "$(uname -sm)" in
    "Linux x86_64" | "Linux aarch64") ;;
    *) fail "Yap Man runs on Linux, on Intel, AMD and 64-bit ARM processors. This is $(uname -sm)." ;;
  esac
  command -v gnome-shell gnome-extensions gsettings > /dev/null || fail "Yap Man needs the GNOME desktop."
  [[ ! $(gnome-shell --version) =~ [0-9]+ ]] || version=${BASH_REMATCH[0]}
  [ "${version:-}" = "$GNOME" ] || fail "Yap Man needs GNOME $GNOME, and this is GNOME ${version:-that does not say}."
  command -v parec > /dev/null || command -v pw-record > /dev/null || command -v arecord > /dev/null \
    || fail "Nothing here can record the microphone. Install pipewire-utils, or pipewire-bin on Ubuntu, first."
}

# card_memory: prints how many MB the largest graphics card has; nothing if that is not known.
card_memory() {
  {
    nvidia-smi --query-gpu=memory.total --format=csv,noheader,nounits 2> /dev/null || true
    cat /sys/class/drm/card*/device/mem_info_vram_total 2> /dev/null | awk '{ print int($1 / 1048576) }' || true
  } | grep -E '^[0-9]+$' | sort -n | tail -n 1 || true
}

# is_weak: whether the usual models, which take 6 GB, are too much for this computer. What
# has less than 3 GB is a part of the processor, and uses the computer's memory.
is_weak() {
  local card memory
  card=$(card_memory)
  if [ "${card:-0}" -ge 3000 ]; then
    [ "$card" -lt 7000 ]
  else
    memory=$(awk '/^MemTotal/ { print int($2 / 1024) }' /proc/meminfo)
    [ "$memory" -lt 15000 ]
  fi
}

# ===========================================
# The steps
# ===========================================

# install_extension: downloads the extension and puts it where GNOME looks.
install_extension() {
  local folder
  folder=$(mktemp -d)
  # shellcheck disable=SC2064 # the folder is known now
  trap "rm -rf '$folder'" EXIT
  say "Downloading Yap Man"
  curl -fL --retry 3 --progress-bar -o "$folder/yap-man.zip" "$PACKAGE" \
    || fail "The download did not work. Try again later."
  gnome-extensions install --force "$folder/yap-man.zip" || fail "GNOME did not take the extension."
}

# turn_on: has GNOME start the extension. GNOME does not know a new one until the next
# login, and then goes by this list.
turn_on() {
  local list
  gnome-extensions enable "$UUID" 2> /dev/null && return
  list=$(gsettings get org.gnome.shell enabled-extensions)
  case "$list" in
    *"'$UUID'"*) return ;;
    *"[]") list="['$UUID']" ;;
    *) list="${list%]}, '$UUID']" ;;
  esac
  gsettings set org.gnome.shell enabled-extensions "$list"
}

# has_setting NAME VALUE: whether Yap Man was set up like that before.
has_setting() {
  grep -qE "\"$1\": $2" "$CONFIG" 2> /dev/null
}

# install_models: downloads the models and turns Local AI on, unless there is a server.
install_models() {
  local program=$EXTENSION/bin/yap-man size=() log
  if ! has_setting local true && has_setting server '"http'; then
    say "It goes on using your server. Local AI is in the settings."
    return
  fi
  if [ "$1" = small ] || has_setting small true; then
    size=(-small)
  elif ! has_setting local true && is_weak; then
    say "Taking the smaller models, as this computer has little memory for the others"
    size=(-small)
  fi
  if has_setting local true && "$program" local status "${size[@]}" < /dev/null | grep -q '"installed":true'; then
    return
  fi
  say "Downloading the models that turn speech into text on this computer"
  log=$(mktemp)
  if ! "$program" local install "${size[@]}" < /dev/null 2> "$log" | show_progress; then
    [ ! -t 1 ] || printf '\r\033[K'
    printf '%s\n' "$(grep '^yap-man:' "$log" | tail -n 1 | cut -d ' ' -f 2-)" >&2
    rm -f "$log"
    fail "Yap Man is installed, but its models are not. Run this again: it goes on from there."
  fi
  rm -f "$log"
}

# main OPTION...: does all of it. It is called at the very end, so that nothing happens if
# only a part of this file arrives.
main() {
  local models=usual option
  for option in "$@"; do
    case "$option" in
      --small) models=small ;;
      --no-models) models=none ;;
      *) fail "There is no option $option, only --small and --no-models." ;;
    esac
  done
  check_computer
  install_extension
  turn_on
  [ "$models" = none ] || install_models "$models"
  printf '\n\033[32m✓\033[0m Yap Man is installed. \033[1mLog out and back in\033[0m.\n'
  printf '  Then click into a text box, hold the space bar and talk.\n'
}

main "$@"
