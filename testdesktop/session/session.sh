#!/bin/bash
# Runs one GNOME session without a screen, and the page that shows it. It ends
# when GNOME Shell ends. Started by desktop.sh.
#
# A dev container has no login manager, so the script runs itself on two buses:
#
#   session.sh ─► system bus, with a stand-in for logind ─► session bus ─► GNOME
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# Before the message bus starts, because the bus starts the apps and the service
# that saves settings, and all of them have to agree on these.
export PATH="$HERE/bin:$PATH"
export XDG_RUNTIME_DIR=/tmp/yap-desktop/run
install -d -m 700 "$XDG_RUNTIME_DIR"
export XDG_SESSION_TYPE=wayland XDG_CURRENT_DESKTOP=GNOME NO_AT_BRIDGE=1
# The pages that the agent shows are in a sandbox, which does not work in another
# one: the container.
export WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS=1

case "${1:-}" in
  "")
    exec dbus-run-session -- "${BASH_SOURCE[0]}" system
    ;;
  system)
    export DBUS_SYSTEM_BUS_ADDRESS="$DBUS_SESSION_BUS_ADDRESS"
    python3 -m dbusmock --system --template logind > /tmp/yap-desktop/logind.log 2>&1 &
    exec dbus-run-session -- "${BASH_SOURCE[0]}" desktop
    ;;
esac

export PULSE_SERVER="unix:$XDG_RUNTIME_DIR/pulse/native"

# wait_for retries a command for 15 seconds.
wait_for() {
  for _ in $(seq 75); do
    "$@" > /dev/null 2>&1 && return
    sleep 0.2
  done
  echo "gave up waiting for: $*" >&2
  return 1
}

# start_sound provides the microphone that the page feeds, and speakers that the page
# plays. PipeWire is for the picture. The sound goes through PulseAudio, because fleet installs that, which
# removes PipeWire's version of it.
start_sound() {
  pipewire &
  # WirePlumber connects the picture. It gives up if it is there first.
  wait_for wpctl status
  wireplumber &
  mkdir -p "$XDG_RUNTIME_DIR/pulse"
  pulseaudio -n --daemonize=no --exit-idle-time=-1 --use-pid-file=no \
    -L "module-native-protocol-unix socket=$XDG_RUNTIME_DIR/pulse/native" \
    -L "module-pipe-source source_name=browser_microphone file=$XDG_RUNTIME_DIR/microphone format=s16le rate=48000 channels=1 source_properties=device.description=Browser" \
    -L "module-null-sink sink_name=browser_speakers rate=48000 channels=2 sink_properties=device.description=Browser" &
  wait_for pactl set-default-source browser_microphone
  wait_for pactl set-default-sink browser_speakers
}

# configure makes the desktop comfortable to test in, and installs yap-man.
configure() {
  # The mouse starts in the top left corner, which would open the overview.
  gsettings set org.gnome.desktop.interface enable-hot-corners false
  gsettings set org.gnome.shell welcome-dialog-last-shown-version 999
  gsettings set org.gnome.shell favorite-apps \
    "['org.gnome.TextEditor.desktop', 'org.gnome.Ptyxis.desktop', 'google-chrome.desktop', 'org.mozilla.firefox.desktop', 'org.gnome.Nautilus.desktop']"
  gsettings set org.gnome.desktop.session idle-delay 0
  gsettings set org.gnome.desktop.screensaver lock-enabled false
  gsettings set org.gnome.TextEditor restore-session false
  # Something to see through glass.
  gsettings set org.gnome.desktop.background picture-uri "file://$HERE/wallpaper.jpg"
  gsettings set org.gnome.desktop.background picture-uri-dark "file://$HERE/wallpaper.jpg"
  local extensions="$HOME/.local/share/gnome-shell/extensions"
  mkdir -p "$extensions"
  cp -RT "$HERE/shell-extension" "$extensions/test-desktop@yap-man"
  gnome-extensions install --force "$YAP_EXTENSION"
  gsettings set org.gnome.shell enabled-extensions "['test-desktop@yap-man', 'yap-man@benjaminbenetti.github.com']"
}

start_sound
configure
gnome-shell --headless --virtual-monitor "${YAP_DESKTOP_SIZE:-1600x900}" --wayland-display wayland-yap &
shell=$!
export WAYLAND_DISPLAY=wayland-yap
wait_for gdbus call --session --dest org.gnome.Mutter.ScreenCast \
  --object-path /org/gnome/Mutter/ScreenCast --method org.freedesktop.DBus.Peer.Ping
dbus-update-activation-environment WAYLAND_DISPLAY XDG_RUNTIME_DIR XDG_CURRENT_DESKTOP XDG_SESSION_TYPE PULSE_SERVER
python3 "$HERE/../server/main.py" &
gnome-text-editor --new-window &
wait "$shell"
