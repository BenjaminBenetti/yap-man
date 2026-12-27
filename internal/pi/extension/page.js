import {readFileSync} from "node:fs";
import {join} from "node:path";

/** How to write a page for the present tool. The thinker is told the same. */
export const PAGE = readFileSync(join(import.meta.dirname, "page.md"), "utf8");
