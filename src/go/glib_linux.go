//go:build linux

package main

import "github.com/ebitengine/purego"

// initPlatformPrgname sets glib prgname and application name so wayland app_id matches keyvibes.desktop.
func initPlatformPrgname(prgName, appName string) {
	lib, err := purego.Dlopen("libglib-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return
	}

	var gSetPrgname func(prgname *byte)
	var gSetApplicationName func(appName *byte)

	purego.RegisterLibFunc(&gSetPrgname, lib, "g_set_prgname")
	purego.RegisterLibFunc(&gSetApplicationName, lib, "g_set_application_name")

	if gSetPrgname != nil && prgName != "" {
		cPrg := append([]byte(prgName), 0)
		gSetPrgname(&cPrg[0])
	}
	if gSetApplicationName != nil && appName != "" {
		cApp := append([]byte(appName), 0)
		gSetApplicationName(&cApp[0])
	}
}
