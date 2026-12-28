package host

import (
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/chooser"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
)

func bgr(c color.NRGBA) *uint32 {
	v := uint32(c.B)<<16 | uint32(c.G)<<8 | uint32(c.R)
	return &v
}

// titleBar gives the system's own title bar the colours of the rail under it.
func titleBar(t *kit.Theme) application.WindowsWindow {
	ground, words, line := t.Bar()
	bar := &application.WindowTheme{TitleBarColour: bgr(ground), TitleTextColour: bgr(words), BorderColour: bgr(line)}
	mode := application.Light
	if t.Dark {
		mode = application.Dark
	}
	return application.WindowsWindow{Theme: mode, CustomTheme: application.ThemeSettings{DarkModeActive: bar, DarkModeInactive: bar, LightModeActive: bar, LightModeInactive: bar}}
}

// colourBar does the same to a window that is open.
func colourBar(frame *application.WebviewWindow, t *kit.Theme) {
	handle := uintptr(frame.NativeWindow())
	if handle == 0 {
		return
	}
	ground, words, line := t.Bar()
	w32.SetTheme(handle, t.Dark)
	w32.SetTitleBarColour(handle, *bgr(ground))
	w32.SetTitleTextColour(handle, *bgr(words))
	w32.SetBorderColour(handle, *bgr(line))
}

// parent is the window a question stands over, as the system names it.
func (d *desk) parent() uintptr { return uintptr(d.frame.NativeWindow()) }

func (d *desk) openFolder(path string, file bool) error { return chooser.Show(path, file) }
