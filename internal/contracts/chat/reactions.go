package chat

// Reaction is an emoji that a person put on a comment in kam, or took off it. The provider passes it on to the
// messages of the comment in its service.
type Reaction struct {
	Comment int64
	// Emoji is its characters, or :name: for one that the service named and kam has no character for.
	Emoji string
	Added bool
	// MadeHere counts the reactions with this emoji on the comment that people made in kam, after this change, so
	// the service's copy goes only when none is left.
	MadeHere int
}
