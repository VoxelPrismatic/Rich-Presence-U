package ui

import "github.com/mappu/miqt/qt6"

// settingsWidgets are the controls on the settings pages.
type settingsWidgets struct {
	lang           *qt6.QComboBox
	region         *qt6.QComboBox
	autoConn       *qt6.QComboBox
	autoConnHelp   *qt6.QToolButton
	applyStartup   *qt6.QCheckBox
	applyReconnect *qt6.QCheckBox
	pollTimer      *qt6.QTimer
	polling        bool
	connectGen     int
	keepOn         *qt6.QCheckBox
	debugOn        *qt6.QCheckBox
	autoUnhide     *qt6.QCheckBox
	resumeOnApply  *qt6.QCheckBox
	idleApply      *qt6.QCheckBox
	idleTimer      *qt6.QTimer
	startupStatus  *qt6.QComboBox
	startupTimer   *qt6.QComboBox
	igdbID         *qt6.QLineEdit
	igdbSecret     *qt6.QLineEdit
	igdbStatus     *qt6.QLabel
	igdbTestGen    int
	dataCombo      *qt6.QComboBox
	dataBtn        *qt6.QPushButton
	back           *qt6.QPushButton
	helpBtns       []*qt6.QToolButton
	aboutTable     *qt6.QTableWidget
}
