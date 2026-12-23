package main

import (
	"regexp"
	"sync"
	"time"
	"unsafe"
)

// Islet updates itself from GitHub Releases: a check once a day (with a Windows
// notification when there is a new version) and "Check for updates…" in the menu.

const isletVersion = "1.3.3"

var (
	isletUpdMu   sync.Mutex
	isletUpd     UpdateInfo
	isletUpdBusy bool
	isletAsset   = regexp.MustCompile(`(?i)^Islet\.exe$`)
)

func (a *app) updateLoop() {
	cleanupOldUpdate()
	time.Sleep(45 * time.Second)
	told := ""
	for {
		info := checkForUpdate("Vakajank-cy/Islet-WinIsland", isletVersion, isletAsset)
		if info.Error == "" {
			isletUpdMu.Lock()
			isletUpd = info
			isletUpdMu.Unlock()
			if info.Newer && info.Latest != told {
				told = info.Latest
				a.notifyForce(appName, L("Yra nauja Islet versija: ")+info.Latest+L(". Atnaujinti: dešiniu pelės klavišu → Atnaujinti Islet."))
			}
		}
		time.Sleep(12 * time.Hour)
	}
}

func knownIsletUpdate() UpdateInfo {
	isletUpdMu.Lock()
	defer isletUpdMu.Unlock()
	return isletUpd
}

func askYesNo(text, title string) bool {
	r, _, _ := pMessageBoxW.Call(0, uintptr(unsafe.Pointer(utf16(text))), uintptr(unsafe.Pointer(utf16(title))), 0x4|0x40) // MB_YESNO | MB_ICONINFORMATION
	return r == 6 // IDYES
}

// checkUpdatesNow is the menu item: check, ask, then download, swap in and restart.
func (a *app) checkUpdatesNow() {
	isletUpdMu.Lock()
	if isletUpdBusy {
		isletUpdMu.Unlock()
		return
	}
	isletUpdBusy = true
	isletUpdMu.Unlock()
	defer func() { isletUpdMu.Lock(); isletUpdBusy = false; isletUpdMu.Unlock() }()

	info := checkForUpdate("Vakajank-cy/Islet-WinIsland", isletVersion, isletAsset)
	if info.Error != "" {
		messageBox(L("Nepavyko patikrinti atnaujinimų:\n")+info.Error, appName)
		return
	}
	isletUpdMu.Lock()
	isletUpd = info
	isletUpdMu.Unlock()
	if !info.Newer {
		messageBox(L("Turite naujausią Islet (")+info.Current+").", appName)
		return
	}
	text := L("Yra nauja Islet versija: ") + info.Latest + "\n" + L("Dabar turite ") + info.Current + "."
	if info.Notes != "" {
		text += "\n\n" + info.Notes
	}
	text += "\n\n" + L("Atsisiųsti ir įdiegti dabar? Islet pats paleis save iš naujo.")
	if !askYesNo(text, appName) {
		return
	}
	if info.Asset == "" {
		shellOpen(a.hwnd, info.Page)
		return
	}
	a.notifyForce(appName, L("Atsisiunčiama nauja versija…"))
	next, err := downloadUpdate(info.Asset, "Islet.exe", nil)
	if err == nil {
		var self string
		if self, err = swapInUpdate(next); err == nil {
			restartAfterUpdate(self, nil)
			go a.call(func() { pDestroyWindow.Call(a.hwnd) })
			return
		}
	}
	messageBox(L("Atnaujinti nepavyko:\n")+err.Error(), appName)
}
