package ui

import (
	"strings"

	"github.com/mappu/miqt/qt6"
	"github.com/voxelprismatic/richpresenceu/nso"
)

func (a *App) buildWindow() {
	a.win = qt6.NewQMainWindow2()
	a.watchIconScheme()
	a.win.SetWindowTitle(a.tr.T("APP_TITLE"))
	a.win.SetMinimumSize2(480, 320)
	if a.settings.WindowW > 0 && a.settings.WindowH > 0 {
		a.win.Resize(a.settings.WindowW, a.settings.WindowH)
	}
	if a.settings.WindowX != 0 || a.settings.WindowY != 0 {
		a.win.Move(a.settings.WindowX, a.settings.WindowY)
	}

	a.stack = qt6.NewQStackedWidget2()
	a.stack.AddWidget(a.buildMain())
	a.stack.AddWidget(a.buildSettings())
	a.win.SetCentralWidget(a.stack.QWidget)

	a.win.OnCloseEvent(func(super func(event *qt6.QCloseEvent), event *qt6.QCloseEvent) {
		a.settings.WindowW = a.win.Width()
		a.settings.WindowH = a.win.Height()
		a.settings.WindowX = a.win.X()
		a.settings.WindowY = a.win.Y()
		a.persist()
		a.inhibit.Set(false)
		a.rpc.Close()
		super(event)
	})
}

func (a *App) buildMain() *qt6.QWidget {
	page := qt6.NewQWidget2()
	root := qt6.NewQVBoxLayout(page)
	root.SetContentsMargins(12, 12, 12, 12)

	scroll := qt6.NewQScrollArea2()
	scroll.SetWidgetResizable(true)
	scroll.SetFrameShape(qt6.QFrame__NoFrame)
	inner := qt6.NewQWidget2()
	box := qt6.NewQVBoxLayout(inner)
	box.SetContentsMargins(0, 0, 0, 0)
	box.AddWidget(a.buildPresence())
	box.AddSpacing(8)
	box.AddWidget(a.buildDetailsForm())
	box.AddStretch()
	scroll.SetWidget(inner)
	root.AddWidget2(scroll.QWidget, 1)
	root.AddWidget(hline().QWidget)
	root.AddWidget(a.buildBar())
	return page
}

func (a *App) buildGameRow() *qt6.QHBoxLayout {

	gameRow := qt6.NewQHBoxLayout2()
	a.game.combo = qt6.NewQComboBox2()
	a.game.combo.SetEditable(true)
	a.game.combo.SetInsertPolicy(qt6.QComboBox__NoInsert)
	a.game.combo.SetPlaceholderText(a.tr.T("GAME_HINT_TYPE"))
	a.game.combo.SetToolTip(a.tr.T("GAME_TITLE"))
	a.setupGameSearch()
	a.game.region = qt6.NewQComboBox2()
	a.game.region.AddItem3(a.tr.T("RENAME_DEFAULT"), qt6.NewQVariant11(""))
	a.game.region.AddItem3(a.tr.T("REGION_US"), qt6.NewQVariant11("US"))
	a.game.region.AddItem3(a.tr.T("REGION_EU"), qt6.NewQVariant11("EU"))
	a.game.region.AddItem3(a.tr.T("REGION_JP"), qt6.NewQVariant11("JP"))
	a.game.region.OnCurrentIndexChanged(func(index int) {
		if a.silent {
			return
		}
		data := a.game.region.ItemData(index).ToString()
		if game, ok := a.currentGame(); ok && data != "" {
			r, valid := nso.ParseRegion(data)
			if !valid || !game.HasTitle(r) {
				a.silent = true
				a.selectComboData(a.game.region, "")
				a.silent = false
				return
			}
		}
		g := a.gameState()
		g.Region, _ = nso.ParseRegion(data)
		a.putGame(g)
		a.refreshGameUI()
		a.updateApply()
	})
	a.game.infoBtn = qt6.NewQPushButton2()
	a.game.infoBtn.SetCursor(qt6.NewQCursor2(qt6.PointingHandCursor))
	a.game.infoBtn.OnClicked(func() { a.openGameInfo() })
	gameRow.AddWidget2(a.game.combo.QWidget, 1)
	gameRow.AddWidget(a.game.region.QWidget)
	gameRow.AddWidget(a.game.infoBtn.QWidget)

	return gameRow
}

func (a *App) buildDescRow() *qt6.QHBoxLayout {
	descRow := qt6.NewQHBoxLayout2()
	pub := qt6.NewQLabel2()
	pub.SetPixmap(iconPublic().Pixmap2(16, 16))
	a.game.descIcon = pub
	a.game.desc = qt6.NewQComboBox2()
	a.game.desc.SetToolTip(a.tr.T("SHORT_DESC"))
	a.game.desc.SetEditable(true)
	a.game.desc.SetInsertPolicy(qt6.QComboBox__NoInsert)
	a.game.desc.OnCurrentTextChanged(func(text string) {
		if a.silent {
			return
		}
		// Editing the line edit leaves the friend-code row selected, so compare text.
		g := applyDescriptionText(a.gameState(), text, a.friendCodeLabel())
		a.putGame(g)
		a.updateApply()
	})
	descRow.AddWidget(pub.QWidget)
	descRow.AddWidget2(a.game.desc.QWidget, 1)

	return descRow
}

func (a *App) buildPartyRow() *qt6.QHBoxLayout {
	partyRow := qt6.NewQHBoxLayout2()
	a.party.on = qt6.NewQCheckBox2()
	a.party.empty = qt6.NewQLabel3(a.tr.T("NO_PARTY"))
	a.party.box = qt6.NewQWidget2()
	pl := qt6.NewQHBoxLayout(a.party.box)
	pl.SetContentsMargins(0, 0, 0, 0)
	a.party.size = qt6.NewQSpinBox2()
	a.party.size.SetRange(1, 99)
	of := qt6.NewQLabel3(a.tr.T("PARTY_OF"))
	a.party.max = qt6.NewQSpinBox2()
	a.party.max.SetRange(1, 99)
	pl.AddWidget(a.party.size.QWidget)
	pl.AddWidget(of.QWidget)
	pl.AddWidget(a.party.max.QWidget)
	a.party.on.OnToggled(func(on bool) {
		if a.silent {
			return
		}
		g := a.gameState()
		g.Party = on
		a.putGame(g)
		a.party.empty.SetVisible(!on)
		a.party.box.SetVisible(on)
		a.updateApply()
	})
	a.party.size.OnValueChanged(func(v int) {
		if a.silent {
			return
		}
		g := a.gameState()
		g.PartySize = v
		if g.PartyMax < v {
			g.PartyMax = v
			a.silent = true
			a.party.max.SetValue(v)
			a.silent = false
		}
		a.putGame(g)
		a.updateApply()
	})
	a.party.max.OnValueChanged(func(v int) {
		if a.silent {
			return
		}
		g := a.gameState()
		g.PartyMax = v
		if g.PartySize > v {
			g.PartySize = v
			a.silent = true
			a.party.size.SetValue(v)
			a.silent = false
		}
		a.putGame(g)
		a.updateApply()
	})
	partyRow.AddWidget(a.party.on.QWidget)
	partyRow.AddWidget(a.party.empty.QWidget)
	partyRow.AddWidget(a.party.box)
	partyRow.AddStretch()
	return partyRow
}

func (a *App) buildPresence() *qt6.QWidget {
	card := qt6.NewQFrame2()
	card.SetFrameShape(qt6.QFrame__StyledPanel)
	lay := qt6.NewQHBoxLayout(card.QWidget)
	lay.SetContentsMargins(12, 12, 12, 12)

	a.main.cover = qt6.NewQLabel2()
	a.main.cover.SetFixedSize2(coverSize, coverSize)
	a.main.cover.SetScaledContents(true)
	a.main.cover.SetStyleSheet("background: rgba(0,0,0,40); border-radius: 8px;")
	lay.AddWidget3(a.main.cover.QWidget, 0, qt6.AlignTop)

	col := qt6.NewQVBoxLayout2()
	col.SetSpacing(8)

	sysRow := qt6.NewQHBoxLayout2()
	a.main.system = qt6.NewQComboBox2()
	a.setupPlatformSelector()
	sysRow.AddWidget(a.main.system.QWidget)
	col.AddLayout(sysRow.QLayout)

	gameRow := a.buildGameRow()
	col.AddLayout(gameRow.QLayout)

	descRow := a.buildDescRow()
	col.AddLayout(descRow.QLayout)

	partyRow := a.buildPartyRow()
	col.AddLayout(partyRow.QLayout)

	timeRow := a.buildClockRow()
	col.AddLayout(timeRow.QLayout)

	lay.AddLayout2(col.QLayout, 1)
	return card.QWidget
}

func (a *App) buildDetailsForm() *qt6.QWidget {
	wrap := qt6.NewQWidget2()
	box := qt6.NewQVBoxLayout(wrap)
	box.SetContentsMargins(0, 0, 0, 0)
	box.SetSpacing(6)

	a.idTag.fcRow = qt6.NewQWidget2()
	fcGrid := newFormGrid(a.idTag.fcRow)
	a.idTag.prefix = qt6.NewQLabel3("SW-")
	a.idTag.a = digitBox()
	a.idTag.b = digitBox()
	a.idTag.c = digitBox()
	fcCtl := qt6.NewQWidget2()
	fcLay := qt6.NewQHBoxLayout(fcCtl)
	fcLay.SetContentsMargins(0, 0, 0, 0)
	fcLay.AddWidget(a.idTag.prefix.QWidget)
	fcLay.AddWidget(a.idTag.a.QWidget)
	fcLay.AddWidget(qt6.NewQLabel3("-").QWidget)
	fcLay.AddWidget(a.idTag.b.QWidget)
	fcLay.AddWidget(qt6.NewQLabel3("-").QWidget)
	fcLay.AddWidget(a.idTag.c.QWidget)
	fcLay.AddStretch()
	a.idTag.a.OnTextChanged(func(text string) { a.onFCChanged(a.idTag.a, a.idTag.b, text) })
	a.idTag.b.OnTextChanged(func(text string) { a.onFCChanged(a.idTag.b, a.idTag.c, text) })
	a.idTag.c.OnTextChanged(func(text string) { a.onFCChanged(a.idTag.c, nil, text) })
	addFormRow(fcGrid, 0, a.tr.T("TAG_TITLE_FCID"), fcCtl, nil)
	box.AddWidget(a.idTag.fcRow)

	a.idTag.nnidRow = qt6.NewQWidget2()
	nnGrid := newFormGrid(a.idTag.nnidRow)
	a.idTag.nnid = qt6.NewQLineEdit2()
	a.idTag.nnid.SetMaximumWidth(220)
	a.idTag.nnid.OnTextChanged(func(text string) {
		if a.silent {
			return
		}
		a.sys().TagID = text
		a.fillDescOptions()
		a.updateApply()
	})
	a.idTag.nnidLabel = addFormRow(nnGrid, 0, a.tr.T("TAG_TITLE_FCID"), a.idTag.nnid.QWidget, nil)
	box.AddWidget(a.idTag.nnidRow)

	toggles := qt6.NewQWidget2()
	tg := newFormGrid(toggles)
	a.idTag.icon = qt6.NewQCheckBox2()
	a.idTag.icon.OnToggled(func(on bool) {
		if a.silent {
			return
		}
		a.sys().TagIcon = on
		a.updateApply()
	})
	addFormRow(tg, 0, a.tr.T("TAG_ICON_TITLE"), a.idTag.icon.QWidget, a.helpButton(a.tr.T("TAG_ICON_HINT")))
	a.idTag.preserve = qt6.NewQCheckBox2()
	a.idTag.preserve.OnToggled(func(on bool) {
		if a.silent {
			return
		}
		a.sys().TimePreserve = on
	})
	addFormRow(tg, 1, a.tr.T("PRESERVE_TIME_TITLE"), a.idTag.preserve.QWidget, a.helpButton(a.tr.T("PRESERVE_TIME_HINT")))
	box.AddWidget(toggles)
	return wrap
}

func (a *App) buildBar() *qt6.QWidget {
	bar := qt6.NewQWidget2()
	row := qt6.NewQHBoxLayout(bar)
	row.SetContentsMargins(0, 8, 0, 0)

	a.bar.avatar = qt6.NewQLabel2()
	a.bar.avatar.SetFixedSize2(32, 32)
	a.bar.avatar.SetScaledContents(true)
	a.bar.avatar.SetStyleSheet("background: transparent;")
	userCol := qt6.NewQVBoxLayout2()
	userCol.SetSpacing(0)
	a.bar.userName = qt6.NewQLabel3(a.tr.T("USER_DISCORD"))
	a.bar.userStatus = qt6.NewQLabel3(a.tr.T("USER_DISCONNECTED"))
	userCol.AddWidget(a.bar.userName.QWidget)
	userCol.AddWidget(a.bar.userStatus.QWidget)
	row.AddWidget(a.bar.avatar.QWidget)
	row.AddLayout(userCol.QLayout)
	row.AddStretch()

	a.bar.applyBtn = qt6.NewQPushButton2()
	a.bar.applyBtn.OnClicked(func() { a.onApply() })
	a.bar.pauseBtn = qt6.NewQPushButton2()
	a.bar.pauseBtn.SetCheckable(true)
	a.bar.pauseBtn.OnClicked(func() { a.onPauseTimer() })
	a.bar.visBtn = qt6.NewQPushButton2()
	a.bar.visBtn.SetCheckable(true)
	a.bar.visBtn.OnClicked(func() { a.onVisibility() })
	a.bar.cfgBtn = qt6.NewQPushButton2()
	a.bar.cfgBtn.SetIcon(iconNamed("configure", "configure"))
	a.bar.cfgBtn.SetToolTip(a.tr.T("CONFIGURE"))
	a.bar.cfgBtn.OnClicked(func() { a.stack.SetCurrentIndex(1) })
	row.AddWidget(a.bar.applyBtn.QWidget)
	row.AddWidget(a.bar.pauseBtn.QWidget)
	row.AddWidget(a.bar.visBtn.QWidget)
	row.AddWidget(a.bar.cfgBtn.QWidget)
	return bar
}

func digitBox() *qt6.QLineEdit {
	e := qt6.NewQLineEdit2()
	e.SetMaxLength(4)
	e.SetMaximumWidth(56)
	e.SetAlignment(qt6.AlignHCenter)
	e.SetPlaceholderText("0000")
	return e
}

func digitsOnly(s string, n int) string {
	out := make([]rune, 0, n)
	for _, r := range s {
		if r >= '0' && r <= '9' {
			out = append(out, r)
			if len(out) >= n {
				break
			}
		}
	}
	return string(out)
}

func (a *App) onFCChanged(cur, next *qt6.QLineEdit, text string) {
	cleaned := digitsOnly(text, 4)
	if cleaned != text {
		pos := cur.CursorPosition()
		cur.SetText(cleaned)
		if pos > len(cleaned) {
			pos = len(cleaned)
		}
		cur.SetCursorPosition(pos)
		return
	}
	if next != nil && len(text) >= 4 {
		next.SetFocus()
		next.SelectAll()
	}
	if a.silent {
		return
	}
	a.sys().TagFC = [3]string{a.idTag.a.Text(), a.idTag.b.Text(), a.idTag.c.Text()}
	a.fillDescOptions()
	a.updateApply()
}

func (a *App) selectComboData(c *qt6.QComboBox, data string) {
	for i := 0; i < c.Count(); i++ {
		if c.ItemData(i).ToString() == data {
			c.SetCurrentIndex(i)
			return
		}
	}
}

func setComboItemEnabled(combo *qt6.QComboBox, index int, on bool) {
	model := qt6.UnsafeNewQStandardItemModel(combo.Model().UnsafePointer())
	if model == nil {
		return
	}
	item := model.Item(index)
	if item != nil {
		item.SetEnabled(on)
	}
}

func (a *App) updateRegionItems() {
	game, ok := a.currentGame()
	a.game.region.SetEnabled(ok)
	for i := 0; i < a.game.region.Count(); i++ {
		data := a.game.region.ItemData(i).ToString()
		if data == "" {
			setComboItemEnabled(a.game.region, i, true)
			continue
		}
		r, valid := nso.ParseRegion(data)
		setComboItemEnabled(a.game.region, i, ok && valid && game.HasTitle(r))
	}
	if !ok {
		return
	}
	g := a.gameState()
	if g.Region.Valid() && !game.HasTitle(g.Region) {
		g.Region = ""
		a.putGame(g)
		prev := a.silent
		a.silent = true
		a.selectComboData(a.game.region, "")
		a.silent = prev
	}
}

func (a *App) switchFriendCode() bool {
	sys, ok := a.nsoSystem()
	return ok && (sys == nso.HAC || sys == nso.BEE)
}

func (a *App) wiiuTag() bool {
	p, ok := a.platform()
	return ok && p.Slug == "WiiU"
}

func (a *App) friendCodeLabel() string {
	if t := a.tag(); t != "" {
		return t
	}
	switch {
	case a.switchFriendCode():
		return a.tr.T("TAG_PLACEHOLDER_SW")
	case a.wiiuTag():
		return a.tr.T("TAG_PLACEHOLDER_NNID")
	default:
		return a.tr.T("TAG_TITLE_FCID")
	}
}

// applyDescriptionText sets friend-code mode only when text is the friend-code
// entry. Any other non-blank value is a custom description.
func applyDescriptionText(g GameState, text, friendLabel string) GameState {
	switch {
	case text == friendLabel:
		g.Mode = "friendcode"
	case strings.TrimSpace(text) == "":
		g.Mode = "empty"
		g.Description = ""
	default:
		g.Mode = "custom"
		g.Description = text
	}
	return g
}

func (a *App) fillDescOptions() {
	if a.game.desc == nil {
		return
	}
	a.silent = true
	defer func() { a.silent = false }()
	g := a.gameState()
	label := a.friendCodeLabel()
	a.game.desc.Clear()
	a.game.desc.AddItem3(label, qt6.NewQVariant11("{fc}"))
	if strings.TrimSpace(g.Description) != "" && g.Description != "{fc}" && g.Description != label {
		a.game.desc.AddItem(g.Description)
	}
	switch {
	case g.Mode == "friendcode":
		a.game.desc.SetCurrentIndex(0)
	case strings.TrimSpace(g.Description) != "":
		a.game.desc.SetCurrentText(g.Description)
	default:
		a.game.desc.SetCurrentText("")
	}
}

func (a *App) onGameTyped(text string) {
	prev := a.sys().Game
	pool := append([]nso.Game{}, a.search.hits...)
	if sys, ok := a.catalogSystem(); ok {
		pool = append(pool, a.nso.Games(sys)...)
	}
	g, ok := nso.Resolve(pool, text, a.settings.Region)
	id := text
	if ok {
		id = g.ID
	}
	if prev != id {
		a.noteClockDraft(a.sysKey(), prev)
	}
	a.sys().Game = id
	if prev != id {
		a.showClockForCurrent()
	}
	a.scheduleGameSearch()
	a.updateRegionItems()
	a.loadCover()
	a.updateApply()
}

func (a *App) setGameID(id string) {
	prev := a.sys().Game
	if prev != id {
		a.noteClockDraft(a.sysKey(), prev)
	}
	a.sys().Game = id
	a.refreshGameUI()
	if prev != id {
		a.showClockForCurrent()
	}
	a.updateApply()
}

func (a *App) reloadSystem() {
	a.silent = true
	a.refreshPlatformButton()
	st := a.sys()
	sw := a.switchFriendCode()
	a.idTag.fcRow.SetVisible(sw)
	a.idTag.nnidRow.SetVisible(!sw)
	a.idTag.prefix.SetVisible(sw)
	if a.idTag.nnidLabel != nil {
		if a.wiiuTag() {
			a.idTag.nnidLabel.SetText(a.tr.T("TAG_TITLE_NNID"))
		} else {
			a.idTag.nnidLabel.SetText(a.tr.T("TAG_TITLE_FCID"))
		}
	}
	id := st.TagID
	if strings.TrimSpace(id) == "" && !sw {
		id = joinTagFC(st.TagFC)
	}
	a.idTag.nnid.SetText(id)
	a.idTag.a.SetText(st.TagFC[0])
	a.idTag.b.SetText(st.TagFC[1])
	a.idTag.c.SetText(st.TagFC[2])
	a.idTag.icon.SetChecked(st.TagIcon)
	a.idTag.preserve.SetChecked(st.TimePreserve)
	a.silent = false
	a.refillGameCombo()
	a.refreshGameUI()
	a.updateInfoButton()
	a.updateApply()
	a.showClockForCurrent()
	a.updateElapsed()
}

func joinTagFC(fc [3]string) string {
	parts := make([]string, 0, 3)
	for _, p := range fc {
		p = strings.TrimSpace(p)
		if p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, "-")
}

func (a *App) refreshGameUI() {
	a.silent = true
	st := a.sys()
	g := a.gameState()
	if game, ok := a.currentGame(); ok {
		a.game.combo.SetCurrentText(game.Title(a.preferredRegion()))
	} else {
		a.game.combo.SetCurrentText(st.Game)
	}
	a.selectComboData(a.game.region, string(g.Region))
	a.updateRegionItems()
	a.fillDescOptions()
	a.party.on.SetChecked(g.Party)
	a.party.empty.SetVisible(!g.Party)
	a.party.box.SetVisible(g.Party)
	a.party.size.SetValue(g.PartySize)
	a.party.max.SetValue(g.PartyMax)
	a.silent = false
	a.loadCover()
	a.updateInfoButton()
}
