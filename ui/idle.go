package ui

import (
	"time"

	"github.com/mappu/miqt/qt6"
)

const idleApplyAfter = 15 * time.Second

func (a *App) initIdleApply() {
	if a.win == nil || a.settingsUI.idleTimer != nil {
		return
	}
	a.settingsUI.idleTimer = qt6.NewQTimer2(a.win.QObject)
	a.settingsUI.idleTimer.SetSingleShot(true)
	a.settingsUI.idleTimer.SetInterval(int(idleApplyAfter / time.Millisecond))
	a.settingsUI.idleTimer.OnTimeout(func() { a.onIdleApply() })
}

// armIdleApply starts the 15-second wait when the form has unsynced changes.
// Each edit calls this again, so the wait restarts from the last change.
func (a *App) armIdleApply() {
	a.initIdleApply()
	if a.settingsUI.idleTimer == nil {
		return
	}
	if !a.settings.policy().idleDue(a.busy, a.rpc.Connected(), a.statusApplied()) {
		a.settingsUI.idleTimer.Stop()
		return
	}
	a.settingsUI.idleTimer.Start2()
}

func (a *App) onIdleApply() {
	if !a.settings.policy().idleDue(a.busy, a.rpc.Connected(), a.statusApplied()) {
		return
	}
	wasPaused := a.settings.view().Paused
	a.pushStatus()
	if wasPaused {
		a.restorePause()
	}
}

// restorePause puts the pause button back after a push that started the clock.
func (a *App) restorePause() {
	if !a.settings.view().Paused {
		a.setPauseTimer(true)
	}
	a.freezeClock()
}
