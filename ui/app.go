package ui

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"log"
	"strings"
	"time"

	"github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"
	"github.com/voxelprismatic/richpresenceu/discord"
	"github.com/voxelprismatic/richpresenceu/igdb"
	"github.com/voxelprismatic/richpresenceu/nso"
)

type App struct {
	tr          *i18n
	log         logger
	nso         *nso.Client
	igdbAPI     *igdb.Client
	rpc         *discord.Client
	settings    Settings
	systems     map[string]*SystemState
	clk         playClock
	applied     string
	appliedBody string
	built       *discord.Activity
	// sessionApplied is the clean applied fingerprint from the last Discord
	// session. A disconnect clears applied, so this is what Auto apply uses
	// to put that same status back.
	sessionApplied string
	clockSync      bool
	clockDirty     bool
	clockFailed    bool
	clockFailStart int64
	clockFailEnd   int64
	clockSent      time.Time
	clockSentStart int64
	clockSentEnd   int64
	busy           bool
	silent         bool
	warnHide       bool
	inhibit        inhibitor

	win           *qt6.QMainWindow
	stack         *qt6.QStackedWidget
	cover         *qt6.QLabel
	system        *qt6.QComboBox
	platModel     *platformModel
	platPopup     *qt6.QWidget
	platList      *qt6.QListView
	platBack      *qt6.QToolButton
	platCrumb     *qt6.QLabel
	platSearch    *qt6.QLineEdit
	platHits      *qt6.QStandardItemModel
	platSearching bool
	platSavedRoot uintptr
	platHasSaved  bool
	game          *qt6.QComboBox
	region        *qt6.QComboBox
	infoBtn       *qt6.QPushButton
	desc          *qt6.QComboBox
	partyOn       *qt6.QCheckBox
	partyBox      *qt6.QWidget
	noParty       *qt6.QLabel
	partySize     *qt6.QSpinBox
	partyMax      *qt6.QSpinBox
	// appliedSys and appliedGame are the platform and title last sent to Discord.
	appliedSys    string
	appliedGame   string
	fcPrefix      *qt6.QLabel
	fcA, fcB, fcC *qt6.QLineEdit
	nnid          *qt6.QLineEdit
	nnidLabel     *qt6.QLabel
	fcRow         *qt6.QWidget
	nnidRow       *qt6.QWidget
	tagIcon       *qt6.QCheckBox
	preserve      *qt6.QCheckBox
	avatar        *qt6.QLabel
	userName      *qt6.QLabel
	userStatus    *qt6.QLabel
	applyBtn      *qt6.QPushButton
	pauseBtn      *qt6.QPushButton
	visBtn        *qt6.QPushButton
	cfgBtn        *qt6.QPushButton

	langCombo      *qt6.QComboBox
	prefRegion     *qt6.QComboBox
	autoConn       *qt6.QComboBox
	applyStartup   *qt6.QCheckBox
	applyReconnect *qt6.QCheckBox
	pollTimer      *qt6.QTimer
	polling        bool
	connectGen     int
	keepOn         *qt6.QCheckBox
	debugOn        *qt6.QCheckBox
	autoConnHelp   *qt6.QToolButton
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
	settingsBack   *qt6.QPushButton
	descIcon       *qt6.QLabel
	platFind       *qt6.QAction
	helpBtns       []*qt6.QToolButton
	aboutTable     *qt6.QTableWidget

	searchTimer     *qt6.QTimer
	searchHits      []nso.Game
	searchGen       int
	gameHighlight   string
	gameTyped       string
	gameNav         bool
	relayingGameKey bool
	thumbCancel     context.CancelFunc
	gameThumbs      map[string]*qt6.QPixmap
}

func (a *App) sysKey() string {
	if a.settings.Platform != "" {
		return a.settings.Platform
	}
	if slug := igdb.SlugForStoreCode(string(a.settings.System)); slug != "" {
		return slug
	}
	return "NS1"
}

func (a *App) sys() *SystemState {
	key := a.sysKey()
	st := a.systems[key]
	if st == nil {
		d := defaultSystem()
		st = &d
		a.systems[key] = st
	}
	return st
}

func (a *App) gameState() GameState {
	st := a.sys()
	g, ok := st.Library[st.Game]
	if !ok {
		g = defaultGame()
	}
	if g.Mode == "" {
		g.Mode = "empty"
	}
	if g.PartySize < 1 {
		g.PartySize = 1
	}
	if g.PartyMax < 1 {
		g.PartyMax = 1
	}
	return g
}

func (a *App) putGame(g GameState) {
	st := a.sys()
	if st.Library == nil {
		st.Library = map[string]GameState{}
	}
	if st.Game != "" {
		st.Library[st.Game] = g
	}
}

func (a *App) preferredRegion() nso.Region {
	g := a.gameState()
	if g.Region.Valid() {
		return g.Region
	}
	return a.settings.Region
}

func (a *App) currentGame() (nso.Game, bool) {
	st := a.sys()
	if st.Game == "" {
		return nso.Game{}, false
	}
	sys, ok := a.catalogSystem()
	if !ok {
		return nso.Game{}, false
	}
	return a.nso.Lookup(sys, st.Game)
}

func (a *App) title() string {
	g, ok := a.currentGame()
	if ok {
		return g.Title(a.preferredRegion())
	}
	return a.sys().Game
}

func (a *App) tag() string {
	st := a.sys()
	sys := a.settings.System
	if nsoSys, ok := a.nsoSystem(); ok {
		sys = nsoSys
	} else if a.wiiuTag() {
		sys = nso.WUP
	} else {
		sys = ""
	}
	log.Println("tag", sys, st.TagID, st.TagFC)
	return discord.FormatTag(string(sys), st.TagID, st.TagFC)
}

func (a *App) presence() discord.Presence {
	gstate := a.gameState()
	st := a.sys()
	p := discord.Presence{
		Title:     a.title(),
		Console:   a.platformDisplay(),
		ShowTag:   true,
		TagIcon:   st.TagIcon,
		Tag:       a.tag(),
		Party:     gstate.Party,
		PartySize: gstate.PartySize,
		PartyMax:  gstate.PartyMax,
	}
	p.Start, p.End = a.presenceTimestamps()
	switch gstate.Mode {
	case "custom":
		p.Description = gstate.Description
	case "friendcode":
		p.Description = ""
		p.TagIcon = false
		p.ShowTag = true
	case "empty":
		p.Description = ""
		p.ShowTag = st.TagIcon
	}
	if game, ok := a.currentGame(); ok {
		region := a.preferredRegion()
		p.CoverKey = a.nso.CoverKey(game, region)
	} else {
		p.CoverKey = "default"
	}
	if label, u := a.statusButton(); u != "" {
		p.Buttons = []discord.Button{{Label: label, URL: u}}
	}
	return p
}

func (a *App) statusButton() (label, u string) {
	if _, store := a.nsoSystem(); store {
		if game, ok := a.currentGame(); ok {
			if page := game.Store(a.preferredRegion()); page != "" {
				return a.tr.T("ESHOP_BUTTON"), page
			}
		}
		return "", ""
	}
	if strings.TrimSpace(a.title()) == "" {
		return "", ""
	}
	return a.tr.T("SEARCH_BUTTON_TEXT"), a.gameInfoURL()
}

func (a *App) presenceForPush() discord.Presence {
	return a.presence()
}

func (a *App) fingerprint() string {
	return a.hashPresence(a.presence())
}

func (a *App) fingerprintBody() string {
	p := a.presence()
	p.Start, p.End = 0, 0
	return a.hashPresence(p)
}

func (a *App) hashPresence(p discord.Presence) string {
	st := a.sys()
	raw, _ := json.Marshal([]any{a.settings.Platform, a.settings.System, st.Game, a.preferredRegion(), p, st.TagFC, st.TagID, st.TagIcon, a.gameState()})
	sum := sha1.Sum(raw)
	return hex.EncodeToString(sum[:])
}

// clockStatusApplied reports that the form matches the last status sent to
// Discord, ignoring the play-clock timestamps.
func (a *App) clockStatusApplied() bool {
	return a.appliedBody != "" && a.fingerprintBody() == a.appliedBody
}

func (a *App) statusApplied() bool {
	if a.fingerprint() == a.applied {
		return true
	}
	return a.settings.PauseTimer && a.clockStatusApplied()
}

func (a *App) persist() {
	_ = savePrefs(a.nso.ConfigDir, a.settings)
	if a.nso == nil {
		return
	}
	prefs, hist := platformsToRows(a.systems)
	_ = a.nso.SavePlatforms(prefs, hist)
}

func (a *App) rememberGame() {
	st := a.sys()
	if st.Game == "" {
		return
	}
	hist := make([]string, 0, len(st.History)+1)
	for _, id := range st.History {
		if id != st.Game {
			hist = append(hist, id)
		}
	}
	hist = append(hist, st.Game)
	if len(hist) > 8 {
		hist = hist[len(hist)-8:]
	}
	st.History = hist
}

func (a *App) debug(format string, args ...any) {
	a.log.Print(format, args...)
}

func (a *App) refreshScreensaver() {
	on := a.settings.KeepOn && a.settings.Activity && a.rpc.Connected() && a.built != nil
	a.inhibit.Set(on)
}

func (a *App) loadCover() {
	game, ok := a.currentGame()
	if !ok {
		a.cover.SetPixmap(qt6.NewQPixmap())
		return
	}
	id := game.ID
	region := a.preferredRegion()
	go func() {
		path, err := a.nso.CoverPath(context.Background(), game, region)
		mainthread.Start(func() {
			cur, _ := a.currentGame()
			if cur.ID != id {
				return
			}
			if err != nil {
				a.cover.SetPixmap(qt6.NewQPixmap())
				return
			}
			pix := qt6.NewQPixmap4(path)
			if pix.IsNull() {
				return
			}
			a.cover.SetPixmap(maskPixmap(pix, coverSize, 8))
		})
	}()
}
