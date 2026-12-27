package engine

import (
	"context"
	"strings"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/draft"
)

// draftTimeout is how long to wait for a draft: later it is out of date.
const draftTimeout = 5 * time.Second

// utterance is one thing someone says, from the first sound to its text. The
// desktop shows its draft until the text is there.
//
//	open ─► "draft"... ─► close ─► "draft", final ─► "text"
//	                                             └─► "dropped"
type utterance struct {
	id    int
	draft draft.Draft
	// final is set once nothing more will be said.
	final bool
	// gone is set once the text is there, or never will be.
	gone bool
}

// open begins an utterance.
func (e *Engine) open() *utterance {
	e.lastID++
	said := &utterance{id: e.lastID}
	e.showDraft(said)
	return said
}

// showDraft tells the desktop the words so far.
func (e *Engine) showDraft(said *utterance) {
	if said.gone {
		return
	}
	text := said.draft.Text()
	if !said.final {
		// Speech to text ends every recording like a sentence, even halfway.
		text = strings.TrimRight(text, ".,")
	}
	e.emitter.Emit(Event{Event: "draft", ID: said.id, Text: text, Final: said.final})
}

// drop tells the desktop that no text will come.
func (e *Engine) drop(said *utterance) {
	if said != nil && !said.gone {
		said.gone = true
		e.emitter.Emit(Event{Event: "dropped", ID: said.id})
	}
}

// updateDraft asks the server for the words so far, if there is something new.
func (e *Engine) updateDraft(ctx context.Context, from *session) {
	if from.said == nil {
		return
	}
	if from.mode == HandsFree {
		e.ask(ctx, from.said, from.said.draft.Next(from.turns.Turn(), from.turns.Quiet()))
	} else if from.ending.HeardVoice() {
		e.ask(ctx, from.said, from.said.draft.Next(from.pcm, from.ending.Quiet()))
	}
}

// ask has the server turn one request into text.
func (e *Engine) ask(ctx context.Context, said *utterance, request *draft.Request) {
	if request == nil {
		return
	}
	pcm := append([]byte(nil), request.PCM...)
	go func() {
		asking, cancel := context.WithTimeout(ctx, draftTimeout)
		defer cancel()
		text, err := e.server.Draft(asking, pcm)
		e.send(ctx, func() {
			if err != nil {
				// The text itself will say what is wrong, if it is still wrong then.
				said.draft.Fail(request)
			} else if said.draft.Answer(request, text) {
				e.showDraft(said)
			}
		})
	}()
}
