package ui

import (
	"context"
	"time"

	"github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"
	"github.com/voxelprismatic/richpresenceu/discord"
)

// publish writes one activity, or clears Discord when act is nil.
// onOK runs on the UI thread after Discord accepts the write.
func (a *App) publish(act *discord.Activity, onOK func()) {
	id := a.nso.Meta.ClientID(a.discordSystem())
	needSwitch := a.rpc.Connected() && a.rpc.ClientID() != id
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if needSwitch {
			if _, err := a.rpc.Connect(ctx, id); err != nil {
				mainthread.Start(func() {
					qt6.QMessageBox_Warning(a.win.QWidget, a.tr.T("CONNECTION_ERROR_TITLE"), popupText(a.tr.T("CONNECTION_ERROR_HINT")))
					a.onDisconnected()
				})
				return
			}
		}
		var err error
		if act == nil {
			err = a.rpc.Clear(ctx)
		} else {
			err = a.rpc.SetActivity(ctx, act)
		}
		mainthread.Start(func() {
			a.session.sync.inFlight = false
			if err != nil {
				a.debug("set activity: %v", err)
				if a.session.built != nil {
					a.session.sync.noteFailed(a.session.built.StartTimestamp, a.session.built.EndTimestamp)
				} else {
					a.session.sync.failed = true
				}
				return
			}
			if onOK != nil {
				onOK()
			}
			a.updateApply()
			a.refreshScreensaver()
		})
	}()
}

// pushStatus publishes the current form. A hidden status is cleared.
// A visible status is sent, and the local clock starts so Discord can count.
func (a *App) pushStatus() {
	if a.settingsUI.idleTimer != nil {
		a.settingsUI.idleTimer.Stop()
	}
	a.rememberGame()
	a.commitClockForApply()
	// The payload and the fingerprint have to include the clock that this
	// apply will start. presenceTimestamps stays empty until running is set.
	wasRunning := a.clk.running
	a.clk.running = true
	act := discord.Build(a.presenceForPush())
	fp := a.fingerprint()
	body := a.fingerprintBody()
	if !wasRunning {
		a.clk.running = false
	}
	sysKey := a.sysKey()
	gameID := a.sys().Game
	a.session.built = &act
	var send *discord.Activity
	if a.settings.view().Shown {
		send = &act
	}
	a.publish(send, func() {
		a.markApplied(fp, body, sysKey, gameID)
		a.ensureElapsedTick()
		a.showClockForCurrent()
		a.updateElapsed()
		a.persist()
	})
}

func (a *App) markApplied(fp, body, sysKey, gameID string) {
	a.session.applied = fp
	a.session.appliedBody = body
	a.session.sessionApplied = fp
	a.session.sync.clear()
	a.session.appliedSys = sysKey
	a.session.appliedGame = gameID
}

// writeClock sends the current timestamps for the activity already on Discord.
func (a *App) writeClock(onOK func(start, end int64)) {
	if a.session.built == nil || !a.rpc.Connected() || !a.settings.view().Shown {
		return
	}
	start, end := a.presenceTimestamps()
	act := *a.session.built
	act.StartTimestamp = start
	act.EndTimestamp = end
	a.publish(&act, func() {
		a.storeClock(start, end)
		if onOK != nil {
			onOK(start, end)
		}
	})
}

func (a *App) storeClock(start, end int64) {
	if a.session.built == nil || !a.settings.view().Shown {
		return
	}
	next := *a.session.built
	next.StartTimestamp = start
	next.EndTimestamp = end
	a.session.built = &next
	a.session.applied = a.fingerprint()
}
