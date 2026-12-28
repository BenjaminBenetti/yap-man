"""Passes what the desktop plays on to the browser."""

import asyncio
from asyncio.subprocess import PIPE, Process
from collections.abc import AsyncIterator

# What the page expects: 16-bit mono samples, this many a second.
RATE = 48_000

# How much sound to send at a time: 20 ms.
PIECE = RATE // 50 * 2


class Speakers:
    """A recording of what the desktop plays."""

    def __init__(self, recording: Process) -> None:
        """Takes a recording in progress; see open."""
        self._recording = recording

    @classmethod
    async def open(cls) -> "Speakers":
        """Starts recording."""
        options = ("--raw", "--format=s16le", f"--rate={RATE}", "--channels=1", "--latency-msec=20")
        return cls(await asyncio.create_subprocess_exec("parec", "-d", "@DEFAULT_MONITOR@", *options, stdout=PIPE))

    async def __aiter__(self) -> AsyncIterator[bytes]:
        """Returns the sound in pieces, until the recording ends."""
        try:
            while True:
                yield await self._recording.stdout.readexactly(PIECE)
        except asyncio.IncompleteReadError:
            return

    async def close(self) -> None:
        """Stops recording."""
        if self._recording.returncode is None:
            self._recording.terminate()
        await self._recording.wait()
