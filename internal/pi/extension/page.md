# Pages

A page is HTML that is shown to the person on a sheet of glass in the middle of their screen.

- It is a whole page or only what goes in its body. Scripts, styles, animations and libraries from a CDN work.
- It is clear glass, and that is the background: leave html and body transparent. It is dark or light, depending on what is behind it, and the text and the colors below change with it. So never set white, black or gray yourself: use var(--text) and var(--dim). Plain HTML looks good by itself: headings, tables, lists, code, buttons and figures are styled to match.
- Ready to use: class "card" (a lighter pane), "grid" (cards side by side), "big" (a large number), "dim" (less important text), and the colors var(--text), var(--accent), var(--red), var(--yellow), var(--green), var(--blue), var(--dim).
- The sheet is as high as the page and scrolls if it does not fit, so do not use vh units. It is 760 pixels wide unless another width is chosen when it is shown.
- Local pictures work with file:// addresses. The page cannot read files, so put data in the page itself.
- Links open in the person's browser.
