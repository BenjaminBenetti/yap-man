# Go toolchain (with gopls, delve and golangci-lint) plus everything needed to
# build and test yap-man. It is Fedora because that has the GNOME that yap-man
# runs on, for the test desktop: see testdesktop/README.md.
FROM mcr.microsoft.com/devcontainers/go:2-1.27-trixie AS go

FROM fedora:44

RUN dnf -y install --setopt=install_weak_deps=False \
        # Build tools; cmake, ninja and zig are for yap-echo
        cmake \
        file \
        gcc \
        gh \
        git \
        glibc-langpack-en \
        jq \
        make \
        ninja-build \
        openssh-clients \
        procps-ng \
        ShellCheck \
        socat \
        sudo \
        zig \
        zip \
        # Sound: a virtual microphone, and tools to make and inspect clips
        ffmpeg-free \
        pipewire \
        pulseaudio \
        pulseaudio-utils \
        wireplumber \
        # The test desktop: GNOME, stand-ins for system services, and its page.
        # Without ibus, GNOME does not pass keys to shortcuts.
        dbus-daemon \
        dbus-tools \
        gjs \
        glib2-devel \
        gnome-shell \
        gstreamer1-plugins-base \
        gstreamer1-plugins-good \
        ibus \
        ibus-gtk4 \
        mesa-dri-drivers \
        pipewire-gstreamer \
        python3-aiohttp \
        python3-dbusmock \
        python3-gobject \
        xorg-x11-server-Xwayland \
        # Apps to dictate into
        firefox \
        gnome-text-editor \
        nautilus \
        ptyxis \
        dejavu-sans-fonts \
        google-noto-color-emoji-fonts \
        wl-clipboard \
    && dnf clean all

# Chrome too: Slack and many other apps are built on it. Google has no Fedora
# package of it for ARM.
COPY google-chrome.repo /etc/yum.repos.d/
RUN [ "$(uname -m)" != x86_64 ] \
    || { dnf -y install --setopt=install_weak_deps=False google-chrome-stable && dnf clean all; }

COPY --from=go /usr/local/go /usr/local/go
COPY --from=go /go/bin /go/bin
ENV GOPATH=/go LANG=en_US.UTF-8 PATH=/usr/local/go/bin:/go/bin:$PATH
RUN chmod 1777 /go
