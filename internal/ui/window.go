package ui

// Window represents the main application window (macOS native).
type Window struct {
	title  string
	width  int
	height int
}

// NewWindow creates a new macOS application window.
func NewWindow(title string, width, height int) *Window {
	return &Window{
		title:  title,
		width:  width,
		height: height,
	}
}

// Show displays the window. TODO: implement with cocoa bindings or Wails.
func (w *Window) Show() error {
	// TODO: implement native macOS window
	return nil
}
