package ui

import (
	"context"
	"time"

	"github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"
)

const connectPollEvery = 5 * time.Second

func (a *App) initConnectPoll() {
	if a.win == nil {
		return
	}
	a.settingsUI.pollTimer = qt6.NewQTimer2(a.win.QObject)
	a.settingsUI.pollTimer.SetInterval(int(connectPollEvery / time.Millisecond))
	a.settingsUI.pollTimer.OnTimeout(func() { a.pollDiscord() })
}

func (a *App) syncConnectPoll() {
	if a.settingsUI.pollTimer == nil {
		return
	}
	if a.settings.AutoConnect != connectPoll {
		a.settingsUI.pollTimer.Stop()
		return
	}
	if !a.settingsUI.pollTimer.IsActive() {
		a.settingsUI.pollTimer.Start2()
	}
	a.pollDiscord()
}

func (a *App) pollDiscord() {
	if a.settings.AutoConnect != connectPoll || a.busy || a.settingsUI.polling || a.rpc.Connected() {
		return
	}
	a.connectQuiet()
}

func (a *App) connectQuiet() {
	a.settingsUI.connectGen++
	gen := a.settingsUI.connectGen
	a.settingsUI.polling = true
	a.dialDiscord(gen, a.consumeStartupApply(), true)
}

func (a *App) connect(andPush bool) {
	a.settingsUI.connectGen++
	gen := a.settingsUI.connectGen
	a.settingsUI.polling = false
	a.busy = true
	a.updateApply()
	if a.consumeStartupApply() {
		andPush = true
	}
	a.dialDiscord(gen, andPush, false)
}

// consumeStartupApply reports that this is the first connect of the session
// and On startup is checked. Later connects in the same session use On reconnect.
func (a *App) consumeStartupApply() bool {
	if a.opened || !a.settings.ApplyOnStartup {
		return false
	}
	a.opened = true
	return true
}

// dialDiscord is the one connect path. A quiet poll ignores a failed dial.
// andPush is the On startup option. A later reconnect uses On reconnect.
func (a *App) dialDiscord(gen int, andPush, quiet bool) {
	id := a.nso.Meta.ClientID(a.discordSystem())
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		user, err := a.rpc.Connect(ctx, id)
		mainthread.Start(func() {
			if gen != a.settingsUI.connectGen {
				return
			}
			a.settingsUI.polling = false
			if quiet && (err != nil || a.busy) {
				return
			}
			a.busy = false
			if err != nil {
				a.debug("discord connect: %v", err)
				a.bar.userStatus.SetText(a.tr.T("USER_DISCONNECTED"))
				qt6.QMessageBox_Warning(a.win.QWidget, a.tr.T("CONNECTION_ERROR_TITLE"), popupText(a.tr.T("CONNECTION_ERROR_HINT")))
				a.onDisconnected()
				return
			}
			a.debug("discord connected as %s", user.DisplayName())
			a.loadAvatar(user)
			switch {
			case andPush:
				a.pushStatus()
			case !a.autoApplySaved():
				a.updateApply()
			}
			a.refreshScreensaver()
		})
	}()
}

// autoApplySaved pushes the last clean session again after Discord reconnects.
// A session that still had pending changes is left for a manual apply.
func (a *App) autoApplySaved() bool {
	if !a.settings.policy().reconnectDue(a.session.sessionApplied, a.fingerprint()) {
		return false
	}
	a.pushStatus()
	return true
}
