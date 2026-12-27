// Package serverconfig reads the server's settings from the environment.
package serverconfig

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// API is where one of the models is served and how to ask for it.
type API struct {
	URL     string
	Key     string
	Model   string
	Timeout time.Duration
}

// Config is everything the server can be configured with.
type Config struct {
	// Listen is the address to serve on.
	Listen string
	// Key is what the desktop app has to send.
	Key string
	// TrustedProxies are the reverse proxies whose X-Forwarded-For is believed.
	TrustedProxies []netip.Prefix
	// WrongKeys is how many different wrong keys an address may try in ten
	// minutes, and Ban is how long it is shut out after that.
	WrongKeys int
	Ban       time.Duration
	// MaxAudioBytes is the largest recording accepted.
	MaxAudioBytes int64
	// Speech is the transcription API.
	Speech API
	// Language is the language spoken, such as "en".
	Language string
	// Cleanup is the chat API that tidies text. An empty URL turns tidying off.
	Cleanup API
	// Reasoning is the reasoning effort asked of the cleanup model; empty sends none.
	Reasoning string
}

// Load reads the YAP_* variables through lookup, which is os.LookupEnv outside
// of tests. Every problem found is in the returned error.
func Load(lookup func(string) (string, bool)) (Config, error) {
	r := reader{lookup: lookup}
	config := Config{
		Listen:         r.text("YAP_LISTEN", ":8091"),
		Key:            r.required("YAP_KEY"),
		TrustedProxies: r.networks("YAP_TRUSTED_PROXIES"),
		WrongKeys:      r.count("YAP_WRONG_KEYS", 10),
		Ban:            r.duration("YAP_BAN", 15*time.Minute),
		MaxAudioBytes:  r.megabytes("YAP_MAX_AUDIO_MB", 100),
		Speech: API{
			URL:     r.address("YAP_SPEECH_URL", true),
			Key:     r.text("YAP_SPEECH_KEY", ""),
			Model:   r.text("YAP_SPEECH_MODEL", "whisper-1"),
			Timeout: r.duration("YAP_SPEECH_TIMEOUT", 2*time.Minute),
		},
		Language: r.text("YAP_LANGUAGE", "en"),
		Cleanup: API{
			URL:     r.address("YAP_CLEANUP_URL", false),
			Key:     r.text("YAP_CLEANUP_KEY", ""),
			Model:   r.text("YAP_CLEANUP_MODEL", "default"),
			Timeout: r.duration("YAP_CLEANUP_TIMEOUT", time.Minute),
		},
		Reasoning: r.text("YAP_CLEANUP_REASONING", "none"),
	}
	return config, errors.Join(r.problems...)
}

// reader looks up variables and collects what is wrong with them.
type reader struct {
	lookup   func(string) (string, bool)
	problems []error
}

// text returns a variable, or fallback if it is not set. Set but empty counts as set.
func (r *reader) text(name, fallback string) string {
	if value, ok := r.lookup(name); ok {
		return value
	}
	return fallback
}

// required returns a variable that has to be there.
func (r *reader) required(name string) string {
	value := r.text(name, "")
	if value == "" {
		r.problems = append(r.problems, fmt.Errorf("%s is not set", name))
	}
	return value
}

// address returns a variable that holds an http or https URL.
func (r *reader) address(name string, needed bool) string {
	value := r.text(name, "")
	if value == "" && !needed {
		return ""
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		r.problems = append(r.problems, fmt.Errorf("%s has to be a URL such as http://ai-machine:8080/v1", name))
	}
	return value
}

// networks returns a variable that lists addresses and networks, separated by commas.
func (r *reader) networks(name string) []netip.Prefix {
	var networks []netip.Prefix
	for item := range strings.SplitSeq(r.text(name, ""), ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		network, err := netip.ParsePrefix(item)
		if address, addressErr := netip.ParseAddr(item); addressErr == nil {
			network, err = netip.PrefixFrom(address, address.BitLen()), nil
		}
		if err != nil {
			r.problems = append(r.problems, fmt.Errorf("%s has to list addresses such as 10.42.0.0/16, 127.0.0.1", name))
			return nil
		}
		networks = append(networks, network)
	}
	return networks
}

// count returns a variable that holds a number of things, at least one.
func (r *reader) count(name string, fallback int) int {
	count, err := strconv.Atoi(r.text(name, strconv.Itoa(fallback)))
	if err != nil || count <= 0 {
		r.problems = append(r.problems, fmt.Errorf("%s has to be a number from 1", name))
	}
	return count
}

// megabytes returns a variable that holds a size in MB, as bytes.
func (r *reader) megabytes(name string, fallback int64) int64 {
	size, err := strconv.ParseInt(r.text(name, strconv.FormatInt(fallback, 10)), 10, 32)
	if err != nil || size <= 0 {
		r.problems = append(r.problems, fmt.Errorf("%s has to be a number of megabytes", name))
	}
	return size << 20
}

// duration returns a variable that holds a time such as 90s.
func (r *reader) duration(name string, fallback time.Duration) time.Duration {
	value, err := time.ParseDuration(r.text(name, fallback.String()))
	if err != nil || value <= 0 {
		r.problems = append(r.problems, fmt.Errorf("%s has to be a time such as 90s", name))
	}
	return value
}
