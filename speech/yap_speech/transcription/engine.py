"""The interface every speech recognition engine provides."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Literal, Protocol

import numpy as np

Style = Literal["verbatim", "clean"]


@dataclass(frozen=True)
class Transcript:
    """Recognized text. truncated means the engine stopped before the audio ended."""

    text: str
    truncated: bool = False


class Transcriber(Protocol):
    """Recognizes speech in 16 kHz mono float32 samples."""

    def transcribe(self, samples: np.ndarray, language: str, style: Style) -> Transcript:
        """Return the text spoken in samples. Must be safe to call from any thread."""
        ...
