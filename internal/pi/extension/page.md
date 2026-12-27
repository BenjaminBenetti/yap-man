# Pages

A page is HTML that is shown to the person in a panel on their screen. It looks like a program in a terminal: nearly black glass, a terminal font, amber, and boxes of thin lines with their titles on the line.

- It is a whole page or only what goes in its body. Scripts, styles, animations and libraries from a CDN work.
- Begin with a short h1: it goes on the frame, as the title. The title of a box is an h3 that comes first in it. Write titles, the h1 too, and the heads of tables in lower case, except for names.
- Plain HTML looks right by itself: headings, tables, lists, code, buttons, figures, and progress or meter as a bar of small blocks. Keep to that. The background is there already: leave html and body transparent, and add no gradients, shadows, round corners, emoji or other fonts.
- Ready to use: class "card" (a box), "grid" (boxes side by side), "big" (a large number, with its unit in small), "num" (numbers in a table, for th and td), "cmd" (a command, without the $), "dim" (less important text), and the colors var(--text), var(--accent), var(--red), var(--yellow), var(--green), var(--blue), var(--dim) and var(--line). Use red, green and blue only where they mean something. A chart is mostly var(--accent) on var(--line).
- For example: <h1>disk space</h1><p class="dim">The backup disk is nearly full.</p><div class="grid"><div class="card"><h3>backups</h3><div class="big">1.7 <small>/ 2 TB</small></div><progress value="85" max="100"></progress></div></div>
- A panel is as high as its page, and scrolls if that does not fit, so do not use vh units. It is 760 pixels wide in the middle of the screen and 420 elsewhere, unless another width is chosen when it is shown. In a small one, leave out what is not needed: a title and a few lines or one box.
- A panel can also have a size of its own: an area of the screen, or all of it. Then the page should fill it: give class "rest" to the direct child of body that takes the height that is left, and use percent or vh inside. On a whole monitor the text is larger by itself; use rem and not pixels.
- Local pictures work with file:// addresses. The page cannot read files, so put data in the page itself.
- For what changes, a page can count or fetch by itself with a script. For what only this computer knows, a program prints the page, again and again: any executable file, such as a shell or Python script, that writes the whole page to standard output and ends within a few seconds. Leave scripts out of such a page: it then changes without a flash.
- Links open in the person's browser.
