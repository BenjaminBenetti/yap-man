package agent

import (
	"context"
	"encoding/json"
	"errors"
	"io"

	"github.com/BenjaminBenetti/yap-man/internal/spoken"
)

// desktopRequests are the titles of the requests that our tools make for the
// desktop, and the events that they become. See internal/pi/extension.
var desktopRequests = map[string]string{
	"yap-man:computer": "act",
	"yap-man:present":  "present",
	"yap-man:annotate": "annotate",
}

// The titles of the requests of our tools that are not for the desktop.
const (
	// newConversation starts over.
	newConversation = "yap-man:new-conversation"
	// sendMessage tells the other agent something.
	sendMessage = "yap-man:message"
)

// handedOver is what the hands hear after a message to the thinker. Quick models tend
// to do the work themselves too otherwise.
const handedOver = "Sent. The thinker does it now, and what comes of it is sent to you later. " +
	"Do none of it yourself. Tell the person in a few words that it is on its way, and stop."

// Agent connects the desktop to two agents, and those to each other. All its state
// belongs to the goroutine in Run.
type Agent struct {
	// hands talks to the user and uses the desktop, and thinker does the work that
	// takes longer.
	hands, thinker *member
	emitter        *Emitter

	// words are what the user said since the last message to the thinker, and
	// pictures are what the hands saw last.
	words    []string
	pictures []*picture
	// wasStopped is set when the thinker did not get to finish, until the hands know.
	wasStopped bool
	// opening is set once the hands have asked for a new conversation, which starts
	// when they are done with this one. It is the first thing to say there, if any.
	opening *string
}

// New returns an Agent. Hands is the Pi that uses the desktop, and thinker the one
// that works with files and commands.
func New(hands, thinker Harness, emitter *Emitter) *Agent {
	a := &Agent{emitter: emitter}
	refuse := func(reason string) { emitter.Emit(Event{Event: "error", Message: reason}) }
	a.hands = newMember(hands, listener{
		onState:  func(state Event) { a.report("state", state) },
		onSay:    func(text string) { emitter.Emit(Event{Event: "say", Text: text}) },
		onRefuse: refuse,
		onSettle: a.handsSettled,
	})
	a.thinker = newMember(thinker, listener{
		onState: func(state Event) { a.report("thinker", state) },
		// The user hears from the hands about it.
		onSay:    func(string) {},
		onRefuse: refuse,
		onSettle: a.thinkerSettled,
	})
	return a
}

// news is something that one of the agents reported.
type news struct {
	from  *member
	event event
}

// Run passes everything on until commands is closed or ctx is done. It returns an
// error if one of the agents ends before that.
func (a *Agent) Run(ctx context.Context, commands <-chan Command) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	reports := make(chan news)
	failed := make(chan error, 2)
	for _, member := range []*member{a.hands, a.thinker} {
		go func() { failed <- receive(ctx, member, reports) }()
	}
	for {
		var err error
		select {
		case <-ctx.Done():
			return nil
		case command, ok := <-commands:
			if !ok {
				return nil
			}
			err = a.carryOut(command)
		case news := <-reports:
			err = a.handle(news.from, news.event)
		case err = <-failed:
			if errors.Is(err, io.EOF) {
				err = errors.New("Pi ended by itself") //nolint:staticcheck // it is a name
			}
		}
		if err != nil {
			return err
		}
	}
}

// receive passes on the events of one of the agents until it ends.
func receive(ctx context.Context, from *member, reports chan<- news) error {
	for {
		next := news{from: from}
		if err := from.harness.Receive(&next.event); err != nil {
			return err
		}
		select {
		case reports <- next:
		case <-ctx.Done():
			return nil
		}
	}
}

// report tells the desktop what one of the agents does.
func (a *Agent) report(name string, state Event) {
	state.Event = name
	a.emitter.Emit(state)
}

// ===========================================
// From the desktop
// ===========================================

// carryOut runs one command of the desktop.
func (a *Agent) carryOut(command Command) error {
	switch command.Command {
	case "prompt":
		if spoken.IsStop(command.Text) {
			dropPictures(command.Screens.Pictures)
			return a.stop()
		}
		return a.hear(command)
	case "stop":
		return a.stop()
	case "new":
		return errors.Join(a.stop(), a.startOver(""))
	case "done":
		return a.done(command.ID, command.Result)
	}
	return nil
}

// hear passes on what the user said, after what they chose since the last time.
func (a *Agent) hear(command Command) error {
	if err := errors.Join(a.hands.choose(command.Choices), a.thinker.choose(command.Thinker)); err != nil {
		return err
	}
	a.words = append(a.words, command.Text)
	a.words = a.words[max(len(a.words)-mostWords, 0):]
	parts := []string{command.Text, section("status", a.status())}
	// Without the pictures it can still look for itself.
	pictures, err := takePictures(command.Screens.Pictures)
	if err == nil && len(pictures) > 0 {
		a.pictures = pictures
		parts = append(parts, section("screens", command.Screens.Text))
	}
	return a.hands.prompt(join(parts...), pictures)
}

// status says what the thinker is doing, for the hands. It is empty if there is
// nothing to say.
func (a *Agent) status() string {
	defer func() { a.wasStopped = false }()
	switch {
	case a.thinker.isBusy() && a.thinker.state.Label != "":
		return "The thinker is still working. Right now: " + a.thinker.state.Label
	case a.thinker.isBusy():
		return "The thinker is still working. Right now it is thinking."
	case a.wasStopped:
		return "The thinker was stopped before it was done."
	}
	return ""
}

// stop has both drop everything, also what was said but not yet looked at.
func (a *Agent) stop() error {
	a.opening = nil
	return errors.Join(a.hands.stop(), a.stopThinker())
}

// stopThinker has the thinker drop everything.
func (a *Agent) stopThinker() error {
	a.wasStopped = a.wasStopped || a.thinker.isBusy()
	return a.thinker.stop()
}

// startOver has both begin a new conversation, with opening as the first thing that
// the user said in it, if there is one.
func (a *Agent) startOver(opening string) error {
	a.opening, a.words, a.pictures, a.wasStopped = nil, nil, nil, false
	if opening != "" {
		a.words = []string{opening}
	}
	return errors.Join(a.hands.startOver(opening), a.thinker.startOver(""))
}

// reply is what a tool gets back for its request.
type reply struct {
	Text  string   `json:"text,omitempty"`
	Error string   `json:"error,omitempty"`
	Image *picture `json:"image,omitempty"`
}

// done tells a tool of the hands what came of its request.
func (a *Agent) done(id string, result Result) error {
	reply := reply{Text: result.Text, Error: result.Error}
	if result.Screenshot != "" {
		image, err := takePicture(result.Screenshot)
		if err != nil {
			reply.Error = "the screenshot could not be read: " + err.Error()
		} else {
			a.pictures = []*picture{image}
		}
		reply.Image = image
	}
	return a.hands.reply(id, reply)
}

// ===========================================
// From the agents
// ===========================================

// handle acts on one event of one of the agents.
func (a *Agent) handle(from *member, event event) error {
	if event.Type == "extension_ui_request" {
		return a.requested(from, event)
	}
	err := from.follow(event)
	if from == a.hands && event.Command == "new_session" && event.Success {
		a.emitter.Emit(Event{Event: "say", Text: "New conversation"})
	}
	return err
}

// requested passes on a request of one of our tools. Pi waits for an answer to
// each request to the user, so all others are turned down.
func (a *Agent) requested(from *member, event event) error {
	if name, ok := desktopRequests[event.Title]; ok && event.Method == "input" {
		a.emitter.Emit(Event{Event: name, ID: event.ID, Request: json.RawMessage(event.Placeholder)})
		return nil
	}
	if event.Title == newConversation && event.Method == "input" {
		return a.prepareToStartOver(event)
	}
	if event.Title == sendMessage && event.Method == "input" {
		return a.passOn(from, event)
	}
	switch event.Method {
	case "select", "confirm", "input", "editor":
		return from.decline(event.ID)
	}
	return nil
}

// prepareToStartOver notes that the hands want a new conversation, as the user
// asked. They have to be done with this one first.
func (a *Agent) prepareToStartOver(event event) error {
	var given struct {
		Request string `json:"request"`
	}
	if err := json.Unmarshal([]byte(event.Placeholder), &given); err != nil {
		return err
	}
	a.opening = &given.Request
	return a.hands.reply(event.ID, reply{Text: "The new conversation starts now."})
}

// handsSettled shows why the hands broke off, if they did, and starts the new
// conversation that they asked for.
func (a *Agent) handsSettled(_, failure string) error {
	if failure != "" {
		a.emitter.Emit(Event{Event: "error", Message: failure})
	}
	if a.opening == nil {
		return nil
	}
	return errors.Join(a.stopThinker(), a.startOver(*a.opening))
}

// thinkerSettled passes on what came of the thinker's work.
func (a *Agent) thinkerSettled(answer, failure string) error {
	if failure != "" {
		answer = "It broke off because of an error: " + failure
	}
	if answer == "" {
		return nil
	}
	return a.hands.prompt(forHands(answer, nil), nil)
}

// passOn gives the other agent a message, and does not wait for what comes of it.
func (a *Agent) passOn(from *member, event event) error {
	var given message
	if err := json.Unmarshal([]byte(event.Placeholder), &given); err != nil {
		return err
	}
	files, err := given.findFiles()
	if err != nil {
		return from.reply(event.ID, reply{Error: err.Error()})
	}
	if from == a.thinker {
		// The hands cannot open files, but they can see pictures.
		err = a.hands.prompt(forHands(given.Text, files), readPictures(files))
		return errors.Join(err, from.reply(event.ID, reply{Text: "Sent."}))
	}
	return errors.Join(a.tellThinker(given, files), from.reply(event.ID, reply{Text: handedOver}))
}

// tellThinker gives the thinker a message of the hands.
func (a *Agent) tellThinker(given message, files []string) error {
	var pictures []*picture
	if given.Screen {
		pictures = a.pictures
	}
	words := a.words
	a.words, a.wasStopped = nil, false
	return a.thinker.prompt(forThinker(given.Text, words, files), pictures)
}
