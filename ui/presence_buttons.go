package ui

import "time"

// pauseTimerIcon stays on the pause bars. The pressed state is the only
// signal that the timer is paused, so a play icon on a grey button would
// read as off twice.
func pauseTimerIcon(paused bool) (name, tip string) {
	name = "media-playback-pause"
	tip = "STATUS_COUNTING"
	if paused {
		tip = "STATUS_PAUSED"
	}
	return name, tip
}

// visibilityIcon stays on the hidden eye. The pressed state is the only
// signal that the status is hidden.
func visibilityIcon(visible bool) (name, tip string) {
	name = "view-visible-off"
	tip = "STATUS_ENABLED"
	if !visible {
		tip = "STATUS_DISABLED"
	}
	return name, tip
}

// visibilityPressed is the button's checked state. Hidden is pressed, so the
// usual visible state keeps a normal background.
func visibilityPressed(activity bool) bool {
	return !activity
}

func (a *App) refreshVisibility() {
	view := a.settings.view()
	if a.bar.pauseBtn != nil {
		a.bar.pauseBtn.SetChecked(view.pressedPause())
		name, tip := pauseTimerIcon(view.Paused)
		a.bar.pauseBtn.SetIcon(iconNamed(name, name))
		a.bar.pauseBtn.SetToolTip(a.tr.T(tip))
	}
	if a.bar.visBtn == nil {
		return
	}
	a.bar.visBtn.SetChecked(view.pressedHide())
	name, tip := visibilityIcon(view.Shown)
	a.bar.visBtn.SetIcon(iconNamed(name, name))
	a.bar.visBtn.SetToolTip(a.tr.T(tip))
}

func (a *App) onPauseTimer() {
	if a.bar.pauseBtn == nil {
		return
	}
	a.setPauseTimer(a.bar.pauseBtn.IsChecked())
	a.applyPauseNow()
}

func (a *App) onVisibility() {
	if a.bar.visBtn == nil {
		return
	}
	a.settings.Activity = !a.bar.visBtn.IsChecked()
	if a.settings.view().syncClock() {
		a.clk.heldOK = false
		a.session.sync.dirty = true
		a.session.sync.failed = false
	}
	a.updateApply()
	a.refreshScreensaver()
	a.applyVisibilityNow()
}

// applyVisibilityNow shows or clears Discord as soon as the hide button changes.
func (a *App) applyVisibilityNow() {
	if !a.rpc.Connected() || a.session.built == nil {
		return
	}
	if a.settings.view().hidden() {
		a.publish(nil, nil)
		return
	}
	a.writeClock(func(start, end int64) {
		a.noteClockSent(start, end)
	})
}

// applyPauseNow writes the frozen or running clock as soon as the pause
// button changes. A hidden status stays off Discord. The first pause before
// any apply publishes the current form.
func (a *App) applyPauseNow() {
	if !a.settings.view().Shown || !a.rpc.Connected() {
		return
	}
	if a.session.built == nil {
		a.pushStatus()
		return
	}
	a.writeClock(func(start, end int64) {
		a.noteClockSent(start, end)
	})
}

func (a *App) noteClockSent(start, end int64) {
	a.session.sync.noteSent(start, end, time.Now())
}

func (a *App) setPauseTimer(on bool) {
	if a.silent {
		return
	}
	a.settings.PauseTimer = on
	if on {
		a.freezeClock()
	} else {
		a.releaseClock()
	}
	a.updateApply()
	a.refreshScreensaver()
}

// freezeClock stops the shown second where it is. Later ticks keep that
// second instead of reading a field that Discord is still counting.
func (a *App) freezeClock() {
	if !a.clk.running && !a.onAppliedGame() {
		return
	}
	shown := a.clockSeconds()
	a.clk.held = shown
	a.clk.heldOK = true
	a.session.sync.dirty = true
	a.session.sync.failed = false
	a.rebaseClock(shown)
	if !a.clockEditing() {
		a.showSeconds(shown)
	}
}

// releaseClock lets the field count again from the second it was frozen at.
func (a *App) releaseClock() {
	shown := a.clockSeconds()
	if a.clk.heldOK {
		shown = a.clk.held
	}
	a.clk.heldOK = false
	a.session.sync.dirty = true
	a.session.sync.failed = false
	if a.clk.running || a.onAppliedGame() {
		a.rebaseClock(shown)
		if !a.clockEditing() {
			a.showSeconds(shown)
		}
	}
}
