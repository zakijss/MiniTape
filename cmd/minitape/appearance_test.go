package main

import "testing"

// Settings ends with Appearance and Usage data.
func TestSettingsHaveAppearance(t *testing.T) {
	items := settingsItems(Settings{URL: "http://homeserver:4533", User: "alex"}, "Off", 0)
	if look := items[len(items)-2]; look.Label != "Appearance" || look.Sub == "" || items[len(items)-1].Label != "Usage data" {
		t.Fatalf("Settings end with %+v", items[len(items)-2:])
	}
}

// Background playback is on by default and switches off.
func TestBackgroundPlaybackSetting(t *testing.T) {
	var cfg Settings
	if !cfg.background() || backgroundItem(cfg).Detail != "On" {
		t.Fatal("background playback isn't on by default")
	}
	off := false
	cfg.Background = &off
	if cfg.background() || backgroundItem(cfg).Detail != "Off" {
		t.Fatal("background playback didn't switch off")
	}
	found := false
	for _, it := range settingsItems(cfg, "Off", 0) {
		found = found || it.Label == "Background playback"
	}
	if !found {
		t.Error("Settings has no Background playback row")
	}
}
