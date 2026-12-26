package ui

import (
	"testing"
	"time"
)

func TestDisplayedSecondsUsesTimestamps(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(10 * time.Second)

	if got := displayedSeconds(false, start, time.Time{}, start.Add(2500*time.Millisecond)); got != 2 {
		t.Fatalf("count up = %d, want 2", got)
	}
	// A late refresh still reports the real elapsed second, not "one more than last time".
	if got := displayedSeconds(false, start, time.Time{}, start.Add(3200*time.Millisecond)); got != 3 {
		t.Fatalf("late count up = %d, want 3", got)
	}
	if got := displayedSeconds(true, start, end, start.Add(1500*time.Millisecond)); got != 9 {
		t.Fatalf("count down = %d, want 9", got)
	}
	if got := displayedSeconds(true, start, end, end); got != 0 {
		t.Fatalf("at end = %d, want 0", got)
	}
	if got := displayedSeconds(true, start, end, end.Add(2*time.Second)); got != 0 {
		t.Fatalf("after end = %d, want 0", got)
	}
}

func TestCountdownPercent(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(10 * time.Second)
	if got := countdownPercent(start, end, start.Add(2500*time.Millisecond)); got != 25 {
		t.Fatalf("percent = %d, want 25", got)
	}
	if got := countdownPercent(start, end, end.Add(time.Second)); got != 100 {
		t.Fatalf("after end percent = %d, want 100", got)
	}
}

func TestClockPushDue(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if !clockPushDue(time.Time{}, now) {
		t.Fatal("first push should be due")
	}
	if clockPushDue(now, now.Add(5*time.Second-time.Millisecond)) {
		t.Fatal("push before five seconds")
	}
	if !clockPushDue(now, now.Add(5*time.Second)) {
		t.Fatal("push at five seconds")
	}
}

func TestClockDisplayChanged(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 30, 0, time.UTC)
	sentAt := now.Add(-4 * time.Second)
	sentStart := sentAt.Add(-30 * time.Second).Unix()
	frozen := now.Add(-30 * time.Second).Unix()
	if clockDisplayChanged(false, sentAt, sentStart, 0, frozen, 0, now) {
		t.Fatal("frozen count-up should keep the same displayed second")
	}
	if !clockDisplayChanged(false, sentAt, sentStart, 0, now.Add(-10*time.Second).Unix(), 0, now) {
		t.Fatal("edited count-up should be a different second")
	}
	sentEnd := sentAt.Add(10 * time.Second).Unix()
	frozenEnd := now.Add(10 * time.Second).Unix()
	if clockDisplayChanged(true, sentAt, sentStart, sentEnd, now.Unix(), frozenEnd, now) {
		t.Fatal("frozen countdown should keep the same remaining second")
	}
	if !clockDisplayChanged(true, sentAt, sentStart, sentEnd, now.Unix(), now.Add(20*time.Second).Unix(), now) {
		t.Fatal("edited countdown should be a different second")
	}
}

func TestPresenceView(t *testing.T) {
	pausedHidden := presenceView{Shown: false, Paused: true}
	if !pausedHidden.holdClock() || pausedHidden.syncClock() {
		t.Fatalf("hidden pause hold %v sync %v", pausedHidden.holdClock(), pausedHidden.syncClock())
	}
	pausedShown := presenceView{Shown: true, Paused: true}
	if !pausedShown.holdClock() || !pausedShown.syncClock() {
		t.Fatalf("visible pause hold %v sync %v", pausedShown.holdClock(), pausedShown.syncClock())
	}
	running := presenceView{Shown: true}
	if running.holdClock() || running.syncClock() || running.pressedPause() {
		t.Fatal("a running visible status should count")
	}
}

func TestVisibilityPressed(t *testing.T) {
	if visibilityPressed(true) {
		t.Fatal("counting or visible should stay unpressed")
	}
	if !visibilityPressed(false) {
		t.Fatal("paused or hidden should be pressed")
	}
}

func TestIdleRemaining(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if got := (idleApply{}).idleRemaining(now); got != 0 {
		t.Fatalf("unset remaining = %v", got)
	}
	full := idleApply{dueAt: now.Add(idleApplyAfter)}
	if got := full.idleRemaining(now); got != 1 {
		t.Fatalf("just armed = %v, want 1", got)
	}
	half := idleApply{dueAt: now.Add(idleApplyAfter / 2)}
	if got := half.idleRemaining(now); got < 0.49 || got > 0.51 {
		t.Fatalf("halfway = %v, want 0.5", got)
	}
	if got := (idleApply{dueAt: now}).idleRemaining(now); got != 0 {
		t.Fatalf("due remaining = %v, want 0", got)
	}
}

func TestPieSweep(t *testing.T) {
	if got := pieSweep(1); got != -pieSpan {
		t.Fatalf("full = %d", got)
	}
	if got := pieSweep(0); got != 0 {
		t.Fatalf("empty = %d", got)
	}
	if got := pieSweep(0.5); got != -pieSpan/2 {
		t.Fatalf("half = %d, want %d", got, -pieSpan/2)
	}
	if pieSweep(0.75) >= pieSweep(0.25) {
		t.Fatal("a fuller wheel should sweep further clockwise")
	}
}

func TestApplyPolicy(t *testing.T) {
	on := applyPolicy{AfterIdle: true, OnReconnect: true, UnhideStatus: true, ResumeTimer: true}
	if !on.idleDue(false, true, false) {
		t.Fatal("unsynced and connected should wait to apply")
	}
	if on.idleDue(true, true, false) || on.idleDue(false, false, false) || on.idleDue(false, true, true) {
		t.Fatal("idle apply should wait for a quiet connected unsynced form")
	}
	if !on.reconnectDue("abc", "abc") || on.reconnectDue("", "abc") || on.reconnectDue("abc", "xyz") {
		t.Fatal("reconnect apply wants the saved session unchanged")
	}
	if !on.shouldUnhide(false) || on.shouldUnhide(true) {
		t.Fatal("unhide only turns a hidden status on")
	}
	if !on.shouldResume(true) || on.shouldResume(false) {
		t.Fatal("resume only clears a paused timer")
	}
	if (applyPolicy{}).idleDue(false, true, false) || (applyPolicy{}).reconnectDue("abc", "abc") {
		t.Fatal("options off")
	}
}

func TestPauseTimerIcon(t *testing.T) {
	if name, tip := pauseTimerIcon(true); name != "media-playback-pause" || tip != "STATUS_PAUSED" {
		t.Fatalf("paused = %s %s", name, tip)
	}
	if name, tip := pauseTimerIcon(false); name != "media-playback-pause" || tip != "STATUS_COUNTING" {
		t.Fatalf("counting = %s %s", name, tip)
	}
}

func TestVisibilityIcon(t *testing.T) {
	if name, tip := visibilityIcon(true); name != "view-visible-off" || tip != "STATUS_ENABLED" {
		t.Fatalf("visible = %s %s", name, tip)
	}
	if name, tip := visibilityIcon(false); name != "view-visible-off" || tip != "STATUS_DISABLED" {
		t.Fatalf("hidden = %s %s", name, tip)
	}
}

func TestStepClockSeconds(t *testing.T) {
	if got := stepClockSeconds(59, 1, 1); got != 60 {
		t.Fatalf("seconds carry = %d, want 60", got)
	}
	if got := stepClockSeconds(59*60, 60, 1); got != 3600 {
		t.Fatalf("minutes carry = %d, want 3600", got)
	}
	if got := stepClockSeconds(3600, 1, -1); got != 3599 {
		t.Fatalf("borrow = %d, want 3599", got)
	}
	if got := stepClockSeconds(0, 1, -1); got != 0 {
		t.Fatalf("below zero = %d, want 0", got)
	}
	if got := stepClockSeconds(clockMaxSeconds, 1, 1); got != clockMaxSeconds {
		t.Fatalf("above a day = %d, want max", got)
	}
}
