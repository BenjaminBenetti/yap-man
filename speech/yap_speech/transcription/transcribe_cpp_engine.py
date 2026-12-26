"""Speech recognition with transcribe.cpp, on the GPU when there is one."""

from __future__ import annotations

import logging
import threading
from pathlib import Path

import numpy as np
import transcribe_cpp

from yap_speech.audio.decoder import SAMPLE_RATE
from yap_speech.transcription.engine import Style, Transcript

log = logging.getLogger(__name__)

# A tenth of a second: too short for a word, and near the least the models take.
MIN_SAMPLES = SAMPLE_RATE // 10


class TranscribeCppEngine:
    """Keeps one model loaded and runs one transcription at a time on it."""

    def __init__(self, model_path: Path, backend: str, language: str) -> None:
        """Load the model and run it once, so the first real request is not slow."""
        self._model = transcribe_cpp.Model(str(model_path), backend=backend)
        self._session = self._model.session()
        self._lock = threading.Lock()
        self.transcribe(np.zeros(SAMPLE_RATE, dtype=np.float32), language, "verbatim")

    def transcribe(self, samples: np.ndarray, language: str, style: Style) -> Transcript:
        """Return the text spoken in samples; empty when they are too short to hold speech."""
        if len(samples) < MIN_SAMPLES:
            return Transcript("")
        try:
            with self._lock:
                result = self._session.run(samples, language=language, transcript_style=style)
        except transcribe_cpp.InputTooShort:
            return Transcript("")
        except transcribe_cpp.OutputTruncated as err:
            # Most of a long dictation is worth more to the speaker than an error.
            log.warning("transcript cut short: %s", type(err).__name__)
            partial = err.partial_result
            return Transcript(partial.text.strip() if partial else "", truncated=True)
        return Transcript(result.text.strip())
