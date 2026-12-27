"""Passes the sound from the browser on to the desktop's microphone."""

import fcntl
import os

# What the desktop's microphone expects, in 16-bit mono samples a second.
RATE = 48_000

# How much sound can wait for the desktop: 85 ms. More would only be a delay.
MOST_WAITING = 8_192


class Microphone:
    """The pipe that PulseAudio reads the desktop's microphone from."""

    def __init__(self, path: str) -> None:
        """Opens the pipe."""
        self._pipe = os.open(path, os.O_WRONLY | os.O_NONBLOCK)
        fcntl.fcntl(self._pipe, fcntl.F_SETPIPE_SZ, MOST_WAITING)

    def play(self, sound: bytes) -> None:
        """Passes on a piece of sound, or drops it if the desktop is not listening."""
        try:
            os.write(self._pipe, sound)
        except BlockingIOError:
            pass

    def close(self) -> None:
        """Closes the pipe."""
        os.close(self._pipe)
