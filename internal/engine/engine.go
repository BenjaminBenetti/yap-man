package engine

import (
	"context"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
	"github.com/BenjaminBenetti/yap-man/internal/draft"
	"github.com/BenjaminBenetti/yap-man/internal/spoken"
	"github.com/BenjaminBenetti/yap-man/internal/turn"
	"github.com/BenjaminBenetti/yap-man/internal/wording"
)

const (
	// shortest is the least audio worth sending: anything less is a slip.
	shortest = 300 * time.Millisecond
	// judged is how much of the end of a turn the server gets to judge.
	judged = 8 * time.Second
	// judgeTimeout is how long to wait for a judgement: later it is no use.
	judgeTimeout = 2 * time.Second
	// longestHold stops a recording whose end never comes.
	longestHold = 10 * time.Minute
	// levelEvery is how many pieces of audio there are to each level event.
	levelEvery = 3
	// noiseQuiet is the quiet after a sound that says it is over.
	noiseQuiet = 300 * time.Millisecond
	// longestDoubt is how long a text waits for whether a sound is talking.
	longestDoubt = 2 * time.Second
	// patience is how long it usually has to be quiet before a text is handed over,
	// so that people can go on after a pause. The pace makes it longer or shorter.
	patience = 2500 * time.Millisecond
	// rewriting is how much less that is for a text that is rewritten. With the usual
	// pace, the server takes longer than what is left, so nothing waits needlessly.
	rewriting = 1500 * time.Millisecond
	// joinable is the longest turn that what is said next is still added to. It
	// leaves room below the longest turn, or talk without end would never be sent.
	joinable = 4 * time.Minute
	// missable is how many pieces of audio are kept that a hold hides from hands-free
	// mode: 5 s. By then it is clear whether the key is held or typed.
	missable = 250
	// backlog is how many texts can be waiting for the server.
	backlog = 32
)

// Recorder passes audio from the microphone to sink until ctx is done. The audio is
// only valid during the call.
type Recorder interface {
	Record(ctx context.Context, sink func(audio.Piece)) error
}

// Server turns speech into text and judges whether a speaker is done.
type Server interface {
	// Prepare says that someone starts to talk, and wants text in this style. It
	// returns at once.
	Prepare(style wording.Style)
	// PrepareEdit is Prepare for someone who is going to change a text.
	PrepareEdit()
	// Edit returns text with the change made that someone asked for.
	Edit(ctx context.Context, text, change string) (string, error)
	Dictate(ctx context.Context, pcm []byte, style wording.Style) (string, error)
	TurnEnded(ctx context.Context, pcm []byte) (bool, error)
	// Draft quickly returns the text in pcm as recognized.
	Draft(ctx context.Context, pcm []byte) (string, error)
}

// Engine runs one recording at a time, but a hold can interrupt hands-free mode. All
// its state belongs to the goroutine in Run; everything else reaches it through the
// inbox.
//
//	hands-free ─► hold starts ─► interrupted ─┬─ the hold ends ─► goes on
//	                                          └─ it was no hold ─► hears what it missed, goes on
type Engine struct {
	recorder Recorder
	// echoless leaves out what the computer plays.
	echoless Recorder
	server   Server
	emitter  *Emitter

	inbox   chan func()
	jobs    chan *job
	session *session
	// interrupted is what goes on after session; nil if nothing does.
	interrupted *session
	pending     int
	state       State
	lastID      int
	// cancelJobs drops the dictations that are being worked on.
	cancelJobs context.CancelFunc
	jobsCtx    context.Context
}

// session is one recording, from start to stop.
type session struct {
	mode  Mode
	style wording.Style
	// stop closes the microphone.
	stop context.CancelFunc
	// cancelsEcho is whether what the computer plays is left out.
	cancelsEcho bool
	pcm         []byte
	turns       *turn.Segmenter
	// pace is how long to wait for more after a pause in hands-free mode, compared to
	// usual.
	pace     float64
	ending   turn.Ending
	talking  bool
	stopping bool
	pieces   int
	// missed is what the microphone heard while a hold interrupted this.
	missed []audio.Piece
	// turnID tells a late judgement about an earlier pause from a current one.
	turnID int
	// said is what is being said right now; nil while nobody talks.
	said *utterance
	// sent is the last turn while its text has not arrived.
	sent *job
	// unsure is set while there is a sound and sent is on its way: someone goes on
	// talking, or puts down a cup.
	unsure bool
	// ready hands over the text of sent, which is held back for now.
	ready func()
	// original is the text to change; nil unless that is the mode.
	original *original
}

// setPace changes how long to wait for more after a pause: 1, or nothing, is as usual.
func (s *session) setPace(pace float64) {
	if pace <= 0 {
		pace = 1
	}
	s.pace = pace
	s.turns.SetTiming(turn.DefaultTiming.Paced(pace))
}

// patience returns how long it has to be quiet before a text is handed over.
func (s *session) patience() time.Duration {
	wait := time.Duration(float64(patience) * s.pace)
	if s.style != wording.AsSaid {
		wait -= rewriting
	}
	return wait
}

// job is one recording for the server to turn into text.
type job struct {
	ctx    context.Context
	drop   context.CancelFunc
	pcm    []byte
	style  wording.Style
	submit bool
	said   *utterance
	// due is when its text can be handed over; zero if that is at once.
	due time.Time
	// original is the text that this says how to change, if it does.
	original *original
}

// New returns an Engine. echoless is recorder without what the computer plays.
func New(recorder, echoless Recorder, server Server, emitter *Emitter) *Engine {
	return &Engine{
		recorder: recorder,
		echoless: echoless,
		server:   server,
		emitter:  emitter,
		inbox:    make(chan func(), 64),
		jobs:     make(chan *job, backlog),
	}
}

// Run carries out commands until ctx is done or commands is closed.
func (e *Engine) Run(ctx context.Context, commands <-chan Command) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	e.jobsCtx, e.cancelJobs = context.WithCancel(ctx)
	go e.work(ctx)
	e.show()
	for {
		select {
		case <-ctx.Done():
			return
		case command, ok := <-commands:
			if !ok {
				return
			}
			e.carryOut(ctx, command)
		case handle := <-e.inbox:
			handle()
		}
		e.show()
	}
}

// carryOut runs one command. Commands that make no sense right now do nothing.
func (e *Engine) carryOut(ctx context.Context, command Command) {
	switch command.Command {
	case "start":
		if e.session != nil && e.session.stopping {
			// They are talking again already: the last recording ends here.
			e.finishHold(e.session)
		}
		switch {
		case e.session == nil:
			e.start(ctx, command)
		case e.session.mode == HandsFree && command.Mode == Hold:
			interrupted := e.session
			e.start(ctx, command)
			e.interrupted = interrupted
		}
	case "text":
		if e.session != nil && e.session.original != nil {
			e.session.original.set(command.Text)
		}
	case "pace":
		if listening := e.handsFree(); listening != nil {
			listening.setPace(command.Pace)
		}
	case "echo":
		if listening := e.handsFree(); listening != nil && listening.cancelsEcho != command.CancelEcho {
			listening.stop()
			listening.cancelsEcho = command.CancelEcho
			e.listen(ctx, listening)
		}
	case "stop":
		// A hold may have ended by itself, and what it interrupted is to go on.
		if e.session != nil && (command.Mode == "" || command.Mode == e.session.mode) {
			e.stopSoon(ctx, e.session)
		}
	case "discard":
		if e.session != nil && e.session.mode == Hold {
			e.discard(ctx)
		}
	case "cancel":
		// First, or ending could still hand over a text.
		e.cancelJobs()
		for e.session != nil {
			e.drop(e.session.said)
			e.end()
		}
		e.jobsCtx, e.cancelJobs = context.WithCancel(ctx)
	}
}

// find returns the recording that fits: the one in progress, or the one that it
// interrupts. It returns nil if neither does.
func (e *Engine) find(fits func(*session) bool) *session {
	for _, each := range []*session{e.session, e.interrupted} {
		if each != nil && fits(each) {
			return each
		}
	}
	return nil
}

// handsFree returns the recording in hands-free mode, if there is one.
func (e *Engine) handsFree() *session {
	return e.find(func(each *session) bool { return each.mode == HandsFree })
}

// discard drops a hold that was none: the key was only typed. What it interrupted
// hears what it has missed.
func (e *Engine) discard(ctx context.Context) {
	said := e.session.said
	var missed []audio.Piece
	if e.interrupted != nil {
		missed = e.interrupted.missed
	}
	e.end()
	e.drop(said)
	for _, piece := range missed {
		e.hear(ctx, e.session, piece)
	}
}

// start begins a recording.
func (e *Engine) start(ctx context.Context, command Command) {
	current := &session{mode: command.Mode, style: command.Style}
	if command.Mode == Edit {
		current.style = wording.AsSaid
		current.original = newOriginal()
		e.server.PrepareEdit()
	} else {
		e.server.Prepare(command.Style)
	}
	if command.Mode.hasTurns() {
		current.turns = turn.NewSegmenter(turn.DefaultTiming)
	} else {
		current.said = e.open(current)
	}
	if command.Mode == HandsFree {
		current.setPace(command.Pace)
	}
	current.cancelsEcho = command.CancelEcho && command.Mode != Edit
	e.session = current
	e.listen(ctx, current)
}

// listen opens the microphone.
func (e *Engine) listen(ctx context.Context, current *session) {
	recording, stop := context.WithCancel(ctx)
	current.stop = stop
	recorder := e.recorder
	if current.cancelsEcho {
		recorder = e.echoless
	}
	go func() {
		err := recorder.Record(recording, func(piece audio.Piece) {
			kept := piece.Clone()
			e.send(recording, func() { e.hear(ctx, current, kept) })
		})
		if err != nil {
			e.send(ctx, func() { e.microphoneFailed(current, err) })
		}
	}()
}

// send runs handle on the engine's goroutine, unless ctx is done first.
func (e *Engine) send(ctx context.Context, handle func()) {
	select {
	case e.inbox <- handle:
	case <-ctx.Done():
	}
}

// hear takes in one piece of audio.
func (e *Engine) hear(ctx context.Context, from *session, piece audio.Piece) {
	if from == e.interrupted && len(from.missed) < missable {
		from.missed = append(from.missed, piece)
	}
	if from != e.session {
		return
	}
	if from.mode.hasTurns() {
		e.hearTurn(ctx, from, piece)
	} else {
		from.pcm = append(from.pcm, piece.Sound...)
		from.talking = true
		if from.ending.Feed(piece.Voice) || audio.Duration(from.pcm) >= longestHold {
			e.finishHold(from)
			return
		}
	}
	e.updateDraft(ctx, from)
	from.pieces++
	if from.pieces%levelEvery == 0 {
		e.emitter.Emit(Event{Event: "level", Level: audio.Loudness(piece.Voice), Talking: from.talking})
	}
}

// hearTurn takes in one piece of audio in a mode that has turns.
func (e *Engine) hearTurn(ctx context.Context, from *session, piece audio.Piece) {
	switch from.turns.Feed(piece) {
	case turn.Started:
		from.unsure = from.sent != nil
		if from.unsure {
			from.said = e.openUnheard(from)
		} else {
			from.said = e.open(from)
		}
		from.talking = true
		from.turnID++
		if from.ready != nil {
			e.limitDoubt(ctx, from)
		}
	case turn.Paused:
		if !from.unsure {
			e.judge(ctx, from)
		}
	case turn.Ended:
		e.finishTurn(from)
	case turn.Nothing:
	}
}

// weigh decides whether a sound is someone who goes on talking, now that the
// server has read some of it. Until then the last text is still worked on.
//
//	sound ─► words? ─ yes ─► goOn: both become one text
//	                └ none, and quiet again ─► ignore: it was a cup
func (e *Engine) weigh(from *session, read *draft.Request) {
	quiet := from.turns.Quiet()
	switch {
	case from.said.draft.Text() != "":
		e.goOn(from)
	case quiet >= noiseQuiet && read.Covers(len(from.turns.Turn())-audio.Bytes(quiet)):
		e.ignore(from)
	}
}

// goOn takes a sound for talking.
func (e *Engine) goOn(from *session) {
	from.unsure = false
	if !e.takeBack(from) {
		e.reveal(from.said)
	}
	e.handOver(from)
}

// ignore drops a sound that was no talking.
func (e *Engine) ignore(from *session) {
	from.unsure = false
	from.talking = false
	from.turns.Finish()
	e.drop(from.said)
	from.said = nil
	e.release(from)
}

// release hands over a text that was held back, unless it still has to wait.
func (e *Engine) release(from *session) {
	if from.ready != nil && !from.unsure && time.Until(from.sent.due) <= 0 {
		e.handOver(from)
	}
}

// handOver lets go of a text that was held back, if there is one.
func (e *Engine) handOver(from *session) {
	if ready := from.ready; ready != nil {
		from.ready = nil
		ready()
	}
}

// takeBack makes the last turn part of the one in progress, if its text has not
// arrived yet: they only paused, and went on with what they were saying. It
// reports whether it did.
//
//	"with the flooring" ─ pause ─► sent ─┐ dropped
//	                    "and maybe the roof" ─► both, as one text
func (e *Engine) takeBack(from *session) bool {
	sent := from.sent
	from.sent = nil
	if sent == nil || sent.ctx.Err() != nil || audio.Duration(sent.pcm) > joinable {
		return false
	}
	sent.drop()
	from.turns.Continue(sent.pcm)
	e.drop(from.said)
	from.said, sent.said = sent.said, nil
	from.said.final = false
	e.showDraft(from.said)
	return true
}

// judge asks the server whether the pause is the end of the turn. If the server
// cannot tell, a longer silence ends it.
func (e *Engine) judge(ctx context.Context, from *session) {
	said := from.turns.Turn()
	if extra := len(said) - audio.Bytes(judged); extra > 0 {
		said = said[extra:]
	}
	said = append([]byte(nil), said...)
	id := from.turnID
	paused := from.turns.Quiet()
	go func() {
		asking, cancel := context.WithTimeout(ctx, judgeTimeout)
		defer cancel()
		ended, err := e.server.TurnEnded(asking, said)
		if err != nil || !ended {
			return
		}
		e.send(ctx, func() {
			// They may have gone on talking while the server was listening.
			isOpen := from == e.session || from == e.interrupted
			if isOpen && from.turnID == id && from.talking && from.turns.Quiet() >= paused {
				e.finishTurn(from)
			}
		})
	}()
}

// finishTurn sends what was said in a turn, and listens for the next one.
func (e *Engine) finishTurn(from *session) {
	if from.unsure {
		// Nobody could tell. Taking a noise for talking only costs time.
		e.goOn(from)
	}
	from.talking = false
	sent := &job{style: from.style, submit: from.mode == HandsFree, said: from.said, original: from.original}
	if from.mode == HandsFree {
		sent.due = time.Now().Add(from.patience() - from.turns.Quiet())
	}
	sent.pcm = from.turns.Finish()
	from.said = nil
	if e.submit(sent) {
		from.sent = sent
	}
}

// stopSoon ends a recording; in hold mode, once the last word is over.
func (e *Engine) stopSoon(ctx context.Context, from *session) {
	if from.mode.hasTurns() {
		if from.talking {
			e.finishTurn(from)
		}
		e.end()
		return
	}
	if from.stopping {
		return
	}
	from.stopping = true
	from.ending.KeyUp()
	from.said.final = true
	e.showDraft(from.said)
	// For when the microphone stops sending.
	time.AfterFunc(turn.LongestEnding, func() {
		e.send(ctx, func() {
			if from == e.session {
				e.finishHold(from)
			}
		})
	})
}

// finishHold sends what was said while the key was held, if anything was.
func (e *Engine) finishHold(from *session) {
	e.end()
	if !from.ending.HeardVoice() {
		e.drop(from.said)
		return
	}
	e.submit(&job{pcm: from.pcm, style: from.style, said: from.said})
}

// end closes the microphone and drops the recording. What it interrupted goes on.
func (e *Engine) end() {
	ended := e.session
	if ended == nil {
		return
	}
	ended.stop()
	e.session, e.interrupted = e.interrupted, nil
	if e.session != nil {
		e.session.missed = nil
	}
	e.handOver(ended)
}

// microphoneFailed ends the recording, keeping what was heard so far.
func (e *Engine) microphoneFailed(from *session, err error) {
	if from != e.session && from != e.interrupted {
		return
	}
	e.emitter.Emit(Event{Event: "error", Message: err.Error()})
	if from == e.interrupted {
		e.interrupted = nil
		e.drop(from.said)
		e.handOver(from)
		return
	}
	if from.mode.hasTurns() {
		if from.talking {
			e.finishTurn(from)
		}
		e.end()
		return
	}
	e.finishHold(from)
}

// submit queues a recording for the server, and reports whether it did.
func (e *Engine) submit(next *job) bool {
	if audio.Duration(next.pcm) < shortest {
		e.drop(next.said)
		return false
	}
	next.ctx, next.drop = context.WithCancel(e.jobsCtx)
	select {
	case e.jobs <- next:
		e.pending++
		next.said.final = true
		e.showDraft(next.said)
		if next.style != wording.AsSaid || next.original != nil {
			// Rewriting takes a while: show all of the words meanwhile.
			e.ask(next.ctx, next.said, next.said.draft.Last(next.pcm))
		}
		return true
	default:
		next.drop()
		e.drop(next.said)
		e.emitter.Emit(Event{Event: "error", Message: "the server cannot keep up, so the last thing you said was dropped"})
		return false
	}
}

// work has the server turn recordings into text, one at a time so that the
// texts come back in the order they were said.
func (e *Engine) work(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case next := <-e.jobs:
			text, err := "", next.ctx.Err()
			if err == nil {
				text, err = e.carry(next)
			}
			e.send(ctx, func() {
				if !e.holdBack(ctx, next, text, err) {
					e.finished(next, text, err)
				}
			})
		}
	}
}

// carry has the server do one job, and returns the text that comes of it: what
// was said, or the text that was to be changed that way.
func (e *Engine) carry(next *job) (string, error) {
	said, err := e.server.Dictate(next.ctx, next.pcm, next.style)
	if err != nil || said == "" || next.original == nil {
		return said, err
	}
	text, err := next.original.wait(next.ctx)
	if err != nil {
		return "", err
	}
	return e.server.Edit(next.ctx, text, said)
}

// holdBack keeps a text while more may still become a part of it, and reports
// whether it does. Nobody goes on after "stop", and that is always urgent.
//
//	text ─► quiet for long enough? ─ yes ─► a sound that may be talking? ─ no ─► gone
//	        └ no: until due                 └ yes: until weighed, or longestDoubt
func (e *Engine) holdBack(ctx context.Context, done *job, text string, err error) bool {
	from := e.find(func(each *session) bool { return each.sent == done })
	if from == nil || err != nil {
		return false
	}
	wait := time.Until(done.due)
	isUrgent := done.original == nil && done.style == wording.AsSaid && spoken.IsStop(text)
	if !from.unsure && wait <= 0 || isUrgent {
		return false
	}
	from.ready = func() { e.finished(done, text, nil) }
	if from.unsure {
		e.limitDoubt(ctx, from)
	}
	if wait > 0 {
		time.AfterFunc(wait, func() {
			e.send(ctx, func() {
				if from.sent == done {
					e.release(from)
				}
			})
		})
	}
	return true
}

// limitDoubt hands over the text that is held back if nobody can tell for long
// whether the sound in progress is talking.
func (e *Engine) limitDoubt(ctx context.Context, from *session) {
	id := from.turnID
	time.AfterFunc(longestDoubt, func() {
		e.send(ctx, func() {
			if from.unsure && from.turnID == id && from.ready != nil {
				from.unsure = false
				e.handOver(from)
			}
		})
	})
}

// finished hands over the text of one recording.
func (e *Engine) finished(done *job, text string, err error) {
	defer done.drop()
	e.pending--
	if from := e.find(func(each *session) bool { return each.sent == done }); from != nil {
		from.sent = nil
	}
	switch {
	case done.ctx.Err() != nil:
	case err != nil:
		e.emitter.Emit(Event{Event: "error", Message: err.Error()})
		e.endEdit(done)
	case text != "" && done.original != nil:
		done.said.gone = true
		e.emitter.Emit(Event{Event: "edited", ID: done.said.id, Text: text})
		e.endEdit(done)
	case text != "":
		done.said.gone = true
		e.emitter.Emit(Event{Event: "text", ID: done.said.id, Text: text, Submit: done.submit})
	}
	e.drop(done.said)
}

// endEdit ends the recording that a job came from, if it was only for that one.
func (e *Engine) endEdit(done *job) {
	from := e.session
	if from == nil || from.original == nil || from.original != done.original {
		return
	}
	e.end()
	e.drop(from.said)
}

// show reports the state if it changed.
func (e *Engine) show() {
	state := Idle
	switch {
	case e.session != nil && !e.session.stopping:
		state = Listening
	case e.session != nil || e.pending > 0:
		state = Working
	}
	if state != e.state {
		e.state = state
		e.emitter.Emit(Event{Event: "state", State: state})
	}
}
