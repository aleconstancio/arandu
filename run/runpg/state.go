package runpg

import "github.com/aleconstancio/probat/run"

// lifecycle lists the transitions allowed through Store.Transition. Entering
// running is reserved for Lease and Resume, and returning a paused run to
// queued is reserved for Resume and Reap.
var lifecycle = map[run.Status]map[run.Status]bool{
	run.StatusQueued: {
		run.StatusWaiting:  true,
		run.StatusBlocked:  true,
		run.StatusFailed:   true,
		run.StatusCanceled: true,
		run.StatusExpired:  true,
	},
	run.StatusRunning: {
		run.StatusWaiting:  true,
		run.StatusBlocked:  true,
		run.StatusDone:     true,
		run.StatusFailed:   true,
		run.StatusCanceled: true,
		run.StatusExpired:  true,
	},
	run.StatusWaiting: {
		run.StatusBlocked:  true,
		run.StatusFailed:   true,
		run.StatusCanceled: true,
		run.StatusExpired:  true,
	},
	run.StatusBlocked: {
		run.StatusWaiting:  true,
		run.StatusFailed:   true,
		run.StatusCanceled: true,
		run.StatusExpired:  true,
	},
}

func canTransition(from, to run.Status) bool {
	return lifecycle[from][to]
}
