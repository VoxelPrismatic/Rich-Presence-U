package ui

import (
	"fmt"

	"github.com/mappu/miqt/qt6"
	"github.com/voxelprismatic/richpresenceu/svc"
)

func (a *App) buildSettings() *qt6.QWidget {
	page := qt6.NewQWidget2()
	box := qt6.NewQVBoxLayout(page)
	box.SetContentsMargins(16, 12, 16, 12)

	head := qt6.NewQHBoxLayout2()
	back := qt6.NewQPushButton4(iconNamed("go-previous", "go-previous"), a.tr.T("SETTINGS_BACK"))
	a.settingsUI.back = back
	back.OnClicked(func() { a.stack.SetCurrentIndex(0) })
	head.AddWidget(back.QWidget)
	head.AddStretch()
	box.AddLayout(head.QLayout)

	appLay := a.buildApplicationTab()
	igdbLay := a.buildSearchTab()

	_, creditsLay := newSettingsPane(a.tr.T("ABOUT_CREDITS"))
	creditsLay.AddWidget(a.buildAboutTable())

	appLay.AddStretch()
	igdbLay.AddStretch()
	creditsLay.AddStretch()

	names := []string{
		a.tr.T("SETTINGS_PRESENCE"),
		a.tr.T("SETTINGS_GAME_SEARCH"),
		a.tr.T("ABOUT_CREDITS"),
	}
	panes := []*qt6.QVBoxLayout{appLay, igdbLay, creditsLay}
	list := qt6.NewQListWidget2()
	list.SetFixedWidth(220)
	list.SetHorizontalScrollBarPolicy(qt6.ScrollBarAlwaysOff)
	list.SetSizePolicy2(qt6.QSizePolicy__Fixed, qt6.QSizePolicy__Expanding)
	pages := qt6.NewQStackedWidget2()
	for i, name := range names {
		list.AddItem(name)
		pages.AddWidget(settingsScroll(panes[i]).QWidget)
	}
	list.SetCurrentRow(0)
	list.OnCurrentRowChanged(func(row int) {
		if row >= 0 {
			pages.SetCurrentIndex(row)
		}
	})

	split := qt6.NewQHBoxLayout2()
	split.SetContentsMargins(0, 0, 0, 0)
	split.SetSpacing(12)
	split.AddWidget(list.QWidget)
	split.AddWidget2(pages.QWidget, 1)
	box.AddLayout2(split.QLayout, 1)

	a.fillAboutLinks()
	return page
}

func newSettingsPane(title string) (*qt6.QWidget, *qt6.QVBoxLayout) {
	w := qt6.NewQWidget2()
	lay := qt6.NewQVBoxLayout(w)
	lay.SetContentsMargins(12, 4, 8, 8)
	lay.SetSpacing(8)
	head := qt6.NewQLabel3(title)
	setBigFont(head.QWidget, 2)
	lay.AddWidget(head.QWidget)
	return w, lay
}

func settingsForm(parent *qt6.QVBoxLayout) *qt6.QGridLayout {
	g := newFormGrid(nil)
	parent.AddLayout(g.QLayout)
	return g
}

func settingsScroll(lay *qt6.QVBoxLayout) *qt6.QScrollArea {
	scroll := qt6.NewQScrollArea2()
	scroll.SetWidgetResizable(true)
	scroll.SetFrameShape(qt6.QFrame__NoFrame)
	scroll.SetWidget(lay.ParentWidget())
	return scroll
}

func (a *App) buildAboutTable() *qt6.QWidget {
	t := qt6.NewQTableWidget3(4, 2)
	a.settingsUI.aboutTable = t
	t.SetShowGrid(true)
	t.SetFocusPolicy(qt6.NoFocus)
	t.SetSelectionMode(qt6.QAbstractItemView__NoSelection)
	t.SetEditTriggers(qt6.QAbstractItemView__NoEditTriggers)
	t.SetHorizontalScrollBarPolicy(qt6.ScrollBarAlwaysOff)
	t.SetVerticalScrollBarPolicy(qt6.ScrollBarAlwaysOff)
	t.VerticalHeader().Hide()
	t.HorizontalHeader().Hide()
	t.HorizontalHeader().SetSectionResizeMode2(0, qt6.QHeaderView__ResizeToContents)
	t.HorizontalHeader().SetSectionResizeMode2(1, qt6.QHeaderView__Stretch)
	t.SetSizePolicy2(qt6.QSizePolicy__Expanding, qt6.QSizePolicy__Minimum)
	return t.QWidget
}

func aboutKey(text string) *qt6.QTableWidgetItem {
	it := qt6.NewQTableWidgetItem2(text)
	it.SetFlags(qt6.ItemIsEnabled)
	return it
}

func aboutLink(text, url string) *qt6.QLabel {
	l := linkLabel(fmt.Sprintf(`<a href="%s">%s</a>`, url, text))
	l.SetMargin(4)
	return l
}

func (a *App) fillAboutLinks() {
	t := a.settingsUI.aboutTable
	if t == nil {
		return
	}
	meta := a.nso.Meta
	home := meta.Home
	if home == "" {
		home = "https://ninstars.blogspot.com/rpc"
	}
	changelog := meta.BinURL
	if changelog == "" {
		changelog = home
	}

	t.ClearContents()
	t.SetItem(0, 0, aboutKey(a.tr.T("ABOUT_VERSION")))
	t.SetCellWidget(0, 1, aboutLink(svc.VERSION, changelog).QWidget)

	t.SetItem(1, 0, aboutKey(a.tr.T("ABOUT_INFO")))
	t.SetCellWidget(1, 1, aboutLink(a.tr.T("ABOUT_BLOG"), home).QWidget)

	t.SetItem(2, 0, aboutKey(a.tr.T("ABOUT_CORE")))
	t.SetCellWidget(2, 1, aboutLink("NinStar", "https://github.com/ninstar/Rich-Presence-U").QWidget)

	t.SetItem(3, 0, aboutKey(a.tr.T("ABOUT_QT")))
	t.SetCellWidget(3, 1, aboutLink("VoxelPrismatic", "https://github.com/VoxelPrismatic/Rich-Presence-U").QWidget)

	t.ResizeRowsToContents()
	t.ResizeColumnToContents(0)
	h := t.FrameWidth() * 2
	for i := 0; i < t.RowCount(); i++ {
		h += t.RowHeight(i)
	}
	t.SetFixedHeight(h + 2)
}

func (a *App) loadSettingsIntoUI() {
	a.silent = true
	a.selectComboData(a.settingsUI.lang, a.settings.Language)
	a.selectComboData(a.settingsUI.region, string(a.settings.Region))
	a.selectComboData(a.settingsUI.autoConn, string(a.settings.AutoConnect))
	a.settingsUI.keepOn.SetChecked(a.settings.KeepOn)
	a.settingsUI.debugOn.SetChecked(a.settings.DebugLog)
	if a.settingsUI.applyStartup != nil {
		a.settingsUI.applyStartup.SetChecked(a.settings.ApplyOnStartup)
	}
	if a.settingsUI.applyReconnect != nil {
		a.settingsUI.applyReconnect.SetChecked(a.settings.AutoApply)
	}
	if a.settingsUI.idleApply != nil {
		a.settingsUI.idleApply.SetChecked(a.settings.IdleApply)
	}
	if a.settingsUI.resumeOnApply != nil {
		a.settingsUI.resumeOnApply.SetChecked(a.settings.ResumeOnApply)
	}
	if a.settingsUI.autoUnhide != nil {
		a.settingsUI.autoUnhide.SetChecked(a.settings.AutoUnhide)
	}
	if a.settingsUI.startupStatus != nil {
		a.selectComboData(a.settingsUI.startupStatus, startupChoice(a.settings.StartupStatus))
	}
	if a.settingsUI.startupTimer != nil {
		a.selectComboData(a.settingsUI.startupTimer, startupChoice(a.settings.StartupTimer))
	}
	a.refreshAutoConnectHint()
	if a.settingsUI.igdbID != nil {
		a.settingsUI.igdbID.SetText(a.settings.IGDBClientID)
	}
	if a.settingsUI.igdbSecret != nil {
		a.settingsUI.igdbSecret.SetText(a.settings.IGDBClientSecret)
	}
	a.silent = false
}
