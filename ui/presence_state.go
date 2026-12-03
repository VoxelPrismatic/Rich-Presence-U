package ui

import "time"

// applyPolicy is the Apply behavior and Auto apply choices. The methods
// answer the questions the apply path used to recompute at each call site.
type applyPolicy struct {
	OnStartup    bool
	OnReconnect  bool
	AfterIdle    bool
	ResumeTimer  bool
	UnhideStatus bool
}

func (p applyPolicy) idleDue(busy, connected, applied bool) bool {
	return p.AfterIdle && !busy && connected && !applied
}

func (p applyPolicy) reconnectDue(saved, current string) bool {
	return p.OnReconnect && saved != "" && saved == current
}

func (p applyPolicy) shouldUnhide(visible bool) bool {
	return p.UnhideStatus && !visible
}

func (p applyPolicy) shouldResume(paused bool) bool {
	return p.ResumeTimer && paused
}

// presenceView is the hide button and the pause button.
type presenceView struct {
	Shown  bool
	Paused bool
}

func (v presenceView) hidden() bool { return !v.Shown }

func (v presenceView) pressedHide() bool { return v.hidden() }

func (v presenceView) pressedPause() bool { return v.Paused }

// holdClock reports that a tick should keep the frozen second.
// syncClock reports that a visible pause should write that second to Discord.
func (v presenceView) holdClock() bool { return v.Paused }

func (v presenceView) syncClock() bool { return v.Paused && v.Shown }

// clockSync tracks the last timestamps written for a frozen clock.
type clockSync struct {
	inFlight  bool
	dirty     bool
	failed    bool
	failStart int64
	failEnd   int64
	sent      time.Time
	sentStart int64
	sentEnd   int64
}

func (c *clockSync) clear() {
	*c = clockSync{}
}

func (c *clockSync) noteSent(start, end int64, now time.Time) {
	c.sent = now
	c.sentStart = start
	c.sentEnd = end
	c.dirty = false
	c.failed = false
}

func (c *clockSync) noteFailed(start, end int64) {
	c.failed = true
	c.failStart = start
	c.failEnd = end
}

func (c *clockSync) sameFailure(start, end int64) bool {
	return c.failed && c.failStart == start && c.failEnd == end
}

func (c *clockSync) due(countDown, same bool, start, end int64, now time.Time) bool {
	if c.inFlight || c.sameFailure(start, end) {
		return false
	}
	if same && !c.dirty {
		return false
	}
	if c.dirty {
		return true
	}
	return clockPushDue(c.sent, now) || clockDisplayChanged(countDown, c.sent, c.sentStart, c.sentEnd, start, end, now)
}
