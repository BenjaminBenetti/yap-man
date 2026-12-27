import {mkdtempSync, rmSync, writeFileSync} from "node:fs";
import {tmpdir} from "node:os";
import {join} from "node:path";

const ENDINGS = {"image/png": "png", "image/jpeg": "jpg"};

/**
 * Keeps the last pictures that were put on it as files in the temp folder.
 *
 *   put 1, put 2 ... put 16, put 17 ─► 1 is thrown away
 */
export class Shelf {
  /**
   * @param {number} size - how many pictures it holds
   */
  constructor(size) {
    this._size = size;
    this._paths = new Map();
    this._count = 0;
  }

  /**
   * Keeps a picture, unless it was put here before, also if it was thrown away since.
   *
   * @param {string} id - which picture it is
   * @param {{data: string, mimeType: string}} picture - what is on it, as base64
   */
  put(id, {data, mimeType}) {
    if (this._paths.has(id))
      return;
    this._folder ??= mkdtempSync(join(tmpdir(), "yap-man-screenshots-"));
    const path = join(this._folder, `${++this._count}.${ENDINGS[mimeType] ?? "img"}`);
    writeFileSync(path, Buffer.from(data, "base64"), {mode: 0o600});
    this._paths.set(id, path);
    const kept = [...this._paths].filter(([, other]) => other);
    for (const [old, other] of kept.slice(0, Math.max(kept.length - this._size, 0))) {
      rmSync(other, {force: true});
      this._paths.set(old, null);
    }
  }

  /**
   * @param {string} id - which picture
   * @returns {string|null|undefined} where it is; null once it was thrown away
   */
  find(id) {
    return this._paths.get(id);
  }

  /** Throws everything away. */
  clear() {
    if (this._folder)
      rmSync(this._folder, {recursive: true, force: true});
    this._folder = undefined;
    this._paths.clear();
  }
}
