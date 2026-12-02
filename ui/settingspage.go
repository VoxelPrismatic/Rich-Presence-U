package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"
	"github.com/voxelprismatic/richpresenceu/igdb"
	"github.com/voxelprismatic/richpresenceu/locales"
	"github.com/voxelprismatic/richpresenceu/nso"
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

	_, locLay := newSettingsPane(a.tr.T("SETTINGS_LOCALIZATION"))
	locForm := settingsForm(locLay)
	a.settingsUI.lang = qt6.NewQComboBox2()
	a.settingsUI.lang.AddItem3(a.tr.T("LANGUAGE_AUTO"), qt6.NewQVariant11(""))
	for _, code := range localeCodes() {
		a.settingsUI.lang.AddItem3(localeNames[code], qt6.NewQVariant11(code))
	}
	a.settingsUI.lang.OnCurrentIndexChanged(func(i int) {
		if a.silent {
			return
		}
		a.settings.Language = a.settingsUI.lang.ItemData(i).ToString()
		a.tr.Set(a.settings.Language)
	})
	addFormRow(locForm, 0, a.tr.T("LANGUAGE_TITLE"), a.settingsUI.lang.QWidget, nil)

	a.settingsUI.region = qt6.NewQComboBox2()
	a.settingsUI.region.AddItem3(a.tr.T("REGION_US"), qt6.NewQVariant11("US"))
	a.settingsUI.region.AddItem3(a.tr.T("REGION_EU"), qt6.NewQVariant11("EU"))
	a.settingsUI.region.AddItem3(a.tr.T("REGION_JP"), qt6.NewQVariant11("JP"))
	a.settingsUI.region.OnCurrentIndexChanged(func(i int) {
		if a.silent {
			return
		}
		if r, ok := nso.ParseRegion(a.settingsUI.region.ItemData(i).ToString()); ok {
			a.settings.Region = r
			a.refillGameCombo()
			a.refreshGameUI()
			a.updateApply()
		}
	})
	addFormRow(locForm, 1, a.tr.T("REGION_TITLE"), a.settingsUI.region.QWidget, nil)

	_, presLay := newSettingsPane(a.tr.T("SETTINGS_PRESENCE"))
	presForm := settingsForm(presLay)
	a.settingsUI.autoConn = qt6.NewQComboBox2()
	addAutoConnectItem(a.settingsUI.autoConn, a.tr.T("AUTOCONNECT_NEVER"), string(connectNever), a.tr.T("AUTOCONNECT_HINT_NEVER"))
	addAutoConnectItem(a.settingsUI.autoConn, a.tr.T("AUTOCONNECT_STARTUP"), string(connectStartup), a.tr.T("AUTOCONNECT_HINT_STARTUP"))
	addAutoConnectItem(a.settingsUI.autoConn, a.tr.T("AUTOCONNECT_POLL"), string(connectPoll), a.tr.T("AUTOCONNECT_HINT_POLL"))
	if view := a.settingsUI.autoConn.View(); view != nil {
		view.SetMouseTracking(true)
	}
	a.settingsUI.autoConnHelp = a.helpButton("")
	a.settingsUI.autoConn.OnCurrentIndexChanged(func(i int) {
		a.refreshAutoConnectHint()
		if a.silent {
			return
		}
		a.settings.AutoConnect = connectMode(a.settingsUI.autoConn.ItemData(i).ToString())
		a.syncConnectPoll()
	})
	a.settingsUI.autoConn.OnHighlighted(func(i int) {
		if i < 0 {
			return
		}
		a.settingsUI.autoConn.SetToolTip(a.tr.T(autoConnectHint(connectMode(a.settingsUI.autoConn.ItemData(i).ToString()))))
	})
	a.settingsUI.autoConn.OnHidePopup(func(super func()) {
		super()
		a.refreshAutoConnectHint()
	})
	addFormRow(presForm, 0, a.tr.T("AUTOCONNECT_TITLE"), a.settingsUI.autoConn.QWidget, a.settingsUI.autoConnHelp)

	a.settingsUI.keepOn = qt6.NewQCheckBox2()
	a.settingsUI.keepOn.OnToggled(func(on bool) {
		if !a.silent {
			a.settings.KeepOn = on
			a.refreshScreensaver()
		}
	})
	addFormRow(presForm, 1, a.tr.T("KEEPON_TITLE"), a.settingsUI.keepOn.QWidget, a.helpButton(a.tr.T("KEEPON_HINT")))

	a.settingsUI.debugOn = qt6.NewQCheckBox2()
	a.settingsUI.debugOn.OnToggled(func(on bool) {
		if !a.silent {
			a.settings.DebugLog = on
			a.log.SetEnabled(on)
		}
	})
	addFormRow(presForm, 2, a.tr.T("DEBUG_TITLE"), a.settingsUI.debugOn.QWidget, a.helpButton(a.tr.T("DEBUG_HINT")))

	dataWrap := qt6.NewQWidget2()
	dw := qt6.NewQHBoxLayout(dataWrap)
	dw.SetContentsMargins(0, 0, 0, 0)
	a.settingsUI.dataCombo = qt6.NewQComboBox2()
	a.settingsUI.dataCombo.AddItem4(iconNamed("action-unavailable", "action-unavailable-symbolic"), a.tr.T("DATA_SELECT"), qt6.NewQVariant11(""))
	a.settingsUI.dataCombo.AddItem4(iconNamed("edit-clear-history", "edit-clear-history"), a.tr.T("RESET_CACHE_TITLE"), qt6.NewQVariant11("cache"))
	a.settingsUI.dataCombo.AddItem4(iconNamed("user-trash", "albumfolder-user-trash"), a.tr.T("RESET_ALL_TITLE"), qt6.NewQVariant11("all"))
	a.settingsUI.dataBtn = qt6.NewQPushButton2()
	a.settingsUI.dataBtn.SetIcon(iconNamed("action-unavailable", "action-unavailable-symbolic"))
	a.settingsUI.dataCombo.OnCurrentIndexChanged(func(i int) {
		a.settingsUI.dataBtn.SetIcon(a.settingsUI.dataCombo.ItemIcon(i))
	})
	a.settingsUI.dataBtn.OnClicked(func() { a.onDataAction() })
	dw.AddWidget(a.settingsUI.dataCombo.QWidget)
	dw.AddWidget(a.settingsUI.dataBtn.QWidget)
	dw.AddStretch()
	addFormRow(presForm, 3, a.tr.T("DATA_TITLE"), dataWrap, a.helpButton(a.tr.T("DATA_HINT")))

	presLay.AddWidget(hline().QWidget)

	a.settingsUI.applyStartup = qt6.NewQCheckBox4(a.tr.T("AUTO_APPLY_STARTUP"), nil)
	a.settingsUI.applyReconnect = qt6.NewQCheckBox4(a.tr.T("AUTO_APPLY_RECONNECT"), nil)
	a.settingsUI.idleApply = qt6.NewQCheckBox4(a.tr.T("AUTO_APPLY_IDLE"), nil)
	a.settingsUI.applyStartup.OnToggled(func(on bool) {
		if !a.silent {
			a.settings.ApplyOnStartup = on
		}
	})
	a.settingsUI.applyReconnect.OnToggled(func(on bool) {
		if !a.silent {
			a.settings.AutoApply = on
		}
	})
	a.settingsUI.idleApply.OnToggled(func(on bool) {
		if !a.silent {
			a.settings.IdleApply = on
			a.armIdleApply()
		}
	})
	addFormRow(presForm, 4, a.tr.T("AUTO_APPLY"), checkStack([]*qt6.QCheckBox{a.settingsUI.applyStartup, a.settingsUI.applyReconnect, a.settingsUI.idleApply}, []*qt6.QToolButton{
		a.helpButton(a.tr.T("AUTO_APPLY_STARTUP_HINT")),
		a.helpButton(a.tr.T("AUTO_APPLY_RECONNECT_HINT")),
		a.helpButton(a.tr.T("AUTO_APPLY_IDLE_HINT")),
	}), nil)

	a.settingsUI.resumeOnApply = qt6.NewQCheckBox4(a.tr.T("APPLY_RESUME_TIMER"), nil)
	a.settingsUI.autoUnhide = qt6.NewQCheckBox4(a.tr.T("APPLY_UNHIDE"), nil)
	a.settingsUI.resumeOnApply.OnToggled(func(on bool) {
		if !a.silent {
			a.settings.ResumeOnApply = on
		}
	})
	a.settingsUI.autoUnhide.OnToggled(func(on bool) {
		if !a.silent {
			a.settings.AutoUnhide = on
		}
	})
	addFormRow(presForm, 5, a.tr.T("APPLY_BEHAVIOR"), checkStack([]*qt6.QCheckBox{a.settingsUI.resumeOnApply, a.settingsUI.autoUnhide}, nil), nil)

	a.settingsUI.startupStatus = qt6.NewQComboBox2()
	a.settingsUI.startupStatus.AddItem3(a.tr.T("STARTUP_STATUS_SHOWN"), qt6.NewQVariant11("shown"))
	a.settingsUI.startupStatus.AddItem3(a.tr.T("STARTUP_STATUS_HIDDEN"), qt6.NewQVariant11("hidden"))
	a.settingsUI.startupStatus.AddItem3(a.tr.T("STARTUP_STATUS_PREVIOUS"), qt6.NewQVariant11("previous"))
	a.settingsUI.startupStatus.OnCurrentIndexChanged(func(i int) {
		if !a.silent {
			a.settings.StartupStatus = a.settingsUI.startupStatus.ItemData(i).ToString()
		}
	})
	a.settingsUI.startupTimer = qt6.NewQComboBox2()
	a.settingsUI.startupTimer.AddItem3(a.tr.T("STARTUP_TIMER_RUNNING"), qt6.NewQVariant11("running"))
	a.settingsUI.startupTimer.AddItem3(a.tr.T("STARTUP_TIMER_PAUSED"), qt6.NewQVariant11("paused"))
	a.settingsUI.startupTimer.AddItem3(a.tr.T("STARTUP_TIMER_PREVIOUS"), qt6.NewQVariant11("previous"))
	a.settingsUI.startupTimer.OnCurrentIndexChanged(func(i int) {
		if !a.silent {
			a.settings.StartupTimer = a.settingsUI.startupTimer.ItemData(i).ToString()
		}
	})
	addFormRow(presForm, 6, a.tr.T("STARTUP_PRESETS"), labeledControl(a.tr.T("STARTUP_STATUS"), a.settingsUI.startupStatus.QWidget, a.tr.T("STARTUP_TIMER"), a.settingsUI.startupTimer.QWidget), nil)

	_, igdbLay := newSettingsPane(a.tr.T("SETTINGS_GAME_SEARCH"))
	intro := qt6.NewQLabel3(a.tr.T("IGDB_INTRO"))
	intro.SetWordWrap(true)
	igdbLay.AddWidget(intro.QWidget)
	steps := linkLabel(locales.GameSearchInstructions(a.tr.T("IGDB_INSTRUCTIONS"), ""))
	steps.SetWordWrap(true)
	steps.SetAlignment(qt6.AlignLeft | qt6.AlignTop)
	igdbLay.AddWidget(steps.QWidget)
	a.settingsUI.igdbID = qt6.NewQLineEdit2()
	a.settingsUI.igdbID.SetPlaceholderText(a.tr.T("IGDB_CLIENT_ID"))
	a.settingsUI.igdbID.OnEditingFinished(func() { a.saveIGDBCredentials() })
	a.settingsUI.igdbSecret = qt6.NewQLineEdit2()
	a.settingsUI.igdbSecret.SetPlaceholderText(a.tr.T("IGDB_CLIENT_SECRET"))
	a.settingsUI.igdbSecret.SetEchoMode(qt6.QLineEdit__Password)
	a.settingsUI.igdbSecret.OnEditingFinished(func() { a.saveIGDBCredentials() })
	igdbLay.AddWidget(a.settingsUI.igdbID.QWidget)
	igdbLay.AddWidget(a.settingsUI.igdbSecret.QWidget)
	igdbBtns := qt6.NewQHBoxLayout2()
	igdbBtns.SetContentsMargins(0, 0, 0, 0)
	testBtn := qt6.NewQPushButton3(a.tr.T("IGDB_TEST"))
	testBtn.OnClicked(func() { a.testIGDB() })
	a.settingsUI.igdbStatus = qt6.NewQLabel3(a.tr.T("IGDB_STATUS_UNTESTED"))
	igdbBtns.AddWidget(testBtn.QWidget)
	igdbBtns.AddWidget(a.settingsUI.igdbStatus.QWidget)
	igdbBtns.AddStretch()
	igdbLay.AddLayout(igdbBtns.QLayout)

	_, creditsLay := newSettingsPane(a.tr.T("ABOUT_CREDITS"))
	creditsLay.AddWidget(a.buildAboutTable())

	locLay.AddStretch()
	presLay.AddStretch()
	igdbLay.AddStretch()
	creditsLay.AddStretch()

	names := []string{
		a.tr.T("SETTINGS_LOCALIZATION"),
		a.tr.T("SETTINGS_PRESENCE"),
		a.tr.T("SETTINGS_GAME_SEARCH"),
		a.tr.T("ABOUT_CREDITS"),
	}
	panes := []*qt6.QVBoxLayout{locLay, presLay, igdbLay, creditsLay}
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

func checkStack(boxes []*qt6.QCheckBox, helps []*qt6.QToolButton) *qt6.QWidget {
	wrap := qt6.NewQWidget2()
	lay := qt6.NewQVBoxLayout(wrap)
	lay.SetContentsMargins(0, 0, 0, 0)
	lay.SetSpacing(2)
	for i, box := range boxes {
		if helps == nil || helps[i] == nil {
			lay.AddWidget(box.QWidget)
			continue
		}
		row := qt6.NewQWidget2()
		rowLay := qt6.NewQHBoxLayout(row)
		rowLay.SetContentsMargins(0, 0, 0, 0)
		rowLay.SetSpacing(4)
		rowLay.AddWidget(box.QWidget)
		rowLay.AddWidget(helps[i].QWidget)
		rowLay.AddStretch()
		lay.AddWidget(row)
	}
	return wrap
}

func labeledControl(leftLabel string, left *qt6.QWidget, rightLabel string, right *qt6.QWidget) *qt6.QWidget {
	wrap := qt6.NewQWidget2()
	lay := qt6.NewQHBoxLayout(wrap)
	lay.SetContentsMargins(0, 0, 0, 0)
	lay.SetSpacing(8)
	leftText := qt6.NewQLabel3(leftLabel)
	rightText := qt6.NewQLabel3(rightLabel)
	lay.AddWidget(leftText.QWidget)
	lay.AddWidget(left)
	lay.AddWidget(rightText.QWidget)
	lay.AddWidget(right)
	lay.AddStretch()
	return wrap
}

func addAutoConnectItem(combo *qt6.QComboBox, label, value, hint string) {
	combo.AddItem3(label, qt6.NewQVariant11(value))
	combo.SetItemData2(combo.Count()-1, qt6.NewQVariant11(hint), int(qt6.ToolTipRole))
}

func (a *App) refreshAutoConnectHint() {
	if a.settingsUI.autoConn == nil {
		return
	}
	mode := connectMode(a.settingsUI.autoConn.ItemData(a.settingsUI.autoConn.CurrentIndex()).ToString())
	tip := a.tr.T(autoConnectHint(mode))
	a.settingsUI.autoConn.SetToolTip(tip)
	if a.settingsUI.autoConnHelp != nil {
		a.settingsUI.autoConnHelp.SetToolTip(tip)
	}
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

func (a *App) saveIGDBCredentials() {
	if a.silent {
		return
	}
	id, secret := "", ""
	if a.settingsUI.igdbID != nil {
		id = strings.TrimSpace(a.settingsUI.igdbID.Text())
	}
	if a.settingsUI.igdbSecret != nil {
		secret = strings.TrimSpace(a.settingsUI.igdbSecret.Text())
	}
	if id == a.settings.IGDBClientID && secret == a.settings.IGDBClientSecret {
		return
	}
	a.settings.IGDBClientID = id
	a.settings.IGDBClientSecret = secret
	if a.igdbAPI != nil {
		a.igdbAPI.SetCredentials(id, secret)
	}
	a.setIGDBStatus(a.tr.T("IGDB_STATUS_UNTESTED"))
	a.persist()
}

func (a *App) setIGDBStatus(text string) {
	if a.settingsUI.igdbStatus != nil {
		a.settingsUI.igdbStatus.SetText(text)
	}
}

func (a *App) igdbFailText(err error) string {
	switch igdb.Classify(err) {
	case igdb.FailTimeout:
		return a.tr.T("IGDB_TEST_TIMEOUT")
	case igdb.FailUnauthorized:
		return a.tr.T("IGDB_TEST_UNAUTHORIZED")
	default:
		return a.tr.T("IGDB_TEST_FAIL")
	}
}

func (a *App) finishIGDBTest(err error) {
	if err == nil {
		a.setIGDBStatus(a.tr.T("IGDB_STATUS_OK"))
		return
	}
	a.debug("igdb ping: %v", err)
	a.setIGDBStatus(a.tr.T("IGDB_STATUS_FAIL"))
	qt6.QMessageBox_Warning(a.win.QWidget, a.tr.T("IGDB_TITLE"), popupText(a.igdbFailText(err)))
}

func (a *App) testIGDB() {
	a.saveIGDBCredentials()
	if a.igdbAPI == nil {
		a.finishIGDBTest(igdb.ErrNoCredentials)
		return
	}
	a.settingsUI.igdbTestGen++
	gen := a.settingsUI.igdbTestGen
	api := a.igdbAPI
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		err := api.Ping(ctx)
		mainthread.Start(func() {
			if gen != a.settingsUI.igdbTestGen {
				return
			}
			a.finishIGDBTest(err)
		})
	}()
}
