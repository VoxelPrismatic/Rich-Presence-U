package ui

import (
	"github.com/mappu/miqt/qt6"
	"github.com/voxelprismatic/richpresenceu/nso"
)

func (a *App) localizationGroup() *qt6.QGroupBox {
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
	box, form := formGroup(a.tr.T("SETTINGS_LOCALIZATION"))
	addFormRow(form, 0, a.tr.T("LANGUAGE_TITLE"), a.settingsUI.lang.QWidget, nil)
	addFormRow(form, 1, a.tr.T("REGION_TITLE"), a.settingsUI.region.QWidget, nil)
	return box
}
