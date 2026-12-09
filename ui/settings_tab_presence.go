package ui

import "github.com/mappu/miqt/qt6"

func (a *App) buildApplicationTab() *qt6.QVBoxLayout {
	_, lay := newSettingsPane(a.tr.T("SETTINGS_PRESENCE"))
	lay.AddWidget(responsiveGroups([]*qt6.QGroupBox{
		a.generalGroup(),
		a.localizationGroup(),
	}, false))
	lay.AddWidget(responsiveGroups([]*qt6.QGroupBox{
		a.autoApplyGroup(),
		a.applyBehaviorGroup(),
		a.startupPresetsGroup(),
	}, false))
	return lay
}

func (a *App) generalGroup() *qt6.QGroupBox {
	box, form := formGroup(a.tr.T("SETTINGS_GENERAL"))
	addFormRow(form, 0, a.tr.T("AUTOCONNECT_TITLE"), a.autoConnectControl(), a.settingsUI.autoConnHelp)
	addFormRow(form, 1, a.tr.T("KEEPON_TITLE"), a.keepOnControl(), a.helpButton(a.tr.T("KEEPON_HINT")))
	addFormRow(form, 2, a.tr.T("DEBUG_TITLE"), a.debugControl(), a.helpButton(a.tr.T("DEBUG_HINT")))
	addFormRow(form, 3, a.tr.T("DATA_TITLE"), a.dataControl(), a.helpButton(a.tr.T("DATA_HINT")))
	return box
}

func (a *App) autoConnectControl() *qt6.QWidget {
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
	return a.settingsUI.autoConn.QWidget
}

func (a *App) keepOnControl() *qt6.QWidget {
	a.settingsUI.keepOn = qt6.NewQCheckBox2()
	a.settingsUI.keepOn.OnToggled(func(on bool) {
		if !a.silent {
			a.settings.KeepOn = on
			a.refreshScreensaver()
		}
	})
	return a.settingsUI.keepOn.QWidget
}

func (a *App) debugControl() *qt6.QWidget {
	a.settingsUI.debugOn = qt6.NewQCheckBox2()
	a.settingsUI.debugOn.OnToggled(func(on bool) {
		if !a.silent {
			a.settings.DebugLog = on
			a.log.SetEnabled(on)
		}
	})
	return a.settingsUI.debugOn.QWidget
}

func (a *App) dataControl() *qt6.QWidget {
	wrap := qt6.NewQWidget2()
	row := qt6.NewQHBoxLayout(wrap)
	row.SetContentsMargins(0, 0, 0, 0)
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
	row.AddWidget(a.settingsUI.dataCombo.QWidget)
	row.AddWidget(a.settingsUI.dataBtn.QWidget)
	row.AddStretch()
	return wrap
}

func (a *App) autoApplyGroup() *qt6.QGroupBox {
	a.settingsUI.applyStartup = qt6.NewQCheckBox2()
	a.settingsUI.applyReconnect = qt6.NewQCheckBox2()
	a.settingsUI.idleApply = qt6.NewQCheckBox2()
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
	box, form := formGroup(a.tr.T("AUTO_APPLY"))
	addFormRow(form, 0, a.tr.T("AUTO_APPLY_STARTUP"), a.settingsUI.applyStartup.QWidget, a.helpButton(a.tr.T("AUTO_APPLY_STARTUP_HINT")))
	addFormRow(form, 1, a.tr.T("AUTO_APPLY_RECONNECT"), a.settingsUI.applyReconnect.QWidget, a.helpButton(a.tr.T("AUTO_APPLY_RECONNECT_HINT")))
	addFormRow(form, 2, a.tr.T("AUTO_APPLY_IDLE"), a.settingsUI.idleApply.QWidget, a.helpButton(a.tr.T("AUTO_APPLY_IDLE_HINT")))
	return box
}

func (a *App) applyBehaviorGroup() *qt6.QGroupBox {
	a.settingsUI.resumeOnApply = qt6.NewQCheckBox2()
	a.settingsUI.autoUnhide = qt6.NewQCheckBox2()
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
	box, form := formGroup(a.tr.T("APPLY_BEHAVIOR"))
	addFormRow(form, 0, a.tr.T("APPLY_RESUME_TIMER"), a.settingsUI.resumeOnApply.QWidget, a.spacerHelpButton())
	addFormRow(form, 1, a.tr.T("APPLY_UNHIDE"), a.settingsUI.autoUnhide.QWidget, a.spacerHelpButton())
	return box
}

func (a *App) startupPresetsGroup() *qt6.QGroupBox {
	a.settingsUI.startupStatus = startupCombo([]startupItem{
		{a.tr.T("STARTUP_STATUS_SHOWN"), "shown"},
		{a.tr.T("STARTUP_STATUS_HIDDEN"), "hidden"},
		{a.tr.T("STARTUP_STATUS_PREVIOUS"), "previous"},
	}, func(value string) {
		if !a.silent {
			a.settings.StartupStatus = value
		}
	})
	a.settingsUI.startupTimer = startupCombo([]startupItem{
		{a.tr.T("STARTUP_TIMER_RUNNING"), "running"},
		{a.tr.T("STARTUP_TIMER_PAUSED"), "paused"},
		{a.tr.T("STARTUP_TIMER_PREVIOUS"), "previous"},
	}, func(value string) {
		if !a.silent {
			a.settings.StartupTimer = value
		}
	})
	box, form := formGroup(a.tr.T("STARTUP_PRESETS"))
	addFormRow(form, 0, a.tr.T("STARTUP_STATUS"), a.settingsUI.startupStatus.QWidget, nil)
	addFormRow(form, 1, a.tr.T("STARTUP_TIMER"), a.settingsUI.startupTimer.QWidget, nil)
	return box
}

type startupItem struct {
	label string
	value string
}

func startupCombo(items []startupItem, onChange func(string)) *qt6.QComboBox {
	combo := qt6.NewQComboBox2()
	for _, item := range items {
		combo.AddItem3(item.label, qt6.NewQVariant11(item.value))
	}
	combo.OnCurrentIndexChanged(func(i int) {
		onChange(combo.ItemData(i).ToString())
	})
	return combo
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

func formGroup(title string) (*qt6.QGroupBox, *qt6.QGridLayout) {
	box := qt6.NewQGroupBox3(title)
	lay := qt6.NewQVBoxLayout(box.QWidget)
	lay.SetContentsMargins(8, 12, 8, 8)
	return box, settingsForm(lay)
}

// groupSideBySide reports that a row fits beside itself in the scroll area.
func groupSideBySide(width, needed int) bool {
	return needed > 0 && width > needed
}

func groupRowGap(gapAbove bool) int {
	if gapAbove {
		return 8
	}
	return 0
}

type ReflowTarget struct {
	scrollArea *qt6.QScrollArea
	groups     []*ReflowGroup
}

type ReflowGroup struct {
	boxes    []*qt6.QGroupBox
	layout   *qt6.QBoxLayout
	minWidth int
}

var reflowTargets = []*ReflowTarget{}

func responsiveGroups(boxes []*qt6.QGroupBox, gapAbove bool) *qt6.QWidget {
	host := qt6.NewQWidget2()
	lay := qt6.NewQBoxLayout(qt6.QBoxLayout__TopToBottom)
	host.SetLayout(lay.QLayout)
	top := 0
	if gapAbove {
		top = 8
	}

	lay.SetContentsMargins(0, top, 0, 0)
	lay.SetSpacing(8)
	for _, box := range boxes {
		lay.AddWidget(box.QWidget)
	}
	bound := false
	host.OnResizeEvent(func(super func(event *qt6.QResizeEvent), event *qt6.QResizeEvent) {
		super(event)

		if bound {
			return
		}
		bound = true
		parent := host
		for !parent.Inherits("QScrollArea") {
			parent = parent.ParentWidget()
		}
		scrollArea := qt6.UnsafeNewQScrollArea(parent.UnsafePointer())

		var reflowTarget *ReflowTarget
		for _, t := range reflowTargets {
			if t.scrollArea.UnsafePointer() == scrollArea.UnsafePointer() {
				reflowTarget = t
				break
			}
		}

		if reflowTarget != nil {
			reflowTarget.groups = append(reflowTarget.groups, &ReflowGroup{boxes, lay, 0})
			reflow(scrollArea)
			return
		}
		reflowTarget = &ReflowTarget{
			scrollArea: scrollArea,
			groups:     []*ReflowGroup{{boxes, lay, 0}},
		}
		reflowTargets = append(reflowTargets, reflowTarget)

		scrollArea.OnResizeEvent(func(super func(param1 *qt6.QResizeEvent), param1 *qt6.QResizeEvent) {
			super(param1)

			reflow(scrollArea)
		})

	})
	return host
}

func reflow(scrollArea *qt6.QScrollArea) {
	for _, target := range reflowTargets {
		if target.scrollArea.UnsafePointer() != scrollArea.UnsafePointer() {
			continue
		}

		hbar := target.scrollArea.HorizontalScrollBar()
		vbar := target.scrollArea.VerticalScrollBar()
		visible := hbar.IsVisible()
		pad := vbar.Width() + 32
		width := target.scrollArea.Width()

		for _, group := range target.groups {
			want := qt6.QBoxLayout__TopToBottom
			if !visible {
				if groupSideBySide(width, group.minWidth+pad) {
					want = qt6.QBoxLayout__LeftToRight
				}
			} else {
				group.minWidth = width
			}
			if group.layout.Direction() != want {
				group.layout.SetDirection(want)
				reflow(scrollArea)
				return
			}
		}
	}

}
