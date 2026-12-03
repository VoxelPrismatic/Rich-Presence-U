package ui

import (
	"github.com/mappu/miqt/qt6"
	"github.com/voxelprismatic/richpresenceu/discord"
)

// discordSession is the last status sent to Discord and the clock write that
// followed it. A disconnect clears the applied fields and keeps sessionApplied
// so On reconnect can put that status back.
type discordSession struct {
	applied     string
	appliedBody string
	appliedSys  string
	appliedGame string
	// sessionApplied is the clean fingerprint from the last Discord session.
	sessionApplied string
	built          *discord.Activity
	sync           clockSync
}

func (s *discordSession) clearApplied() {
	s.applied = ""
	s.appliedBody = ""
	s.built = nil
	s.sync.clear()
}

func (s *discordSession) matches(fp string) bool {
	return s.applied != "" && s.applied == fp
}

func (s *discordSession) bodyMatches(body string) bool {
	return s.appliedBody != "" && s.appliedBody == body
}

func (s *discordSession) onGame(sys, game string) bool {
	return s.appliedSys == sys && s.appliedGame == game
}

// mainWidgets are the cover and the system combo on the main page.
type mainWidgets struct {
	cover  *qt6.QLabel
	system *qt6.QComboBox
}

// presenceBar is the Discord user row and the buttons under the form.
type presenceBar struct {
	avatar     *qt6.QLabel
	userName   *qt6.QLabel
	userStatus *qt6.QLabel
	applyBtn   *qt6.QPushButton
	pauseBtn   *qt6.QPushButton
	visBtn     *qt6.QPushButton
	cfgBtn     *qt6.QPushButton
}
