package system

import "fmt"

// Problem is an error a person can correct in the settings: a host name or
// an address that does not read, a network that could not be joined. Its
// Error is an English sentence for a log; a user interface turns Kind and
// Value into a sentence in its own language, as the kiosk does.
type Problem struct {
	// Kind is what is wrong.
	Kind ProblemKind
	// Value is the value that is wrong, as the sentence names it: the
	// character a host name may not have, the address, the router.
	Value string
	// Other is a second value some kinds name: the subnet a router is not
	// in.
	Other string
}

// ProblemKind is what is wrong; see [Problem].
type ProblemKind uint8

// The kinds of [Problem].
const (
	// HostnameLength: a host name has 1 to 63 characters; Value is how many
	// it has.
	HostnameLength ProblemKind = iota + 1
	// HostnameHyphen: a host name does not start or end with a hyphen.
	HostnameHyphen
	// HostnameCharacter: a host name has only letters, digits and hyphens;
	// Value is the character.
	HostnameCharacter
	// NotIPv4: Value is not an IPv4 address.
	NotIPv4
	// AddressMissing: a manual configuration needs an IPv4 address.
	AddressMissing
	// PrefixLength: Value is not an IPv4 prefix length.
	PrefixLength
	// RouterNotIPv4: the router Value is not an IPv4 address.
	RouterNotIPv4
	// RouterOutside: the router Value is not in the subnet Other.
	RouterOutside
	// NotJoined: the network could not be joined.
	NotJoined
	// NoConnection: the interface Value has no connection to configure
	// until a network is joined.
	NoConnection
)

func (p *Problem) Error() string {
	switch p.Kind {
	case HostnameLength:
		return "system: a host name has 1 to 63 characters, not " + p.Value
	case HostnameHyphen:
		return "system: a host name does not start or end with a hyphen"
	case HostnameCharacter:
		return "system: a host name has only letters, digits and hyphens, not " + p.Value
	case NotIPv4:
		return "system: " + p.Value + " is not an IPv4 address"
	case AddressMissing:
		return "system: a manual configuration needs an IPv4 address"
	case PrefixLength:
		return "system: " + p.Value + " is not an IPv4 prefix length"
	case RouterNotIPv4:
		return "system: the router " + p.Value + " is not an IPv4 address"
	case RouterOutside:
		return "system: the router " + p.Value + " is not in the subnet " + p.Other
	case NotJoined:
		return "system: the network could not be joined"
	case NoConnection:
		return "system: " + p.Value + " has no connection to configure; join a network first"
	}
	return fmt.Sprintf("system: problem %d with %q", p.Kind, p.Value)
}

func problem(kind ProblemKind, value ...any) *Problem {
	p := &Problem{Kind: kind}
	if len(value) > 0 {
		p.Value = fmt.Sprint(value[0])
	}
	if len(value) > 1 {
		p.Other = fmt.Sprint(value[1])
	}
	return p
}
