"""Shows GNOME's screen as pictures, and passes keys and the mouse on to it."""

import threading
from collections.abc import Callable

import gi

gi.require_version("Gst", "1.0")
from gi.repository import Gio, GLib, Gst  # noqa: E402

SCREEN_CAST = "org.gnome.Mutter.ScreenCast"
REMOTE_DESKTOP = "org.gnome.Mutter.RemoteDesktop"

# The browser draws its own pointer too, which has no delay. This one shows where
# the agent moves it.
CURSOR_EMBEDDED = 1

# Linux input codes of the mouse buttons, by the browser's numbers.
BUTTONS = {0: 0x110, 1: 0x112, 2: 0x111}

# Where the mouse is until the browser moves it.
START = (10, 100)

# The Linux input code of a key that does nothing by itself.
LEFT_SHIFT = 42

PIPELINE = (
    "pipewiresrc path={node} do-timestamp=true always-copy=true "
    "! video/x-raw,max-framerate=30/1 ! videoconvert ! jpegenc quality=85 "
    "! appsink name=pictures emit-signals=true max-buffers=1 drop=true sync=false"
)


class Screen:
    """The screen, keyboard and mouse of the GNOME session on this D-Bus."""

    def __init__(self, on_picture: Callable[[bytes], None]) -> None:
        """Connects to GNOME. on_picture gets a JPEG, on another thread, whenever the screen changed."""
        self._on_picture = on_picture
        self._bus = Gio.bus_get_sync(Gio.BusType.SESSION)
        self._pressed: set[int] = set()
        self._buttons: set[int] = set()
        self._pipeline: Gst.Element | None = None
        Gst.init(None)
        threading.Thread(target=GLib.MainLoop().run, daemon=True).start()

        self._open()

    # ===========================================
    # Session
    # ===========================================

    def _open(self) -> None:
        """Asks GNOME for the picture and for control, and starts both."""
        self._control = self._call(REMOTE_DESKTOP, self._root(REMOTE_DESKTOP), "CreateSession")[0]
        control_id = self._property(f"{REMOTE_DESKTOP}.Session", self._control, "SessionId")
        options = {"remote-desktop-session-id": GLib.Variant("s", control_id)}
        cast = self._call(
            SCREEN_CAST, self._root(SCREEN_CAST), "CreateSession", GLib.Variant("(a{sv})", (options,))
        )[0]
        self._stream = self._call(
            f"{SCREEN_CAST}.Session",
            cast,
            "RecordMonitor",
            GLib.Variant("(sa{sv})", ("", {"cursor-mode": GLib.Variant("u", CURSOR_EMBEDDED)})),
        )[0]
        self._subscriptions = [
            self._subscribe(f"{SCREEN_CAST}.Stream", "PipeWireStreamAdded", self._stream, self._show),
            self._subscribe(f"{REMOTE_DESKTOP}.Session", "Closed", self._control, self._reopen),
        ]
        self._call(f"{REMOTE_DESKTOP}.Session", self._control, "Start")

    def _reopen(self) -> None:
        """Starts over after GNOME ended the session, as its button to stop sharing the screen does."""
        print("GNOME stopped sharing the screen; starting again", flush=True)
        for subscription in self._subscriptions:
            self._bus.signal_unsubscribe(subscription)
        if self._pipeline:
            self._pipeline.set_state(Gst.State.NULL)
        self._pressed.clear()
        self._buttons.clear()
        self._open()

    # ===========================================
    # Input
    # ===========================================

    def key(self, code: int, down: bool) -> None:
        """Presses or releases a key, given by its Linux input code."""
        if down == (code in self._pressed):
            return
        (self._pressed.add if down else self._pressed.discard)(code)
        self._send("NotifyKeyboardKeycode", GLib.Variant("(ub)", (code, down)))

    def move(self, x: float, y: float) -> None:
        """Moves the mouse to a place on the screen, in pixels."""
        self._send("NotifyPointerMotionAbsolute", GLib.Variant("(sdd)", (self._stream, x, y)))

    def button(self, number: int, down: bool) -> None:
        """Presses or releases a mouse button, given by the browser's number for it."""
        if number not in BUTTONS or down == (number in self._buttons):
            return
        (self._buttons.add if down else self._buttons.discard)(number)
        self._send("NotifyPointerButton", GLib.Variant("(ib)", (BUTTONS[number], down)))

    def scroll(self, dx: float, dy: float) -> None:
        """Scrolls by a distance in pixels."""
        self._send("NotifyPointerAxis", GLib.Variant("(ddu)", (dx, dy, 0)))

    def release_all(self) -> None:
        """Lets go of everything, for when the browser goes away in the middle of a press."""
        for code in list(self._pressed):
            self.key(code, False)
        for number in list(self._buttons):
            self.button(number, False)

    # ===========================================
    # Pictures
    # ===========================================

    def _show(self, node: int) -> None:
        """Starts turning the screen's PipeWire stream into pictures."""
        self._pipeline = Gst.parse_launch(PIPELINE.format(node=node))
        self._pipeline.get_by_name("pictures").connect("new-sample", self._picture)
        self._pipeline.set_state(Gst.State.PLAYING)
        # GNOME ignores the first move and the first key: a click would land in
        # the top left corner, and a letter would be missing.
        self.move(*START)
        self.key(LEFT_SHIFT, True)
        self.key(LEFT_SHIFT, False)

    def _picture(self, sink: Gst.Element) -> Gst.FlowReturn:
        """Passes one picture on."""
        buffer = sink.emit("pull-sample").get_buffer()
        self._on_picture(buffer.extract_dup(0, buffer.get_size()))
        return Gst.FlowReturn.OK

    # ===========================================
    # D-Bus
    # ===========================================

    @staticmethod
    def _root(service: str) -> str:
        """Returns the path of a service's main object."""
        return "/" + service.replace(".", "/")

    def _subscribe(self, interface: str, signal: str, path: str, handler: Callable[..., None]) -> int:
        """Has handler called with the arguments of a signal, on the GLib thread. Returns the subscription."""
        return self._bus.signal_subscribe(
            None,
            interface,
            signal,
            path,
            None,
            Gio.DBusSignalFlags.NONE,
            lambda *event: handler(*event[5].unpack()),
        )

    def _call(self, interface: str, path: str, method: str, arguments: GLib.Variant | None = None) -> tuple:
        """Calls a method of GNOME and waits for the answer."""
        service = REMOTE_DESKTOP if interface.startswith(REMOTE_DESKTOP) else SCREEN_CAST
        return self._bus.call_sync(
            service, path, interface, method, arguments, None, Gio.DBusCallFlags.NONE, 5000
        ).unpack()

    def _property(self, interface: str, path: str, name: str) -> str:
        """Reads a property of the remote control session."""
        return self._bus.call_sync(
            REMOTE_DESKTOP,
            path,
            "org.freedesktop.DBus.Properties",
            "Get",
            GLib.Variant("(ss)", (interface, name)),
            None,
            Gio.DBusCallFlags.NONE,
            5000,
        ).unpack()[0]

    def _send(self, method: str, arguments: GLib.Variant) -> None:
        """Sends input without waiting; D-Bus keeps it in order."""
        self._bus.call(
            REMOTE_DESKTOP,
            self._control,
            f"{REMOTE_DESKTOP}.Session",
            method,
            arguments,
            None,
            Gio.DBusCallFlags.NONE,
            -1,
        )
