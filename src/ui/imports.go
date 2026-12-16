package ui

import (
	"fmt"
	"time"
)

func (a *App) importArchives() {
	a.showNewModal = false
	target := a.subtab.target()
	go func() {
		count := a.backend.ImportArchives(target)
		msg := "No valid soundpack imported"
		if count > 0 {
			msg = fmt.Sprintf("Imported %d soundpack(s)", count)
		}
		a.post(func() {
			a.refreshState()
			a.setFeedback(msg, 3*time.Second)
		})
	}()
}

func (a *App) importFolder() {
	a.showNewModal = false
	target := a.subtab.target()
	go func() {
		count := a.backend.ImportFolder(target)
		msg := "No valid soundpack imported"
		if count > 0 {
			msg = "Imported folder soundpack"
		}
		a.post(func() {
			a.refreshState()
			a.setFeedback(msg, 3*time.Second)
		})
	}()
}

func (a *App) importDropped(paths []string) {
	target := a.subtab.target()
	go func() {
		count := a.backend.ImportPaths(paths, target)
		msg := "No valid soundpack imported"
		if count > 0 {
			msg = fmt.Sprintf("Imported %d pack(s) via drop", count)
		}
		a.post(func() {
			a.showNewModal = false
			a.refreshState()
			a.setFeedback(msg, 3*time.Second)
		})
	}()
}
