"""Tells whether someone has finished talking or only paused."""

from __future__ import annotations

import threading
from dataclasses import dataclass
from pathlib import Path
from typing import Protocol

import numpy as np
import transcribe_cpp

from yap_speech.audio.decoder import SAMPLE_RATE


@dataclass(frozen=True)
class Turn:
    """Whether the speaker is done, and how likely that is from 0 to 1."""

    ended: bool
    probability: float


class TurnDetector(Protocol):
    """Judges the audio of one turn, from where the speaker started to a pause."""

    def judge(self, samples: np.ndarray) -> Turn:
        """Judge 16 kHz mono float32 samples. Must be safe to call from any thread."""
        ...


class TranscribeCppTurnDetector:
    """Judges by how the speaker sounds, with a transcribe.cpp turn model on the CPU."""

    def __init__(self, model_path: Path) -> None:
        """Load the model and run it once, so the first real request is not slow."""
        self._model = transcribe_cpp.Model(str(model_path))
        self._session = self._model.turn_session(n_threads=4)
        self._lock = threading.Lock()
        self.judge(np.zeros(SAMPLE_RATE, dtype=np.float32))

    def judge(self, samples: np.ndarray) -> Turn:
        """Judge one turn; the model listens to its last seconds."""
        with self._lock:
            result = self._session.run(samples)
        return Turn(ended=result.ended, probability=result.p)
