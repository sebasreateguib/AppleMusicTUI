// Package config stores the user's preferences between runs.
package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

type Config struct {
	// PhotoArtwork shows the real album art instead of the pixelated one.
	PhotoArtwork bool `json:"photo_artwork"`

	// VisualizerStyle is the selected audio visualizer renderer.
	VisualizerStyle string `json:"visualizer_style,omitempty"`

	// Playing is the last track the player started, and the list it is from.
	// Music does not go on with that list by itself, so after a restart the
	// player takes over again if the track is still playing.
	Playing *Playing `json:"playing,omitempty"`
}

// Playing is a track of a list: Kind is "playlist", "artist", "album" or
// "library", and Value the name of the playlist, artist or album.
type Playing struct {
	Kind   string `json:"kind"`
	Value  string `json:"value"`
	Name   string `json:"name"`
	Artist string `json:"artist"`
	Album  string `json:"album"`
}

const (
	dirName    = "applemusictui"
	oldDirName = "sr-player" // the player's former name
)

func path(name string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name, "config.json"), nil
}

func read(name string) ([]byte, error) {
	p, err := path(name)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(p)
}

// Load returns the saved preferences, or the defaults if there are none.
func Load() Config {
	var c Config
	data, err := read(dirName)
	if errors.Is(err, fs.ErrNotExist) {
		data, err = read(oldDirName)
	}
	if err != nil {
		return c
	}
	if json.Unmarshal(data, &c) != nil {
		return Config{}
	}
	return c
}

// Save writes the preferences.
func Save(c Config) error {
	p, err := path(dirName)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, append(data, '\n'), 0o644)
}
