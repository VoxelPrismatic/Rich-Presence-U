package ui

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"log"
	"strings"

	"github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"
	"github.com/voxelprismatic/richpresenceu/discord"
	"github.com/voxelprismatic/richpresenceu/igdb"
	"github.com/voxelprismatic/richpresenceu/nso"
)

type App struct {
	tr       *i18n
	log      logger
	nso      *nso.Client
	igdbAPI  *igdb.Client
	rpc      *discord.Client
	settings Settings
	systems  map[string]*SystemState
	clk      playClock
	session  discordSession
	opened   bool
	busy     bool
	silent   bool
	inhibit  inhibitor

	win   *qt6.QMainWindow
	stack *qt6.QStackedWidget
	main  mainWidgets
	plat  platformPicker
	game  gamePicker
	party partyWidgets
	idTag tagWidgets
	bar   presenceBar

	settingsUI settingsWidgets
	idle       idleApply
	search     gameSearch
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
	return a.session.appliedBody != "" && a.fingerprintBody() == a.session.appliedBody
}

func (a *App) statusApplied() bool {
	if a.fingerprint() == a.session.applied {
		return true
	}
	return a.settings.view().Paused && a.clockStatusApplied()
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
	on := a.settings.KeepOn && a.settings.view().Shown && a.rpc.Connected() && a.session.built != nil
	a.inhibit.Set(on)
}

func (a *App) loadCover() {
	game, ok := a.currentGame()
	if !ok {
		a.main.cover.SetPixmap(qt6.NewQPixmap())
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
				a.main.cover.SetPixmap(qt6.NewQPixmap())
				return
			}
			pix := qt6.NewQPixmap4(path)
			if pix.IsNull() {
				return
			}
			a.main.cover.SetPixmap(maskPixmap(pix, coverSize, 8))
		})
	}()
}
