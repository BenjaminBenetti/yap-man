"""Plays the sound from the browser into the desktop's microphone."""

import asyncio

# More than this waiting to be played means that it is falling behind: 1 s at 48 kHz.
MOST_WAITING = 96_000


class Microphone:
    """One browser's sound, 16-bit mono, played into the sink that the microphone listens to."""

    def __init__(self, player: asyncio.subprocess.Process) -> None:
        """Wraps a running player; use open."""
        self._player = player

    @classmethod
    async def open(cls, rate: int) -> "Microphone":
        """Starts playing sound of the given sample rate."""
        return cls(
            await asyncio.create_subprocess_exec(
                "pacat",
                "--playback",
                "--raw",
                "--format=s16le",
                "--channels=1",
                f"--rate={rate}",
                "--latency-msec=40",
                "--device=browser",
                stdin=asyncio.subprocess.PIPE,
            )
        )

    def play(self, sound: bytes) -> None:
        """Plays a piece of sound, or drops it if too much is waiting already."""
        if self._player.stdin.transport.get_write_buffer_size() < MOST_WAITING:
            self._player.stdin.write(sound)

    async def close(self) -> None:
        """Stops playing."""
        if self._player.returncode is None:
            self._player.terminate()
        await self._player.wait()
