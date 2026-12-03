package ui

import (
	"context"
	"strings"
	"time"

	"github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"
	"github.com/voxelprismatic/richpresenceu/igdb"
	"github.com/voxelprismatic/richpresenceu/locales"
)

func (a *App) buildSearchTab() *qt6.QVBoxLayout {
	_, lay := newSettingsPane(a.tr.T("SETTINGS_GAME_SEARCH"))
	intro := qt6.NewQLabel3(a.tr.T("IGDB_INTRO"))
	intro.SetWordWrap(true)
	lay.AddWidget(intro.QWidget)
	steps := linkLabel(locales.GameSearchInstructions(a.tr.T("IGDB_INSTRUCTIONS"), ""))
	steps.SetWordWrap(true)
	steps.SetAlignment(qt6.AlignLeft | qt6.AlignTop)
	lay.AddWidget(steps.QWidget)

	a.settingsUI.igdbID = qt6.NewQLineEdit2()
	a.settingsUI.igdbID.SetPlaceholderText(a.tr.T("IGDB_CLIENT_ID"))
	a.settingsUI.igdbID.OnEditingFinished(func() { a.saveIGDBCredentials() })
	a.settingsUI.igdbSecret = qt6.NewQLineEdit2()
	a.settingsUI.igdbSecret.SetPlaceholderText(a.tr.T("IGDB_CLIENT_SECRET"))
	a.settingsUI.igdbSecret.SetEchoMode(qt6.QLineEdit__Password)
	a.settingsUI.igdbSecret.OnEditingFinished(func() { a.saveIGDBCredentials() })
	lay.AddWidget(a.settingsUI.igdbID.QWidget)
	lay.AddWidget(a.settingsUI.igdbSecret.QWidget)

	row := qt6.NewQHBoxLayout2()
	row.SetContentsMargins(0, 0, 0, 0)
	testBtn := qt6.NewQPushButton3(a.tr.T("IGDB_TEST"))
	testBtn.OnClicked(func() { a.testIGDB() })
	a.settingsUI.igdbStatus = qt6.NewQLabel3(a.tr.T("IGDB_STATUS_UNTESTED"))
	row.AddWidget(testBtn.QWidget)
	row.AddWidget(a.settingsUI.igdbStatus.QWidget)
	row.AddStretch()
	lay.AddLayout(row.QLayout)
	return lay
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
