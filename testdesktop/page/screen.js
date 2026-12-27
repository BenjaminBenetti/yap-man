/** Draws the test desktop and sends it the mouse. */
export class Screen {
    /**
     * @param {HTMLCanvasElement} canvas - where to draw
     */
    constructor(canvas) {
        this._canvas = canvas;
        this._context = canvas.getContext('2d', {alpha: false});
    }

    /**
     * @param {Connection} connection - where the mouse goes
     */
    connectMouse(connection) {
        this._connection = connection;
        const canvas = this._canvas;
        canvas.addEventListener('pointermove', event => this._move(event));
        canvas.addEventListener('pointerdown', event => {
            canvas.setPointerCapture(event.pointerId);
            canvas.focus();
            this._move(event);
        });
        // Mouse events, unlike pointer events, come for every button.
        canvas.addEventListener('mousedown', event => this._button(event, true));
        canvas.addEventListener('mouseup', event => this._button(event, false));
        canvas.addEventListener('contextmenu', event => event.preventDefault());
        canvas.addEventListener('wheel', event => {
            event.preventDefault();
            const scale = event.deltaMode === WheelEvent.DOM_DELTA_LINE ? 16 : 1;
            connection.send({type: 'scroll', dx: event.deltaX * scale / 8, dy: event.deltaY * scale / 8});
        }, {passive: false});
    }

    /**
     * @param {ArrayBuffer} picture - a JPEG of the whole screen
     */
    async draw(picture) {
        const bitmap = await createImageBitmap(new Blob([picture], {type: 'image/jpeg'}));
        if (this._canvas.width !== bitmap.width || this._canvas.height !== bitmap.height) {
            this._canvas.width = bitmap.width;
            this._canvas.height = bitmap.height;
        }
        this._context.drawImage(bitmap, 0, 0);
        bitmap.close();
    }

    /**
     * @param {PointerEvent} event - where the mouse is
     */
    _move(event) {
        const box = this._canvas.getBoundingClientRect();
        this._connection.send({
            type: 'move',
            x: Math.max(0, Math.min(this._canvas.width - 1, (event.clientX - box.left) * this._canvas.width / box.width)),
            y: Math.max(0, Math.min(this._canvas.height - 1, (event.clientY - box.top) * this._canvas.height / box.height)),
        });
    }

    /**
     * @param {MouseEvent} event - which button
     * @param {boolean} down - whether it went down
     */
    _button(event, down) {
        this._connection.send({type: 'button', button: event.button, down});
    }
}
