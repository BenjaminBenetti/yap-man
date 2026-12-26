"""Starts the speech service: python -m yap_speech."""

from __future__ import annotations

import logging
import os

import uvicorn

from yap_speech.api.app import create_app
from yap_speech.config.settings import Settings
from yap_speech.transcription.transcribe_cpp_engine import TranscribeCppEngine
from yap_speech.transcription.turn_detector import TranscribeCppTurnDetector


def main() -> None:
    """Load the model, then serve requests until stopped."""
    logging.basicConfig(level=logging.INFO, format="%(levelname)s %(name)s: %(message)s")
    settings = Settings.from_env(os.environ)
    engine = TranscribeCppEngine(settings.model_path, settings.backend, settings.language)
    turns = (
        TranscribeCppTurnDetector(settings.turn_model_path) if settings.turn_model_path else None
    )
    uvicorn.run(create_app(settings, engine, turns), host=settings.host, port=settings.port)


if __name__ == "__main__":
    main()
