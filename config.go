package pwa

// Config is what a project declares about itself to be installable.
type Config struct {
	Name            string // full name, shown on install ("Clínica Monjitas")
	ShortName       string // under the home-screen icon; empty = Name
	Description     string // optional
	ThemeColor      string // "#rgb" or "#rrggbb": browser toolbar
	BackgroundColor string // "#rgb" or "#rrggbb": splash screen
}
