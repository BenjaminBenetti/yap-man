"""Serves the test desktop's page. Runs inside the GNOME session that it shows."""

import asyncio
import json
import os
from pathlib import Path
from urllib.parse import urlsplit

from aiohttp import WSMsgType, web

from microphone import RATE, Microphone
from screen import Screen
from speakers import Speakers

PAGE = Path(__file__).resolve().parent.parent / "page"
LOCAL_NAMES = {"localhost", "127.0.0.1"}
MICROPHONE = os.path.join(os.environ["XDG_RUNTIME_DIR"], "microphone")


class Pictures:
    """The latest picture of the screen, for any number of viewers."""

    def __init__(self) -> None:
        """Starts without a picture."""
        self.latest = b""
        self.number = 0
        self._changed = asyncio.Condition()

    async def put(self, picture: bytes) -> None:
        """Replaces the picture."""
        async with self._changed:
            self.latest = picture
            self.number += 1
            self._changed.notify_all()

    async def after(self, number: int) -> int:
        """Waits for a picture newer than the numbered one and returns its number."""
        async with self._changed:
            await self._changed.wait_for(lambda: self.number > number)
            return self.number


PICTURES = web.AppKey("pictures", Pictures)
SCREEN = web.AppKey("screen", Screen)


@web.middleware
async def only_this_page(request: web.Request, handler) -> web.StreamResponse:
    """Refuses other web sites, which could otherwise control the desktop through the user's browser."""
    origin = request.headers.get("Origin")
    if urlsplit(f"//{request.host}").hostname not in LOCAL_NAMES:
        raise web.HTTPForbidden(text="open this page as localhost")
    if origin is not None and urlsplit(origin).netloc != request.host:
        raise web.HTTPForbidden(text="wrong origin")
    if origin is None and request.path in ("/screen", "/microphone", "/speakers"):
        raise web.HTTPForbidden(text="no origin")
    response = await handler(request)
    if not response.prepared:
        response.headers["Cache-Control"] = "no-cache"
    return response


def apply(screen: Screen, event: dict) -> None:
    """Carries out one key or mouse event from the page."""
    match event:
        case {"type": "key", "code": int(code), "down": bool(down)}:
            screen.key(code, down)
        case {"type": "move", "x": float() | int() as x, "y": float() | int() as y}:
            screen.move(x, y)
        case {"type": "button", "button": int(number), "down": bool(down)}:
            screen.button(number, down)
        case {"type": "scroll", "dx": float() | int() as dx, "dy": float() | int() as dy}:
            screen.scroll(dx, dy)
        case {"type": "release"}:
            screen.release_all()


async def show_screen(request: web.Request) -> web.WebSocketResponse:
    """Sends pictures to a browser and takes its keys and mouse."""
    socket = web.WebSocketResponse(heartbeat=10)
    await socket.prepare(request)
    pictures = request.app[PICTURES]
    screen = request.app[SCREEN]
    # The browser says when it has drawn a picture, so that a slow one skips
    # pictures instead of falling behind.
    drawn = asyncio.Event()
    drawn.set()

    async def send() -> None:
        """Sends each new picture that the browser is ready for."""
        number = 0
        while True:
            await drawn.wait()
            drawn.clear()
            number = await pictures.after(number)
            await socket.send_bytes(pictures.latest)

    sending = asyncio.create_task(send())
    try:
        async for message in socket:
            if message.type != WSMsgType.TEXT:
                continue
            event = json.loads(message.data)
            if event.get("type") == "drawn":
                drawn.set()
            else:
                apply(screen, event)
    finally:
        sending.cancel()
        screen.release_all()
    return socket


async def hear_microphone(request: web.Request) -> web.WebSocketResponse:
    """Takes the sound of the browser's microphone."""
    if request.query.get("rate") != str(RATE):
        raise web.HTTPBadRequest(text=f"the rate has to be {RATE}")
    socket = web.WebSocketResponse(heartbeat=10)
    await socket.prepare(request)
    microphone = Microphone(MICROPHONE)
    try:
        async for message in socket:
            if message.type == WSMsgType.BINARY:
                microphone.play(message.data)
    finally:
        microphone.close()
    return socket


async def play_speakers(request: web.Request) -> web.WebSocketResponse:
    """Sends the sound of the desktop to a browser."""
    socket = web.WebSocketResponse(heartbeat=10)
    await socket.prepare(request)
    speakers = await Speakers.open()

    async def send() -> None:
        """Sends each piece of sound as it comes."""
        async for sound in speakers:
            await socket.send_bytes(sound)

    sending = asyncio.create_task(send())
    try:
        async for _ in socket:
            pass
    finally:
        sending.cancel()
        await speakers.close()
    return socket


async def index(_: web.Request) -> web.FileResponse:
    """Returns the page."""
    return web.FileResponse(PAGE / "index.html")


async def health(request: web.Request) -> web.Response:
    """Says whether there is a picture to show yet."""
    ready = request.app[PICTURES].number > 0
    return web.Response(status=200 if ready else 503, text="ok" if ready else "starting")


async def connect(app: web.Application) -> None:
    """Connects to the desktop when the server starts."""
    loop = asyncio.get_running_loop()
    pictures = app[PICTURES] = Pictures()
    app[SCREEN] = Screen(
        lambda picture: asyncio.run_coroutine_threadsafe(pictures.put(picture), loop)
    )


def main() -> None:
    """Serves the page until the session ends."""
    app = web.Application(middlewares=[only_this_page])
    app.on_startup.append(connect)
    app.router.add_get("/", index)
    app.router.add_get("/healthz", health)
    app.router.add_get("/screen", show_screen)
    app.router.add_get("/microphone", hear_microphone)
    app.router.add_get("/speakers", play_speakers)
    app.router.add_static("/page", PAGE)
    web.run_app(app, host="127.0.0.1", port=int(os.environ.get("YAP_DESKTOP_PORT", "6080")), print=None)


if __name__ == "__main__":
    main()
