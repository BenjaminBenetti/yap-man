"""Tests of the transcribe.cpp engine with a stand-in for the native library."""

from __future__ import annotations

from pathlib import Path
from types import SimpleNamespace

import numpy as np
import pytest
import transcribe_cpp

from yap_speech.transcription.engine import Transcript
from yap_speech.transcription.transcribe_cpp_engine import MIN_SAMPLES, TranscribeCppEngine


class FakeSession:
    """Answers every run with the same outcome and counts the runs."""

    def __init__(self) -> None:
        """Start by answering with text."""
        self.error: Exception | None = None
        self.runs = 0

    def run(self, samples: np.ndarray, **options: str) -> SimpleNamespace:
        """Return text, or raise the error that was set."""
        self.runs += 1
        if self.error:
            raise self.error
        return SimpleNamespace(text=" hello ")


@pytest.fixture
def session(monkeypatch: pytest.MonkeyPatch) -> FakeSession:
    """Replace the native model with one that hands out a fake session."""
    fake = FakeSession()
    monkeypatch.setattr(
        transcribe_cpp, "Model", lambda path, backend: SimpleNamespace(session=lambda: fake)
    )
    return fake


def test_accidental_tap_is_empty(session: FakeSession) -> None:
    """Audio too short to hold a word never reaches the model, which would reject it."""
    engine = TranscribeCppEngine(Path("m.gguf"), "auto", "en")
    warm_up = session.runs
    for length in (0, 200, MIN_SAMPLES - 1):
        assert engine.transcribe(np.zeros(length, np.float32), "en", "clean") == Transcript("")
    assert session.runs == warm_up
    assert engine.transcribe(np.zeros(MIN_SAMPLES, np.float32), "en", "clean").text == "hello"


def test_keeps_the_text_of_a_cut_short_transcript(session: FakeSession) -> None:
    """When the model stops early, what it got so far is returned and marked."""
    engine = TranscribeCppEngine(Path("m.gguf"), "auto", "en")
    error = transcribe_cpp.OutputTruncated("stopped early")
    error.partial_result = SimpleNamespace(text="most of it ")
    session.error = error
    result = engine.transcribe(np.zeros(16_000, np.float32), "en", "verbatim")
    assert result == Transcript("most of it", truncated=True)
