package kiosk

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// store is what the kiosk keeps across starts: the PIN set in the settings
// and the failed attempts to enter it, which a restart must not reset, or
// pulling the plug would be a way around the lockout.
type store struct {
	path string

	mu   sync.Mutex
	data storeData
}

type storeData struct {
	PIN      *pinHash  `json:"pin,omitempty"`
	Failed   int       `json:"failed,omitempty"`
	Until    time.Time `json:"until,omitzero"`
	Protects Area      `json:"protects,omitempty"`
	// Appearance is "auto", "light" or "dark".
	Appearance string `json:"appearance,omitempty"`
	// Glass is the tint of glass in percent, 0 for the default, and Solid
	// whether transparency is reduced.
	Glass int  `json:"glass,omitempty"`
	Solid bool `json:"reduceTransparency,omitempty"`
	// Scale is the density the settings chose for the screen, 0 for the
	// one that suits the panel; see densityFor.
	Scale float64 `json:"scale,omitempty"`
	// Language is the language of the device as the setup or the settings
	// chose it, a BCP 47 tag, empty before either did.
	Language string `json:"language,omitempty"`
	// SetUp is set once the setup of the device is done.
	SetUp bool `json:"setUp,omitempty"`
}

// glassPref is how glass looks: tint from 0, clear, to 1, tinted, and
// solid if transparency is reduced.
type glassPref struct {
	tint  float32
	solid bool
}

// defaultGlass is the tint of glass unless the settings chose another.
const defaultGlass = 0.3

// pinHash is a PIN as PBKDF2 with SHA-256 keeps it.
type pinHash struct {
	Salt   []byte `json:"salt"`
	Hash   []byte `json:"hash"`
	Rounds int    `json:"rounds"`
	Digits int    `json:"digits"`
}

// pinRounds is the cost of a PIN hash: a few milliseconds on a Raspberry
// Pi, which is nothing for one attempt and a lot for ten thousand.
const pinRounds = 200_000

func openStore(path string) *store {
	s := &store{path: path}
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, &s.data)
	}
	return s
}

// save writes the store through a temporary file.
func (s *store) save() error {
	b, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// The reasons a PIN is not taken.
var (
	errPINLength   = errors.New("kiosk: a passcode has 4 or 6 digits")
	errPINDigits   = errors.New("kiosk: a passcode has only digits")
	errPINRepeated = errors.New("kiosk: a passcode of one digit repeated is too easy to guess")
)

// checkPIN reports whether pin is a PIN: 4 or 6 digits, not all the same.
func checkPIN(pin string) error {
	if len(pin) != 4 && len(pin) != 6 {
		return errPINLength
	}
	if strings.Trim(pin, "0123456789") != "" {
		return errPINDigits
	}
	if strings.Count(pin, pin[:1]) == len(pin) {
		return errPINRepeated
	}
	return nil
}

func hashPIN(pin string, salt []byte, rounds int) []byte {
	h, _ := pbkdf2.Key(sha256.New, pin, salt, rounds, 32)
	return h
}

// setPIN sets the PIN of the settings, or removes it for an empty pin.
func (s *store) setPIN(pin string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if pin == "" {
		s.data.PIN = nil
		return s.save()
	}
	if err := checkPIN(pin); err != nil {
		return err
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	s.data.PIN = &pinHash{Salt: salt, Hash: hashPIN(pin, salt, pinRounds), Rounds: pinRounds, Digits: len(pin)}
	s.data.Failed, s.data.Until = 0, time.Time{}
	return s.save()
}

// lockout is how long the PIN cannot be entered after a number of failed
// attempts, after the table iOS has for its passcode.
func lockout(failed int) time.Duration {
	switch {
	case failed < 4:
		return 0
	case failed == 4:
		return time.Minute
	case failed == 5:
		return 5 * time.Minute
	case failed == 6:
		return 15 * time.Minute
	case failed == 7:
		return time.Hour
	case failed == 8:
		return 3 * time.Hour
	}
	return 8 * time.Hour
}

// verdict is what entering a PIN came to.
type verdict struct {
	ok bool
	// wait is how long until the next attempt, after too many wrong ones.
	wait   time.Duration
	failed int
}

// tryPIN checks pin against the PIN of the program, if it has one, or the
// one set in the settings, and counts a failure.
func (s *store) tryPIN(pin, fixed string, now time.Time) verdict {
	s.mu.Lock()
	defer s.mu.Unlock()
	if now.Before(s.data.Until) {
		return verdict{wait: s.data.Until.Sub(now), failed: s.data.Failed}
	}
	ok := false
	switch {
	case fixed != "":
		ok = subtle.ConstantTimeCompare([]byte(pin), []byte(fixed)) == 1
	case s.data.PIN != nil:
		p := s.data.PIN
		ok = subtle.ConstantTimeCompare(hashPIN(pin, p.Salt, p.Rounds), p.Hash) == 1
	default:
		ok = true
	}
	if ok {
		s.data.Failed, s.data.Until = 0, time.Time{}
		s.save()
		return verdict{ok: true}
	}
	s.data.Failed++
	wait := lockout(s.data.Failed)
	s.data.Until = now.Add(wait)
	s.save()
	return verdict{wait: wait, failed: s.data.Failed}
}

// digits is the length of the PIN in force, or 0 without one.
func (s *store) digits(fixed string) int {
	if fixed != "" {
		return len(fixed)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data.PIN != nil {
		return s.data.PIN.Digits
	}
	return 0
}

// protects is what the PIN set in the settings protects.
func (s *store) protects() Area {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data.Protects == 0 {
		return AreaSettings
	}
	return s.data.Protects
}

func (s *store) setProtects(a Area) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Protects = a
	return s.save()
}

// waiting is how long until the next attempt.
func (s *store) waiting(now time.Time) time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	if now.Before(s.data.Until) {
		return s.data.Until.Sub(now)
	}
	return 0
}

// appearance is the appearance the settings chose: "auto", "dark", or
// "light" for anything else.
func (s *store) appearance() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch s.data.Appearance {
	case "auto", "dark":
		return s.data.Appearance
	}
	return "light"
}

// glass is how glass looks, as the settings chose it.
func (s *store) glass() glassPref {
	s.mu.Lock()
	defer s.mu.Unlock()
	g := glassPref{tint: defaultGlass, solid: s.data.Solid}
	if s.data.Glass > 0 {
		g.tint = float32(min(s.data.Glass, 100)) / 100
	}
	return g
}

func (s *store) setGlass(g glassPref) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Glass = max(1, min(int(g.tint*100+0.5), 100))
	s.data.Solid = g.solid
	return s.save()
}

// scale is the density the settings chose, 0 for the panel's own.
func (s *store) scale() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data.Scale
}

func (s *store) setScale(v float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Scale = v
	return s.save()
}

func (s *store) setAppearance(a string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Appearance = a
	return s.save()
}

func (s *store) language() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data.Language
}

func (s *store) setLanguage(tag string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Language = tag
	return s.save()
}

func (s *store) setUp() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data.SetUp
}

func (s *store) finishSetup() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.SetUp = true
	return s.save()
}
