const RETRY_MS = 700;

/** A WebSocket to the test desktop that comes back after the desktop restarts. */
export class Connection {
    /**
     * @param {string} path - what to connect to, such as /screen
     * @param {object} handlers - what to call
     * @param {Function} [handlers.onMessage] - gets each binary message
     * @param {Function} [handlers.onOpen] - the connection is there, for the first time or again
     * @param {Function} [handlers.onClose] - the connection was lost
     */
    constructor(path, {onMessage, onOpen, onClose}) {
        this._path = path;
        this._handlers = {onMessage, onOpen, onClose};
        this._connect();
    }

    /**
     * Sends data, or drops it while there is no connection.
     *
     * @param {object|ArrayBuffer} data - an event, or sound
     */
    send(data) {
        if (this._socket.readyState === WebSocket.OPEN)
            this._socket.send(data instanceof ArrayBuffer ? data : JSON.stringify(data));
    }

    /** Ends the connection for good. */
    close() {
        this._closed = true;
        this._socket.close();
    }

    /** Connects, and again whenever the connection is lost. */
    _connect() {
        this._socket = new WebSocket(`ws://${location.host}${this._path}`);
        this._socket.binaryType = 'arraybuffer';
        this._socket.onopen = () => this._handlers.onOpen?.();
        this._socket.onmessage = event => this._handlers.onMessage?.(event.data);
        this._socket.onclose = () => {
            if (this._closed)
                return;
            this._handlers.onClose?.();
            setTimeout(() => this._closed || this._connect(), RETRY_MS);
        };
    }
}
