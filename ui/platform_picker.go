package ui

import "github.com/mappu/miqt/qt6"

// platformPicker is the custom popup that replaces the system combo list.
type platformPicker struct {
	model     *platformModel
	popup     *qt6.QWidget
	list      *qt6.QListView
	back      *qt6.QToolButton
	crumb     *qt6.QLabel
	search    *qt6.QLineEdit
	hits      *qt6.QStandardItemModel
	searching bool
	savedRoot uintptr
	hasSaved  bool
	find      *qt6.QAction
}
