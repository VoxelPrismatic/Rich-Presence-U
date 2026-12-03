package ui

import (
	"io"
	"net/http"
	"time"

	"github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"
	"github.com/voxelprismatic/richpresenceu/discord"
)

func (a *App) updateApply() {
	if a.bar.applyBtn == nil {
		return
	}
	switch {
	case a.busy:
		a.bar.applyBtn.SetEnabled(false)
		a.bar.applyBtn.SetIcon(iconNamed("network-connect", "network-connect"))
		a.bar.applyBtn.SetText(a.tr.T("STATUS_CONNECTING"))
		a.bar.applyBtn.SetToolTip(a.tr.T("STATUS_CONNECTING"))
	case !a.rpc.Connected():
		a.bar.applyBtn.SetEnabled(true)
		a.bar.applyBtn.SetIcon(iconNamed("network-disconnect", "network-disconnect"))
		a.bar.applyBtn.SetText(a.tr.T("STATUS_CONNECT"))
		a.bar.applyBtn.SetToolTip(a.tr.T("STATUS_CONNECT"))
	case a.statusApplied():
		a.bar.applyBtn.SetEnabled(false)
		a.bar.applyBtn.SetIcon(iconNamed("checkmark", "checkmark"))
		a.bar.applyBtn.SetText(a.tr.T("STATUS_APPLIED"))
		a.bar.applyBtn.SetToolTip(a.tr.T("STATUS_APPLIED"))
	default:
		a.bar.applyBtn.SetEnabled(true)
		a.bar.applyBtn.SetIcon(iconNamed("document-save", "document-save"))
		a.bar.applyBtn.SetText(a.tr.T("STATUS_APPLY"))
		a.bar.applyBtn.SetToolTip(a.tr.T("STATUS_APPLY"))
	}
	a.refreshVisibility()
	if a.rpc.Connected() {
		u := a.rpc.User()
		a.bar.userName.SetText(u.DisplayName())
		a.bar.userStatus.SetText(a.tr.T("USER_CONNECTED"))
	} else if a.busy {
		a.bar.userStatus.SetText(a.tr.T("USER_CONNECTING"))
	} else {
		a.bar.userStatus.SetText(a.tr.T("USER_DISCONNECTED"))
	}
	a.armIdleApply()
}

func (a *App) onDisconnected() {
	a.busy = false
	if a.statusApplied() {
		a.session.sessionApplied = a.session.applied
	} else {
		a.session.sessionApplied = ""
	}
	a.session.applied = ""
	a.session.appliedBody = ""
	a.session.built = nil
	a.session.sync.clear()
	if a.bar.avatar != nil {
		a.bar.avatar.SetPixmap(qt6.NewQPixmap())
	}
	if a.bar.userName != nil {
		a.bar.userName.SetText(a.tr.T("USER_DISCORD"))
	}
	a.updateApply()
	a.refreshScreensaver()
}

func (a *App) onApply() {
	if a.busy {
		return
	}
	if !a.rpc.Connected() {
		a.connect(false)
		return
	}
	a.applyBehaviors(true)
	a.pushStatus()
}

// applyBehaviors runs the Apply behavior options before a connected apply.
// Unhide turns the status on. Resume timer clears a paused timer, and only
// the Apply button does that. An idle apply leaves the pause button set.
func (a *App) applyBehaviors(resumeTimer bool) {
	view := a.settings.view()
	policy := a.settings.policy()
	changed := false
	if policy.shouldUnhide(view.Shown) {
		a.settings.Activity = true
		a.clk.heldOK = false
		a.session.sync.dirty = false
		changed = true
	}
	if resumeTimer && policy.shouldResume(view.Paused) {
		a.setPauseTimer(false)
		changed = true
	}
	if !changed {
		return
	}
	a.refreshVisibility()
	a.refreshScreensaver()
}

// syncAppliedClock pushes the play clock when that status is still on Discord.
// A running clock keeps one start time, and Discord counts from it. A frozen
// clock rebases that start as wall time moves, so the new pair is written
// about every five seconds. A hidden status stays off Discord.
func (a *App) syncAppliedClock() {
	view := a.settings.view()
	if a.session.built == nil || !a.rpc.Connected() || !view.syncClock() {
		return
	}
	start, end := a.presenceTimestamps()
	same := a.session.built.StartTimestamp == start && a.session.built.EndTimestamp == end
	now := time.Now()
	if !a.session.sync.due(a.clk.down, same, start, end, now) {
		return
	}
	if !a.clockStatusApplied() {
		a.session.sync.dirty = false
		a.session.sync.noteFailed(start, end)
		return
	}
	a.session.sync.noteSent(start, end, now)
	a.session.sync.inFlight = true
	a.writeClock(func(sentStart, sentEnd int64) {
		if !a.settings.view().Paused || !a.clockStatusApplied() {
			return
		}
		// The frozen clock rebases again while this write is in flight.
		// Drop the dirty flag anyway so that rebase waits for the next
		// five-second push instead of sending on every tick.
		if sentStart == start && sentEnd == end {
			a.session.sync.dirty = false
			a.session.sync.failed = false
		}
	})
}

func (a *App) onDataAction() {
	kind := a.settingsUI.dataCombo.CurrentData().ToString()
	switch kind {
	case "cache":
		if qt6.QMessageBox_Question6(a.win.QWidget, a.tr.T("RESET_CACHE_TITLE"), popupText(a.tr.T("RESET_CACHE_HINT")), qt6.QMessageBox__Yes|qt6.QMessageBox__No, qt6.QMessageBox__No) != qt6.QMessageBox__Yes {
			return
		}
		_ = a.nso.ClearCache()
		a.refillGameCombo()
		a.refreshGameUI()
		a.updateApply()
	case "all":
		if qt6.QMessageBox_Question6(a.win.QWidget, a.tr.T("RESET_ALL_TITLE"), popupText(a.tr.T("RESET_ALL_HINT")), qt6.QMessageBox__Yes|qt6.QMessageBox__No, qt6.QMessageBox__No) != qt6.QMessageBox__Yes {
			return
		}
		_ = a.nso.ResetAll()
		qt6.QCoreApplication_Quit()
	}
}

func (a *App) loadAvatar(user discord.User) {
	url := user.AvatarURL()
	if url == "" {
		return
	}
	go func() {
		resp, err := http.Get(url)
		if err != nil {
			return
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			return
		}
		mainthread.Start(func() {
			pix := qt6.NewQPixmap()
			if pix.LoadFromDataWithData(b) {
				a.bar.avatar.SetPixmap(maskPixmap(pix, 32, 0))
			}
		})
	}()
}
