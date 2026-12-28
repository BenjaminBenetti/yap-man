# Using Yap Man

- **Hold the space bar and talk.** It types about four spaces first, takes them
  back and starts listening. Let go, and the text goes into whatever has keyboard
  focus. Tapping it, or holding it for less, still types spaces. It works like that
  in hands-free mode and computer control too, which pause meanwhile.
- **Super+Space** turns hands-free mode on and off: talk, and when you are done
  the text is typed and Enter is pressed. If you go on before the text is there,
  it all becomes one text; a noise does not count. Turning it off drops what you
  said last, if that is not typed yet.
- **Super+X** changes the text that is in a text box already. Its words fly into
  the bubble; say what should change, such as "make it friendlier" or "add a
  paragraph about the budget", and the new text takes their place. See
  [below](#editing).
- **The words show up as you say them**, in a bubble at the bottom of the screen
  and, in most apps, the last few at the text cursor too. A small block moves with
  your voice. Once you are done it becomes a spinner, until the tidied text takes
  their place.
- The YM icon in the top bar has switches for both, and opens the settings. It
  turns red while it listens, and yellow while it works out the text.
- **Shift+Super+Space** turns computer control on and off: an agent does what you
  say. See [computer control](computer-control.md).
- **Other keys?** Click a shortcut under **Shortcuts** in the settings and press the
  new ones. It says so if they are used for something else already.
- **Other colors?** Click **Color theme** under **Look** in the settings. There are 57:
  Gruvbox, Gruvbox Material, Gruvbox Baby, Catppuccin, Tokyo Night, Dracula, Nord,
  Solarized, One, Rosé Pine, Everforest, Kanagawa and more. All that Yap Man shows
  takes on the one you choose at once, and so do pages that the agent made. Where a
  palette has a color that is hard to read, it is a little clearer here.
- **Too fast or too slow for you?** The **Submit delay** in the settings is how long
  hands-free mode and computer control wait after you stop talking, from quick to
  relaxed. If what you said sounds unfinished, they always wait longer.
- **Watching a video?** No need to pause it: what the computer plays is left out, and
  not taken for you talking. The louder it is, the more words talking over it costs.
  **Echo cancellation** in the settings turns this off, once for the space bar, and
  once for hands-free mode and computer control. With headphones it is off by itself,
  as the microphone does not hear the video then. It uses most of one processor core,
  and only while something plays.
- **Clean up**, in the same menu, says what happens to your words:

  | | What you get |
  |---|---|
  | Off | Every word as you said it |
  | Tidy | Your words, without the ums, false starts and repetition |
  | Convey | What you meant: ramble as long as you like, and it writes the message |

The settings are also the place to change how many spaces it takes until it
listens.

Super+Space switches keyboard layouts in GNOME by default. Yap Man takes it over.
Either give it other keys, or give layouts others in GNOME's keyboard settings.

## Editing

Click into a text box, press **Super+X** and say what to change. Works in most apps,
such as Slack, mail and anything on a web page.

- **Super+X once more**, before the new text is there, cancels it.
- **Ctrl+Z** in the app brings the old text back.
- The text stays in the box until there is a new one. If it is another one by then,
  or you are in another window, nothing is replaced: the new text is copied, to
  paste it yourself.
- What you had copied before is still copied afterwards.
- It changes plain text: bold words, links and mentions lose what makes them special.
- It does not work in terminals, where the keys for it mean something else, nor with
  more than 8000 characters.

It selects all of the text and copies it, as Ctrl+A and Ctrl+C do. The language model
gets that and your words. It may think about them first, but only what it marks as the
new text goes into the box; if it marks none, nothing changes.
