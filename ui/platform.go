package ui

import (
	"fmt"
	"strings"

	"github.com/mappu/miqt/qt6"
	"github.com/voxelprismatic/richpresenceu/igdb"
	"github.com/voxelprismatic/richpresenceu/nso"
)

const (
	chevron          = "  ›  "
	platShadowPad    = 16
	platRowPad       = 5
	platArrowSlot    = 22
	platCornerRadius = 4
)

func (a *App) setupPlatformSelector() {
	a.plat.model = newPlatformModel(a.main.system.QObject)
	a.main.system.SetToolTip(a.tr.T("GAME_SYSTEM"))
	a.main.system.SetSizeAdjustPolicy(qt6.QComboBox__AdjustToMinimumContentsLengthWithIcon)
	a.main.system.SetMinimumContentsLength(12)
	a.main.system.SetMaxVisibleItems(1)
	a.main.system.OnShowPopup(func(func()) { a.showPlatPopup() })
	a.main.system.OnHidePopup(func(func()) {
		if a.plat.popup != nil && a.plat.popup.IsVisible() {
			a.plat.popup.Hide()
		}
	})
	a.main.system.OnWheelEvent(func(_ func(e *qt6.QWheelEvent), e *qt6.QWheelEvent) {
		e.Ignore()
	})
	a.buildPlatPopup()
	a.refreshPlatformButton()
}

func (a *App) buildPlatPopup() {
	pop := qt6.NewQWidget3(a.win.QWidget, qt6.Popup|qt6.FramelessWindowHint)
	pop.SetAttribute(qt6.WA_TranslucentBackground)
	outer := qt6.NewQVBoxLayout(pop)
	outer.SetContentsMargins(platShadowPad, platShadowPad, platShadowPad, platShadowPad)
	outer.SetSpacing(0)

	wrap := qt6.NewQWidget2()
	shadow := qt6.NewQGraphicsDropShadowEffect2(wrap.QObject)
	shadow.SetBlurRadius(24)
	shadow.SetOffset2(0, 4)
	shadow.SetColor(qt6.NewQColor11(0, 0, 0, 100))
	wrap.SetGraphicsEffect(shadow.QGraphicsEffect)
	outer.AddWidget(wrap)

	inner := qt6.NewQFrame2()
	inner.SetObjectName(*qt6.NewQAnyStringView3("platPanel"))
	inner.SetFrameShape(qt6.QFrame__NoFrame)
	inner.SetAutoFillBackground(true)
	inner.SetAttribute(qt6.WA_StyledBackground)
	inner.SetStyleSheet(fmt.Sprintf(
		"#platPanel { background-color: palette(window); border: 1px solid palette(mid); border-radius: %dpx; }",
		platCornerRadius,
	))
	wl := qt6.NewQVBoxLayout(wrap)
	wl.SetContentsMargins(0, 0, 0, 0)
	wl.AddWidget(inner.QWidget)

	box := qt6.NewQVBoxLayout(inner.QWidget)
	box.SetContentsMargins(4, 4, 4, 4)
	box.SetSpacing(0)

	header := qt6.NewQWidget2()
	header.SetObjectName(*qt6.NewQAnyStringView3("platHeader"))
	header.SetAutoFillBackground(true)
	header.SetStyleSheet("#platHeader { background-color: palette(window); border: none; }")
	hBox := qt6.NewQVBoxLayout(header)
	hBox.SetContentsMargins(0, 0, 0, 4)
	hBox.SetSpacing(4)

	head := qt6.NewQHBoxLayout2()
	head.SetContentsMargins(0, 0, 0, 0)
	back := qt6.NewQToolButton2()
	back.SetIcon(iconNamed("go-previous", "go-previous"))
	back.SetAutoRaise(true)
	back.SetToolButtonStyle(qt6.ToolButtonIconOnly)
	back.SetFocusPolicy(qt6.StrongFocus)
	back.SetStyleSheet("QToolButton { border: 1px solid transparent; background: transparent; border-radius: 4px; } QToolButton:hover:enabled { border: 1px solid palette(highlight); } QToolButton:pressed:enabled { border: 1px solid palette(highlight); background: palette(highlight); }")
	back.SetToolTip(a.tr.T("SETTINGS_BACK"))
	back.OnClicked(func() { a.platGoBack() })
	crumb := qt6.NewQLabel2()
	crumb.SetFrameShape(qt6.QFrame__NoFrame)
	head.AddWidget(back.QWidget)
	head.AddWidget2(crumb.QWidget, 1)
	hBox.AddLayout(head.QLayout)

	search := qt6.NewQLineEdit(header)
	search.SetPlaceholderText(a.tr.T("PLATFORM_SEARCH"))
	search.SetClearButtonEnabled(true)
	a.plat.find = search.AddAction2(iconFind(), qt6.QLineEdit__LeadingPosition)
	sp := search.Palette()
	sp.SetColor2(qt6.QPalette__Base, sp.ColorWithCr(qt6.QPalette__Base))
	search.SetPalette(sp)
	search.OnTextChanged(func(text string) { a.filterPlatSearch(text) })
	search.OnReturnPressed(func() { a.activatePlatCurrent() })
	search.OnKeyPressEvent(func(super func(param1 *qt6.QKeyEvent), param1 *qt6.QKeyEvent) {
		switch qt6.Key(param1.Key()) {
		case qt6.Key_Down:
			a.focusPlatList()
			param1.Accept()
			return
		case qt6.Key_Escape:
			if strings.TrimSpace(search.Text()) != "" {
				search.Clear()
				param1.Accept()
				return
			}
			if !a.platAtRoot() {
				a.platGoBack()
				param1.Accept()
				return
			}
			pop.Hide()
			param1.Accept()
			return
		}
		super(param1)
	})
	hBox.AddWidget(search.QWidget)
	box.AddWidget(header)

	list := qt6.NewQListView(inner.QWidget)
	list.SetModel(a.plat.model.QAbstractItemModel)
	list.SetEditTriggers(qt6.QAbstractItemView__NoEditTriggers)
	list.SetSelectionMode(qt6.QAbstractItemView__SingleSelection)
	list.SetUniformItemSizes(true)
	list.SetHorizontalScrollBarPolicy(qt6.ScrollBarAlwaysOff)
	list.SetFocusPolicy(qt6.StrongFocus)
	list.SetFrameShape(qt6.QFrame__NoFrame)
	list.SetIconSize(qt6.NewQSize2(16, 16))
	list.SetAutoFillBackground(true)
	list.SetStyleSheet("QListView, QListView::viewport { background-color: palette(base); border: none; } QListView::item { padding: 4px 5px; }")
	list.SetItemDelegate(newPlatRowDelegate(list.QObject).QAbstractItemDelegate)
	list.OnClicked(func(index *qt6.QModelIndex) { a.onPlatIndex(index) })
	list.OnActivated(func(index *qt6.QModelIndex) { a.onPlatIndex(index) })
	list.OnKeyPressEvent(func(super func(event *qt6.QKeyEvent), event *qt6.QKeyEvent) {
		switch qt6.Key(event.Key()) {
		case qt6.Key_Escape:
			if a.plat.searching {
				search.Clear()
				search.SetFocus()
				event.Accept()
				return
			}
			if a.platAtRoot() {
				pop.Hide()
				return
			}
			a.platGoBack()
			event.Accept()
			return
		case qt6.Key_Backspace:
			if a.plat.searching || a.platAtRoot() {
				super(event)
				return
			}
			a.platGoBack()
			event.Accept()
			return
		}
		super(event)
	})
	box.AddWidget(list.QWidget)

	a.plat.popup = pop
	a.plat.list = list
	a.plat.back = back
	a.plat.crumb = crumb
	a.plat.search = search
	a.plat.hits = qt6.NewQStandardItemModel3(pop.QObject)
}

func newPlatRowDelegate(parent *qt6.QObject) *qt6.QStyledItemDelegate {
	d := qt6.NewQStyledItemDelegate2(parent)
	d.OnPaint(func(super func(painter *qt6.QPainter, option *qt6.QStyleOptionViewItem, index *qt6.QModelIndex), painter *qt6.QPainter, option *qt6.QStyleOptionViewItem, index *qt6.QModelIndex) {
		orig := option.Rect()
		if platRowReserveArrow(index) && orig != nil {
			clipped := orig.Adjusted(0, 0, -platArrowSlot, 0)
			option.SetRect(*clipped)
			super(painter, option, index)
			if platRowHasArrow(index) {
				pix := iconGoNext().Pixmap2(16, 16)
				x := orig.Right() - 18
				y := orig.Center().Y() - 8
				painter.DrawPixmap9(x, y, pix)
			}
			return
		}
		super(painter, option, index)
	})
	d.OnSizeHint(func(super func(option *qt6.QStyleOptionViewItem, index *qt6.QModelIndex) *qt6.QSize, option *qt6.QStyleOptionViewItem, index *qt6.QModelIndex) *qt6.QSize {
		sz := super(option, index)
		if sz == nil {
			return qt6.NewQSize2(0, 24+platRowPad)
		}
		sz.SetHeight(sz.Height() + platRowPad)
		if platRowReserveArrow(index) {
			sz.SetWidth(sz.Width() + platArrowSlot)
		}
		return sz
	})
	return d
}

func platRowHasArrow(index *qt6.QModelIndex) bool {
	if index == nil || !index.IsValid() {
		return false
	}
	m := index.Model()
	return m != nil && m.HasChildren(index)
}

// platRowReserveArrow keeps a trailing slot on mixed pages (folders + leaves)
// so the highlight bar does not change width between rows.
func platRowReserveArrow(index *qt6.QModelIndex) bool {
	if platRowHasArrow(index) {
		return true
	}
	if index == nil || !index.IsValid() {
		return false
	}
	m := index.Model()
	if m == nil {
		return false
	}
	parent := m.Parent(index)
	n := m.RowCount(parent)
	for i := 0; i < n; i++ {
		if m.HasChildren(m.Index(i, 0, parent)) {
			return true
		}
	}
	return false
}

func (a *App) showPlatPopup() {
	if a.plat.popup == nil || a.main.system == nil {
		return
	}
	a.plat.hasSaved = false
	if a.plat.search != nil {
		a.plat.search.SetText("")
	}
	a.showPlatTree()
	a.sizePlatPopup()
	a.plat.popup.Show()
	if a.plat.search != nil {
		a.plat.search.SetFocus()
	}
}

func (a *App) showPlatTree() {
	a.plat.searching = false
	a.plat.list.SetModel(a.plat.model.QAbstractItemModel)
	if a.plat.hasSaved {
		a.plat.hasSaved = false
		if a.plat.savedRoot == 0 {
			a.plat.list.SetRootIndex(qt6.NewQModelIndex())
		} else {
			n := a.plat.model.nodes[a.plat.savedRoot]
			idx := a.plat.model.makeIndex(n.row, a.plat.savedRoot)
			a.plat.list.SetRootIndex(idx)
		}
		a.updatePlatHeader()
		a.sizePlatPopup()
		return
	}
	sel := a.plat.model.indexForSlug(a.settings.Platform)
	if sel != nil && sel.IsValid() {
		a.plat.list.SetRootIndex(a.plat.model.Parent(sel))
		a.plat.list.SetCurrentIndex(sel)
	} else {
		a.plat.list.SetRootIndex(qt6.NewQModelIndex())
	}
	a.updatePlatHeader()
	a.sizePlatPopup()
}

func (a *App) platAtRoot() bool {
	if a.plat.list == nil {
		return true
	}
	root := a.plat.list.RootIndex()
	return root == nil || !root.IsValid()
}

func (a *App) platGoBack() {
	if a.plat.searching {
		if a.plat.search != nil {
			a.plat.search.SetText("")
		}
		return
	}
	if a.platAtRoot() {
		return
	}
	parent := a.plat.model.Parent(a.plat.list.RootIndex())
	a.plat.list.SetRootIndex(parent)
	a.updatePlatHeader()
	a.sizePlatPopup()
	if a.plat.model.rowCount(parent) > 0 {
		a.plat.list.SetCurrentIndex(a.plat.model.index(0, 0, parent))
	}
}

func (a *App) updatePlatHeader() {
	if a.plat.back == nil || a.plat.crumb == nil {
		return
	}
	if a.plat.searching {
		a.plat.back.SetEnabled(true)
		a.plat.crumb.SetText(a.tr.T("PLATFORM_RESULTS"))
		return
	}
	root := a.plat.list.RootIndex()
	a.plat.back.SetEnabled(root != nil && root.IsValid())
	parts := a.plat.model.pathLabels(root)
	if len(parts) == 0 {
		a.plat.crumb.SetText(a.tr.T("GAME_SYSTEM"))
		return
	}
	a.plat.crumb.SetText(strings.Join(parts, chevron))
}

func (a *App) sizePlatPopup() {
	if a.plat.popup == nil || a.plat.list == nil {
		return
	}
	rows := 1
	if a.plat.searching && a.plat.hits != nil {
		rows = a.plat.hits.RowCount(qt6.NewQModelIndex())
	} else {
		rows = a.plat.model.rowCount(a.plat.list.RootIndex())
	}
	if rows < 1 {
		rows = 1
	}
	if rows > 12 {
		rows = 12
	}
	rowH := a.plat.list.SizeHintForRow(0)
	if rowH < 22 {
		rowH = 24 + platRowPad
	}
	head := 16
	if a.plat.back != nil {
		head += a.plat.back.SizeHint().Height()
	}
	if a.plat.search != nil {
		head += a.plat.search.SizeHint().Height()
	}
	w := max(240, a.main.system.Width())
	listH := rowH * rows
	a.plat.list.SetFixedHeight(listH)
	innerH := head + listH + 4
	a.plat.popup.SetFixedSize2(w+platShadowPad*2, innerH+platShadowPad*2)
	g := a.main.system.MapToGlobalWithQPoint(qt6.NewQPoint2(0, a.main.system.Height()))
	a.plat.popup.Move(g.X()-platShadowPad, g.Y()-platShadowPad)
}

func (a *App) onPlatIndex(index *qt6.QModelIndex) {
	if index == nil || !index.IsValid() {
		return
	}
	if a.plat.searching {
		slug := index.DataWithRole(int(qt6.UserRole)).ToString()
		p, ok := igdb.BySlug(slug)
		if !ok {
			return
		}
		a.pickPlatform(p)
		if a.plat.popup != nil {
			a.plat.popup.Hide()
		}
		return
	}
	n := a.plat.model.node(index)
	if n == nil {
		return
	}
	if leaf := a.plat.model.soleLeaf(n); leaf != nil {
		a.pickPlatform(leaf.platform)
		if a.plat.popup != nil {
			a.plat.popup.Hide()
		}
		return
	}
	if len(n.children) == 0 {
		return
	}
	a.plat.list.SetRootIndex(index)
	a.updatePlatHeader()
	a.sizePlatPopup()
	a.plat.list.SetCurrentIndex(a.plat.model.index(0, 0, index))
}

func (a *App) filterPlatSearch(text string) {
	if a.plat.list == nil || a.plat.model == nil {
		return
	}
	q := strings.TrimSpace(text)
	if q == "" {
		a.showPlatTree()
		return
	}
	if !a.plat.searching {
		a.plat.savedRoot = a.plat.model.nodeID(a.plat.list.RootIndex())
		a.plat.hasSaved = true
	}
	hits := igdb.Search(q)
	a.plat.searching = true
	a.plat.hits.Clear()
	for _, h := range hits {
		item := qt6.NewQStandardItem2(h.Label())
		item.SetEditable(false)
		item.SetData(qt6.NewQVariant11(h.Platform.Slug), int(qt6.UserRole))
		a.plat.hits.AppendRowWithItem(item)
	}
	a.plat.list.SetModel(a.plat.hits.QAbstractItemModel)
	if a.plat.hits.RowCount(qt6.NewQModelIndex()) > 0 {
		a.plat.list.SetCurrentIndex(a.plat.hits.Index(0, 0, qt6.NewQModelIndex()))
	}
	a.updatePlatHeader()
	a.sizePlatPopup()
}

func (a *App) focusPlatList() {
	if a.plat.list == nil {
		return
	}
	a.plat.list.SetFocus()
	cur := a.plat.list.CurrentIndex()
	if cur != nil && cur.IsValid() {
		return
	}
	model := a.plat.list.Model()
	if model == nil {
		return
	}
	first := model.Index(0, 0, a.plat.list.RootIndex())
	if first != nil && first.IsValid() {
		a.plat.list.SetCurrentIndex(first)
	}
}

func (a *App) activatePlatCurrent() {
	if a.plat.list == nil {
		return
	}
	a.onPlatIndex(a.plat.list.CurrentIndex())
}

func (a *App) pickPlatform(p igdb.Platform) {
	if p.Slug == "" && p.ID == 0 {
		return
	}
	if p.Slug == a.settings.Platform {
		a.refreshPlatformButton()
		return
	}
	a.noteClockDraft(a.sysKey(), a.sys().Game)
	a.settings.Platform = p.Slug
	if sys, ok := nso.ParseSystem(p.StoreCode()); ok {
		a.settings.System = sys
	} else {
		a.settings.System = ""
	}
	a.reloadSystem()
}

func (a *App) refreshPlatformButton() {
	if a.main.system == nil {
		return
	}
	name := a.platformDisplay()
	prev := a.silent
	a.silent = true
	if a.main.system.Count() == 0 {
		a.main.system.AddItem(name)
	} else {
		a.main.system.SetItemText(0, name)
	}
	a.main.system.SetCurrentIndex(0)
	a.silent = prev
}

func (a *App) platform() (igdb.Platform, bool) {
	if a.settings.Platform != "" {
		return igdb.BySlug(a.settings.Platform)
	}
	if slug := igdb.SlugForStoreCode(string(a.settings.System)); slug != "" {
		return igdb.BySlug(slug)
	}
	return igdb.Platform{}, false
}

func (a *App) platformDisplay() string {
	if p, ok := a.platform(); ok {
		return p.DisplayName()
	}
	if a.settings.System.Valid() {
		return a.settings.System.DisplayName()
	}
	return a.tr.T("GAME_SYSTEM")
}

// nsoSystem is the Nintendo title-database console used for eShop search.
// Only Switch consoles have an override; other picker entries return false.
func (a *App) nsoSystem() (nso.System, bool) {
	if p, ok := a.platform(); ok {
		sys, ok := nso.ParseSystem(p.StoreCode())
		return sys, ok
	}
	if a.settings.System.Valid() && (a.settings.System == nso.HAC || a.settings.System == nso.BEE) {
		return a.settings.System, true
	}
	return "", false
}

// catalogSystem is the games.db key for the selected console: eShop system
// for Switch, otherwise the IGDB platform slug.
func (a *App) catalogSystem() (nso.System, bool) {
	if sys, ok := a.nsoSystem(); ok {
		return sys, true
	}
	key := a.sysKey()
	if key == "" {
		return "", false
	}
	return nso.System(key), true
}

func (a *App) gameInfoURL() string {
	if _, store := a.nsoSystem(); store {
		if game, ok := a.currentGame(); ok {
			return game.Store(a.preferredRegion())
		}
		return ""
	}
	if game, ok := a.currentGame(); ok {
		if u := game.Store(a.preferredRegion()); u != "" {
			return u
		}
	}
	p, ok := a.platform()
	if !ok {
		return ""
	}
	title := strings.TrimSpace(a.title())
	if title == p.DisplayName() {
		title = ""
	}
	return igdb.GameSearchURL(title, p.ID)
}

func (a *App) discordSystem() nso.System {
	if sys, ok := a.nsoSystem(); ok {
		return sys
	}
	return a.settings.System
}

func (a *App) updateInfoButton() {
	if a.game.infoBtn == nil {
		return
	}
	_, store := a.nsoSystem()
	if a.game.region != nil {
		a.game.region.SetVisible(store)
	}
	if store {
		a.game.infoBtn.SetIcon(iconShop())
		shop := a.tr.T("SHOP_ESHOP")
		a.game.infoBtn.SetToolTip(fmt.Sprintf(a.tr.T("OPEN_SHOP_PAGE"), shop))
		u := ""
		if game, ok := a.currentGame(); ok {
			u = game.Store(a.preferredRegion())
		}
		a.game.infoBtn.SetEnabled(u != "")
		return
	}
	a.game.infoBtn.SetIcon(iconIGDB())
	a.game.infoBtn.SetToolTip(a.tr.T("OPEN_IGDB_PAGE"))
	a.game.infoBtn.SetEnabled(a.gameInfoURL() != "")
}

func (a *App) openGameInfo() {
	openURL(a.gameInfoURL())
}

func openURL(u string) {
	if strings.TrimSpace(u) == "" {
		return
	}
	qt6.QDesktopServices_OpenUrl(qt6.NewQUrl3(u))
}
