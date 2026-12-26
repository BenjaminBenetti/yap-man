"""Turns an uploaded audio file into the samples the speech models take."""

from __future__ import annotations

from typing import BinaryIO

import numpy as np
import soundfile
import soxr

SAMPLE_RATE = 16_000


class UnreadableAudioError(ValueError):
    """The upload is not an audio file this service can decode."""


def decode(file: BinaryIO) -> np.ndarray:
    """Decode WAV, FLAC, Ogg/Opus or MP3 to 16 kHz mono float32 samples."""
    try:
        samples, rate = soundfile.read(file, dtype="float32", always_2d=True)
    except (soundfile.SoundFileError, TypeError) as err:
        raise UnreadableAudioError("the file is not readable audio") from err
    mono = samples.mean(axis=1, dtype=np.float32)
    if rate != SAMPLE_RATE and len(mono):
        mono = soxr.resample(mono, rate, SAMPLE_RATE)
    return np.ascontiguousarray(mono, dtype=np.float32)
