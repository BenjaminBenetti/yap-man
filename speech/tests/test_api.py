"""Tests of the HTTP API with a stand-in for the speech model."""

from __future__ import annotations

import io

import numpy as np
import pytest
import soundfile
from fastapi.testclient import TestClient

from yap_speech.api.app import create_app
from yap_speech.config.settings import Settings
from yap_speech.transcription.engine import Style, Transcript
from yap_speech.transcription.turn_detector import Turn

KEY = {"Authorization": "Bearer secret"}
URL = "/v1/audio/transcriptions"


class FakeTranscriber:
    """Records what it was asked to transcribe and answers with fixed text."""

    def __init__(self) -> None:
        """Start with no calls recorded."""
        self.calls: list[tuple[np.ndarray, str, Style]] = []

    def transcribe(self, samples: np.ndarray, language: str, style: Style) -> Transcript:
        """Record the call."""
        self.calls.append((samples, language, style))
        return Transcript("hello there")


def audio(rate: int = 16_000, channels: int = 1, seconds: float = 1.0, kind: str = "WAV") -> bytes:
    """Return a sine tone as an audio file."""
    t = np.arange(int(rate * seconds)) / rate
    tone = np.repeat(np.sin(t * 440 * 2 * np.pi)[:, None] * 0.3, channels, axis=1)
    out = io.BytesIO()
    soundfile.write(out, tone, rate, format=kind)
    return out.getvalue()


@pytest.fixture
def fake() -> FakeTranscriber:
    """A fresh stand-in transcriber."""
    return FakeTranscriber()


@pytest.fixture
def client(fake: FakeTranscriber) -> TestClient:
    """A client of a service that needs a key and takes 1 MB uploads."""
    env = {
        "SPEECH_MODEL_PATH": "/models/some-model.gguf",
        "SPEECH_API_KEY": "secret",
        "SPEECH_MAX_UPLOAD_MB": "1",
    }
    return TestClient(create_app(Settings.from_env(env), fake))


def test_transcribes_with_openai_fields(client: TestClient, fake: FakeTranscriber) -> None:
    """A standard OpenAI request works, and defaults apply."""
    reply = client.post(URL, headers=KEY, files={"file": audio()}, data={"model": "whisper-1"})
    assert reply.status_code == 200
    assert reply.json() == {"text": "hello there", "truncated": False}
    samples, language, style = fake.calls[0]
    assert (len(samples), samples.dtype, language, style) == (16_000, np.float32, "en", "verbatim")


def test_options_reach_the_model(client: TestClient, fake: FakeTranscriber) -> None:
    """Language and style are passed on, and plain text can be asked for."""
    data = {"language": "fr", "style": "clean", "response_format": "text"}
    reply = client.post(URL, headers=KEY, files={"file": audio()}, data=data)
    assert reply.text == "hello there"
    assert fake.calls[0][1:] == ("fr", "clean")


@pytest.mark.parametrize("kind", ["WAV", "FLAC", "OGG", "MP3"])
def test_converts_other_formats(client: TestClient, fake: FakeTranscriber, kind: str) -> None:
    """Stereo 48 kHz audio of any supported format reaches the model as 16 kHz mono."""
    file = audio(rate=48_000, channels=2, kind=kind)
    assert client.post(URL, headers=KEY, files={"file": file}).status_code == 200
    samples = fake.calls[0][0]
    assert samples.ndim == 1
    assert len(samples) == pytest.approx(16_000, rel=0.1)


@pytest.mark.parametrize("headers", [{}, {"Authorization": "Bearer wrong"}])
def test_needs_the_key(client: TestClient, fake: FakeTranscriber, headers: dict[str, str]) -> None:
    """Without the right key nothing is transcribed or listed."""
    assert client.post(URL, headers=headers, files={"file": audio()}).status_code == 401
    assert client.get("/v1/models", headers=headers).status_code == 401
    assert fake.calls == []


def test_rejects_bad_uploads(client: TestClient, fake: FakeTranscriber) -> None:
    """Something that is not audio, or is too large, is refused with a clear status."""
    assert client.post(URL, headers=KEY, files={"file": b"not audio"}).status_code == 400
    big = client.post(URL, headers=KEY, files={"file": audio(seconds=40)})
    assert big.status_code == 413
    assert fake.calls == []


def test_turns(fake: FakeTranscriber) -> None:
    """The turn detector's judgement is returned, to those with the key."""

    class FakeDetector:
        """Says that everyone is done talking."""

        def judge(self, samples: np.ndarray) -> Turn:
            """Judge one second of audio."""
            assert len(samples) == 16_000
            return Turn(ended=True, probability=0.9)

    env = {"SPEECH_MODEL_PATH": "m.gguf", "SPEECH_API_KEY": "secret"}
    client = TestClient(create_app(Settings.from_env(env), fake, FakeDetector()))
    reply = client.post("/v1/audio/turns", headers=KEY, files={"file": audio()})
    assert reply.json() == {"ended": True, "probability": 0.9}
    assert client.post("/v1/audio/turns", files={"file": audio()}).status_code == 401


def test_turns_without_a_model(client: TestClient) -> None:
    """A service without a turn model says so, instead of guessing."""
    reply = client.post("/v1/audio/turns", headers=KEY, files={"file": audio()})
    assert reply.status_code == 501


def test_health_and_models(client: TestClient) -> None:
    """Health needs no key; the model is named after its file."""
    assert client.get("/health").json() == {"status": "ok", "model": "some-model"}
    assert client.get("/v1/models", headers=KEY).json()["data"][0]["id"] == "some-model"


def test_model_path_is_required() -> None:
    """The service does not start without a model."""
    with pytest.raises(ValueError, match="SPEECH_MODEL_PATH"):
        Settings.from_env({})
