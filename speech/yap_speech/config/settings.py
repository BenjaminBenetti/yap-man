"""Settings of the speech service, read from environment variables."""

from __future__ import annotations

from collections.abc import Mapping
from dataclasses import dataclass
from pathlib import Path


@dataclass(frozen=True)
class Settings:
    """Everything the service can be configured with."""

    model_path: Path
    model_name: str
    turn_model_path: Path | None
    backend: str
    language: str
    api_key: str | None
    host: str
    port: int
    max_upload_bytes: int

    @classmethod
    def from_env(cls, env: Mapping[str, str]) -> Settings:
        """Build the settings from SPEECH_* variables; only the model path is required."""
        path = env.get("SPEECH_MODEL_PATH", "")
        if not path:
            raise ValueError("SPEECH_MODEL_PATH is not set")
        turn_path = env.get("SPEECH_TURN_MODEL_PATH")
        return cls(
            model_path=Path(path),
            model_name=env.get("SPEECH_MODEL_NAME") or Path(path).stem,
            turn_model_path=Path(turn_path) if turn_path else None,
            backend=env.get("SPEECH_BACKEND") or "auto",
            language=env.get("SPEECH_LANGUAGE") or "en",
            api_key=env.get("SPEECH_API_KEY") or None,
            host=env.get("SPEECH_HOST") or "0.0.0.0",
            port=int(env.get("SPEECH_PORT") or 8090),
            max_upload_bytes=int(env.get("SPEECH_MAX_UPLOAD_MB") or 100) * 1024 * 1024,
        )
