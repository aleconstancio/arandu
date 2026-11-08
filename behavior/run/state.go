package run

// lifecycle lists the transitions allowed through Store.Transition. Entering
// running is reserved for Lease and Resume, and returning a paused run to
// queued is reserved for Resume and Reap.
var lifecycle = map[RunStatus]map[RunStatus]bool{
	StatusQueued: {
		StatusWaiting:  true,
		StatusBlocked:  true,
		StatusFailed:   true,
		StatusCanceled: true,
		StatusExpired:  true,
	},
	StatusRunning: {
		StatusWaiting:  true,
		StatusBlocked:  true,
		StatusDone:     true,
		StatusFailed:   true,
		StatusCanceled: true,
		StatusExpired:  true,
	},
	StatusWaiting: {
		StatusBlocked:  true,
		StatusFailed:   true,
		StatusCanceled: true,
		StatusExpired:  true,
	},
	StatusBlocked: {
		StatusWaiting:  true,
		StatusFailed:   true,
		StatusCanceled: true,
		StatusExpired:  true,
	},
}

func canTransition(from, to RunStatus) bool {
	return lifecycle[from][to]
}
