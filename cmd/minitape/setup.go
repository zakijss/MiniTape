package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"time"

	"github.com/zakijss/minideck/atomicfile"
	"github.com/zakijss/minideck/secrets"
	"github.com/zakijss/minideck/tnet"
	"github.com/zakijss/minideck/ui"
)

// setup shows the server form. first is the first-run version.
func setup(scr *ui.Screen, input <-chan ui.Event, dir string, cfg *Settings, sec map[string]string, first bool) bool {
	server := &ui.Field{Label: "Server", Value: cfg.URL, Placeholder: "http://homeserver:4533",
		Hint: "Your music server's address, e.g. homeserver:4533"}
	server.Pick = func() (string, bool) { return scr.PickHost(input, tnet.HostChoices, "4533") }
	user := &ui.Field{Label: "Username", Value: cfg.User, Placeholder: "your login on the server"}
	pass := &ui.Field{Label: "Password", Secret: true, Hint: "Stored encrypted on this device"}
	if sec[cfg.Secret] != "" {
		pass.Placeholder = "(saved)"
	}
	intro := ""
	title := "Music server"
	if first {
		title = "Set up MiniTape"
		intro = "Connect to your music server: Navidrome, Subsonic, Airsonic, Gonic or any other Subsonic-compatible one."
	}
	password := func() string {
		if pass.Value != "" {
			return pass.Value
		}
		return sec[cfg.Secret]
	}
	f := &ui.Form{Title: title, Intro: intro, Fields: []*ui.Field{server, user, pass}}
	f.Check = func() error {
		if password() == "" {
			return screenError("Enter the password.")
		}
		c := &Subsonic{Base: tnet.NormalizeURL(server.Value, "4533"), User: user.Value, Password: password(), HTTP: tnet.Client(12 * time.Second)}
		return c.Ping()
	}
	// Changes go to a copy first: a save that fails leaves the settings in
	// memory as they are on the card, so a later save can't write them.
	f.Commit = func() error {
		c := *cfg
		c.URL, c.User = tnet.NormalizeURL(server.Value, "4533"), strings.TrimSpace(user.Value)
		c.LocalOnly = false
		if c.Secret == "" {
			c.Secret = "navidrome"
		}
		if pass.Value != "" {
			old, had := sec[c.Secret]
			sec[c.Secret] = pass.Value
			if err := secrets.Save(filepath.Join(dir, "secrets.enc"), sec); err != nil {
				if had {
					sec[c.Secret] = old
				} else {
					delete(sec, c.Secret)
				}
				return err
			}
		}
		if err := saveSettings(dir, &c); err != nil {
			return err
		}
		*cfg = c
		return nil
	}
	return f.Run(scr, input)
}

// hasServer reports whether a server and its login are set up.
func hasServer(cfg Settings, sec map[string]string) bool {
	return cfg.URL != "" && cfg.User != "" && sec[cfg.Secret] != ""
}

// firstRun asks, on the first start, for a server or to play only the
// music on the card. It reports false when B leaves MiniTape.
func firstRun(scr *ui.Screen, input <-chan ui.Event, dir string, cfg *Settings, sec map[string]string) bool {
	items := []ui.Item{
		{Label: "Connect to a music server", Sub: "Navidrome, Subsonic, Gonic and others", Icon: "server", Chevron: true},
		{Label: "Only music on this card", Sub: "From " + strings.TrimPrefix(cfg.musicDir(), "/mnt/SDCARD/") + ", no server", Icon: "note"},
	}
	for {
		i, ok := scr.Choose(input, "Set up MiniTape", items)
		if !ok {
			return false
		}
		if i == 0 && setup(scr, input, dir, cfg, sec, true) {
			return true
		}
		if i == 1 {
			cfg.LocalOnly = true
			if err := saveSettings(dir, cfg); err != nil {
				scr.Notice(input, "Couldn't save", err.Error())
			}
			return true
		}
	}
}

// saveSettings writes settings.json.
func saveSettings(dir string, cfg *Settings) error {
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(filepath.Join(dir, "settings.json"), append(b, '\n'), 0644)
}
