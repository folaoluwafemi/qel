package memory

import "strings"

// Certainty is how Qel came to believe something. It is stored as a Hindsight tag because tags
// survive onto consolidated observations and metadata does not. It is the only tag Qel writes:
// Hindsight merges facts only when their tags match exactly, so any others would stop evidence
// adding up, while this one keeps guesses from ever being merged into things the user said.
type Certainty string

const (
	Stated    Certainty = "stated"    // the user said it plainly
	Tentative Certainty = "tentative" // the user is considering or leaning towards it
	Sourced   Certainty = "sourced"   // something the user saved says it
	Inferred  Certainty = "inferred"  // Qel worked it out from behaviour
)

const certaintyTag = "certainty:"

// ParseCertainty falls back to Inferred, the weakest claim, so a missing or unknown label can
// never make Qel sound surer than it is.
func ParseCertainty(s string) Certainty {
	switch c := Certainty(strings.ToLower(strings.TrimSpace(s))); c {
	case Stated, Tentative, Sourced:
		return c
	default:
		return Inferred
	}
}

func certaintyFromTags(tags []string) Certainty {
	for _, t := range tags {
		if label, ok := strings.CutPrefix(t, certaintyTag); ok {
			return ParseCertainty(label)
		}
	}
	return "" // written before labels existed, or by another tool
}
