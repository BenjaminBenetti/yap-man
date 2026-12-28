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
	// submit is set if it is said in hands-free mode.
	submit bool
	// final is set once nothing more will be said.
	final bool
	// gone is set once the text is there, or never will be.
	gone bool
	// unheard is set while there are no words in it, and it may be a noise. The
	// desktop does not know about it.
	unheard bool
}

// open begins an utterance.
func (e *Engine) open(from *session) *utterance {
	said := e.openUnheard(from)
	e.reveal(said)
	return said
}

// openUnheard begins an utterance that shows once there are words in it.
func (e *Engine) openUnheard(from *session) *utterance {
	e.lastID++
	return &utterance{id: e.lastID, submit: from.mode == HandsFree, unheard: true}
}

// reveal shows an utterance, whether there are words in it or not.
func (e *Engine) reveal(said *utterance) {
	said.unheard = false
	e.showDraft(said)
}

// showDraft tells the desktop the words so far.
func (e *Engine) showDraft(said *utterance) {
	text := said.draft.Text()
	if text != "" {
		said.unheard = false
	}
	if said.gone || said.unheard {
		return
	}
	if !said.final {
		// Speech to text ends every recording like a sentence, even halfway.
		text = strings.TrimRight(text, ".,")
	}
	e.emitter.Emit(Event{Event: "draft", ID: said.id, Text: text, Final: said.final, Submit: said.submit})
}

// drop tells the desktop that no text will come.
func (e *Engine) drop(said *utterance) {
	if said == nil || said.gone {
		return
	}
	said.gone = true
	if !said.unheard {
		e.emitter.Emit(Event{Event: "dropped", ID: said.id})
	}
}

// updateDraft asks the server for the words so far, if there is something new.
func (e *Engine) updateDraft(ctx context.Context, from *session) {
	if from.said == nil {
		return
	}
	if from.mode.hasTurns() {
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
			from := e.find(func(each *session) bool { return each.unsure && each.said == said })
			isWeighed := from != nil
			switch {
			case err != nil:
				// The text itself will say what is wrong, if it is still wrong then.
				said.draft.Fail(request)
				if isWeighed {
					e.goOn(from)
				}
			case !said.draft.Answer(request, text):
			case isWeighed:
				e.weigh(from, request)
			default:
				e.showDraft(said)
			}
		})
	}()
}
