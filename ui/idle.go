package ui

import (
	"time"

	"github.com/mappu/miqt/qt6"
)

const (
	idleApplyAfter = 15 * time.Second
	idlePieTick    = 50 * time.Millisecond
)

// idleApply tracks the inactivity wait and the countdown drawn on the Apply button.
type idleApply struct {
	wait *qt6.QTimer
	pie  *qt6.QTimer
	// dueAt is when the current wait ends. A restart moves it forward.
	dueAt time.Time
}

func (a *App) initIdleApply() {
	if a.win == nil || a.idle.wait != nil {
		return
	}
	a.idle.wait = qt6.NewQTimer2(a.win.QObject)
	a.idle.wait.SetSingleShot(true)
	a.idle.wait.SetInterval(int(idleApplyAfter / time.Millisecond))
	a.idle.wait.OnTimeout(func() { a.onIdleApply() })

	a.idle.pie = qt6.NewQTimer2(a.win.QObject)
	a.idle.pie.SetInterval(int(idlePieTick / time.Millisecond))
	a.idle.pie.OnTimeout(func() { a.paintIdleCountdown() })
}

// armIdleApply starts the 15-second wait when the form has unsynced changes.
// Each edit calls this again, so the wait restarts from the last change.
func (a *App) armIdleApply() {
	a.initIdleApply()
	if a.idle.wait == nil {
		return
	}
	if !a.settings.policy().idleDue(a.busy, a.rpc.Connected(), a.statusApplied()) {
		a.stopIdleApply()
		return
	}
	a.idle.dueAt = time.Now().Add(idleApplyAfter)
	a.idle.wait.Start2()
	if a.idle.pie != nil && !a.idle.pie.IsActive() {
		a.idle.pie.Start2()
	}
	a.paintIdleCountdown()
}

func (a *App) stopIdleApply() {
	if a.idle.wait != nil {
		a.idle.wait.Stop()
	}
	if a.idle.pie != nil {
		a.idle.pie.Stop()
	}
	a.idle.dueAt = time.Time{}
}

// idleRemaining is how full the countdown wheel still is, from 1 down to 0.
func (w idleApply) idleRemaining(now time.Time) float64 {
	if w.dueAt.IsZero() || !now.Before(w.dueAt) {
		return 0
	}
	left := w.dueAt.Sub(now)
	if left >= idleApplyAfter {
		return 1
	}
	return float64(left) / float64(idleApplyAfter)
}

func (a *App) idleWaiting() bool {
	return !a.idle.dueAt.IsZero() && a.idle.wait != nil && a.idle.wait.IsActive()
}

func (a *App) paintIdleCountdown() {
	if a.bar.applyBtn == nil || !a.idleWaiting() {
		return
	}
	a.bar.applyBtn.SetIcon(countdownIcon(a.bar.applyBtn, a.idle.idleRemaining(time.Now())))
}

// applyFace is one look of the Apply button.
type applyFace struct {
	icon    string
	textKey string
	tipKey  string
	enabled bool
	// countdown replaces the named icon with the draining idle wheel.
	countdown bool
}

func (a *App) applyFace() applyFace {
	switch {
	case a.busy:
		return applyFace{icon: "network-connect", textKey: "STATUS_CONNECTING", tipKey: "STATUS_CONNECTING"}
	case !a.rpc.Connected():
		return applyFace{icon: "network-disconnect", textKey: "STATUS_CONNECT", tipKey: "STATUS_CONNECT", enabled: true}
	case a.statusApplied():
		return applyFace{icon: "checkmark", textKey: "STATUS_APPLIED", tipKey: "STATUS_APPLIED"}
	case a.idleWaiting():
		return applyFace{textKey: "STATUS_APPLY", tipKey: "STATUS_APPLY_IDLE", enabled: true, countdown: true}
	default:
		return applyFace{icon: "document-save", textKey: "STATUS_APPLY", tipKey: "STATUS_APPLY", enabled: true}
	}
}

func (a *App) applyIcon(face applyFace) *qt6.QIcon {
	if face.countdown {
		return countdownIcon(a.bar.applyBtn, a.idle.idleRemaining(time.Now()))
	}
	return iconNamed(face.icon, face.icon)
}

// pieSpan is a full circle in Qt's 1/16-degree units.
const pieSpan = 360 * 16

// pieSweep is the clockwise span still left, in Qt's 1/16-degree units.
// Qt pies grow counter-clockwise from 3 o'clock, so a negative span drains
// clockwise from 12 o'clock. 1 is a full wheel and 0 is empty.
func pieSweep(remaining float64) int {
	if remaining >= 1 {
		return -pieSpan
	}
	if remaining <= 0 {
		return 0
	}
	return -int(remaining*pieSpan + 0.5)
}

// countdownIcon draws the idle-apply wheel in the button's text color.
// The filled part is the time still left. It shrinks clockwise to empty.
func countdownIcon(btn *qt6.QPushButton, remaining float64) *qt6.QIcon {
	const logical = 32
	ratio := iconPixelRatio(btn)
	px := int(float64(logical)*ratio + 0.5)
	img := qt6.NewQImage3(px, px, qt6.QImage__Format_ARGB32_Premultiplied)
	img.Fill(0)
	img.SetDevicePixelRatio(ratio)

	p := qt6.NewQPainter2(img.QPaintDevice)
	p.SetRenderHint(qt6.QPainter__Antialiasing)
	p.SetPenWithStyle(qt6.NoPen)
	color := buttonTextColor(btn)
	track := qt6.NewQColor10(color)
	track.SetAlpha(70)
	p.SetBrush(qt6.NewQBrush3(track))
	p.DrawEllipse2(1, 1, logical-2, logical-2)
	if span := pieSweep(remaining); span != 0 {
		p.SetBrush(qt6.NewQBrush3(color))
		p.DrawPie2(1, 1, logical-2, logical-2, 90*16, span)
	}
	p.End()
	return qt6.NewQIcon2(qt6.QPixmap_FromImage(img))
}

func buttonTextColor(btn *qt6.QPushButton) *qt6.QColor {
	if btn != nil && btn.Palette() != nil {
		c := btn.Palette().ColorWithCr(qt6.QPalette__ButtonText)
		if c != nil && c.IsValid() {
			return c
		}
	}
	return qt6.NewQColor3(0, 0, 0)
}

func iconPixelRatio(btn *qt6.QPushButton) float64 {
	if btn != nil {
		if screen := btn.Screen(); screen != nil {
			if ratio := screen.DevicePixelRatio(); ratio > 0 {
				return ratio
			}
		}
	}
	return 1
}

func (a *App) onIdleApply() {
	a.stopIdleApply()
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
