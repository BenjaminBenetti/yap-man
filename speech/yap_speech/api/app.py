"""OpenAI-compatible HTTP API for transcription.

Transcripts and audio are never logged or stored.
"""

from __future__ import annotations

import logging
import secrets
import time
from typing import Annotated, Literal

import numpy as np
from fastapi import Depends, FastAPI, File, Form, HTTPException, Request, Response, UploadFile
from fastapi.responses import PlainTextResponse
from fastapi.security import HTTPAuthorizationCredentials, HTTPBearer

from yap_speech.audio.decoder import SAMPLE_RATE, UnreadableAudioError, decode
from yap_speech.config.settings import Settings
from yap_speech.transcription.engine import Style, Transcriber
from yap_speech.transcription.turn_detector import TurnDetector

log = logging.getLogger(__name__)

_bearer = HTTPBearer(auto_error=False)


def create_app(
    settings: Settings, transcriber: Transcriber, turn_detector: TurnDetector | None = None
) -> FastAPI:
    """Build the API around loaded models. The turn detector is optional."""
    app = FastAPI(title="yap-man speech", docs_url=None, redoc_url=None, openapi_url=None)

    def require_key(
        credentials: Annotated[HTTPAuthorizationCredentials | None, Depends(_bearer)],
    ) -> None:
        """Reject a request without the configured key; any request is fine if none is set."""
        if settings.api_key is None:
            return
        given = credentials.credentials if credentials else ""
        if not secrets.compare_digest(given.encode(), settings.api_key.encode()):
            raise HTTPException(401, "missing or wrong API key")

    def limit_upload(request: Request) -> None:
        """Reject a request that says it is over the size limit, before reading its body."""
        length = request.headers.get("content-length", "")
        if not length.isdigit():
            raise HTTPException(411, "a Content-Length header is required")
        if int(length) > settings.max_upload_bytes:
            raise HTTPException(413, "the audio file is too large")

    def read_audio(file: UploadFile) -> np.ndarray:
        """Decode an upload, or answer that it is not audio."""
        try:
            return decode(file.file)
        except UnreadableAudioError as err:
            raise HTTPException(400, str(err)) from err

    @app.get("/health")
    def health() -> dict[str, str]:
        """Report that the model is loaded and requests are served."""
        return {"status": "ok", "model": settings.model_name}

    @app.get("/v1/models", dependencies=[Depends(require_key)])
    def models() -> dict[str, object]:
        """List the one model this service has loaded."""
        model = {"id": settings.model_name, "object": "model", "created": 0, "owned_by": "yap-man"}
        return {"object": "list", "data": [model]}

    @app.post(
        "/v1/audio/transcriptions",
        dependencies=[Depends(require_key), Depends(limit_upload)],
        response_model=None,
    )
    def transcriptions(
        file: Annotated[UploadFile, File()],
        language: Annotated[str, Form()] = settings.language,
        response_format: Annotated[Literal["json", "text"], Form()] = "json",
        style: Annotated[Style, Form()] = "verbatim",
    ) -> Response | dict[str, object]:
        """Transcribe one audio file.

        style is this service's own addition to the OpenAI API: "clean" leaves
        out filler words and false starts. The model field is accepted and
        ignored, since only one model is loaded.
        """
        started = time.perf_counter()
        samples = read_audio(file)
        transcript = transcriber.transcribe(samples, language, style)
        log.info(
            "transcribed %.1f s of audio in %.2f s",
            len(samples) / SAMPLE_RATE,
            time.perf_counter() - started,
        )
        if response_format == "text":
            return PlainTextResponse(transcript.text)
        return {"text": transcript.text, "truncated": transcript.truncated}

    @app.post("/v1/audio/turns", dependencies=[Depends(require_key), Depends(limit_upload)])
    def turns(file: Annotated[UploadFile, File()]) -> dict[str, object]:
        """Tell whether the speaker in one audio file is done talking.

        This is this service's own addition to the OpenAI API.
        """
        if turn_detector is None:
            raise HTTPException(501, "no turn model is configured")
        turn = turn_detector.judge(read_audio(file))
        return {"ended": turn.ended, "probability": turn.probability}

    return app
