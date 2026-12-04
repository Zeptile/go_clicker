// Package keys parses key spam specifications and maps key names to
// platform key codes.
package keys

import (
	"fmt"
	"strconv"
	"strings"
)

// Spec describes a single key to spam and how often.
// If MaxMs > MinMs, the interval is random in [MinMs, MaxMs); otherwise it is
// fixed at MinMs.
type Spec struct {
	Key   string
	MinMs int64
	MaxMs int64
}

// Random reports whether the spec uses a random interval.
func (s Spec) Random() bool {
	return s.MaxMs > s.MinMs
}

func (s Spec) String() string {
	if s.Random() {
		return fmt.Sprintf("%s every %d-%dms", s.Key, s.MinMs, s.MaxMs)
	}
	return fmt.Sprintf("%s every %dms", s.Key, s.MinMs)
}

// ParseSpec parses "KEY:INTERVAL" or "KEY:MIN-MAX" (milliseconds),
// e.g. "e:500" or "i:200-350".
func ParseSpec(s string) (Spec, error) {
	idx := strings.LastIndex(s, ":")
	if idx <= 0 || idx == len(s)-1 {
		return Spec{}, fmt.Errorf("invalid key spec %q: expected KEY:INTERVAL or KEY:MIN-MAX", s)
	}

	key := strings.ToLower(strings.TrimSpace(s[:idx]))
	if _, ok := LinuxKeyCodes[key]; !ok {
		return Spec{}, fmt.Errorf("unknown key %q", key)
	}

	interval := strings.TrimSpace(s[idx+1:])
	var minMs, maxMs int64
	var err error
	if lo, hi, ok := strings.Cut(interval, "-"); ok {
		if minMs, err = strconv.ParseInt(lo, 10, 64); err != nil {
			return Spec{}, fmt.Errorf("invalid min interval in %q: %w", s, err)
		}
		if maxMs, err = strconv.ParseInt(hi, 10, 64); err != nil {
			return Spec{}, fmt.Errorf("invalid max interval in %q: %w", s, err)
		}
		if maxMs <= minMs {
			return Spec{}, fmt.Errorf("invalid interval in %q: max must be greater than min", s)
		}
	} else {
		if minMs, err = strconv.ParseInt(interval, 10, 64); err != nil {
			return Spec{}, fmt.Errorf("invalid interval in %q: %w", s, err)
		}
		maxMs = minMs
	}

	if minMs <= 0 {
		return Spec{}, fmt.Errorf("invalid interval in %q: must be > 0", s)
	}

	return Spec{Key: key, MinMs: minMs, MaxMs: maxMs}, nil
}

// LinuxKeyCodes maps key names (robotgo naming) to Linux evdev key codes
// (linux/input-event-codes.h), used by ydotool on Wayland.
var LinuxKeyCodes = map[string]int{
	"esc": 1, "escape": 1,
	"1": 2, "2": 3, "3": 4, "4": 5, "5": 6, "6": 7, "7": 8, "8": 9, "9": 10, "0": 11,
	"-": 12, "=": 13,
	"backspace": 14, "tab": 15,
	"q": 16, "w": 17, "e": 18, "r": 19, "t": 20, "y": 21, "u": 22, "i": 23, "o": 24, "p": 25,
	"[": 26, "]": 27,
	"enter": 28,
	"ctrl":  29, "lctrl": 29,
	"a": 30, "s": 31, "d": 32, "f": 33, "g": 34, "h": 35, "j": 36, "k": 37, "l": 38,
	";": 39, "'": 40, "`": 41,
	"shift": 42, "lshift": 42,
	"\\": 43,
	"z":  44, "x": 45, "c": 46, "v": 47, "b": 48, "n": 49, "m": 50,
	",": 51, ".": 52, "/": 53,
	"rshift": 54,
	"alt":    56, "lalt": 56,
	"space":    57,
	"capslock": 58,
	"f1":       59, "f2": 60, "f3": 61, "f4": 62, "f5": 63, "f6": 64, "f7": 65, "f8": 66, "f9": 67, "f10": 68,
	"f11": 87, "f12": 88,
	"rctrl": 97, "ralt": 100,
	"home": 102, "up": 103, "pageup": 104, "left": 105, "right": 106,
	"end": 107, "down": 108, "pagedown": 109, "insert": 110, "delete": 111,
}
