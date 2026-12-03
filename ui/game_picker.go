package ui

import (
	"context"

	"github.com/mappu/miqt/qt6"
	"github.com/voxelprismatic/richpresenceu/nso"
)

// gamePicker is the title combo, its region, and the description field.
type gamePicker struct {
	combo    *qt6.QComboBox
	region   *qt6.QComboBox
	infoBtn  *qt6.QPushButton
	desc     *qt6.QComboBox
	descIcon *qt6.QLabel
}

// partyWidgets is the party size row under the description.
type partyWidgets struct {
	on    *qt6.QCheckBox
	box   *qt6.QWidget
	empty *qt6.QLabel
	size  *qt6.QSpinBox
	max   *qt6.QSpinBox
}

// tagWidgets is the friend code or network id row for the current platform.
type tagWidgets struct {
	icon      *qt6.QCheckBox
	preserve  *qt6.QCheckBox
	prefix    *qt6.QLabel
	a, b, c   *qt6.QLineEdit
	nnid      *qt6.QLineEdit
	nnidLabel *qt6.QLabel
	fcRow     *qt6.QWidget
	nnidRow   *qt6.QWidget
}

// gameSearch is the title lookup timer and the cover thumbnail cache.
type gameSearch struct {
	timer       *qt6.QTimer
	hits        []nso.Game
	gen         int
	highlight   string
	typed       string
	nav         bool
	relayingKey bool
	thumbCancel context.CancelFunc
	thumbs      map[string]*qt6.QPixmap
}
