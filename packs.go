package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

//go:embed packs.json
var defaultPacksJSON []byte

type Tool struct {
	Name        string   `json:"name"`
	Binary      string   `json:"binary"`
	BrewPackage string   `json:"brewPackage"`
	Cask        bool     `json:"cask,omitempty"`
	AppPath     string   `json:"appPath,omitempty"`
	VersionArgs []string `json:"versionArgs,omitempty"`
}

type Pack struct {
	Name  string `json:"name"`
	Tools []Tool `json:"tools"`
}

var packs []Pack

func loadPacks(configPath string) error {
	data := defaultPacksJSON
	if configPath != "" {
		fileBytes, err := os.ReadFile(configPath)
		if err != nil {
			return fmt.Errorf("read config %s: %w", configPath, err)
		}
		data = fileBytes
	}

	var loaded []Pack
	if err := json.Unmarshal(data, &loaded); err != nil {
		return fmt.Errorf("parse packs JSON: %w", err)
	}
	if len(loaded) == 0 {
		return fmt.Errorf("no packs found in config")
	}

	packs = loaded
	return nil
}

func findPack(query string) (Pack, bool) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return Pack{}, false
	}
	for _, p := range packs {
		if strings.ToLower(p.Name) == q {
			return p, true
		}
	}
	// Convenience partial match (e.g., "git" matches "Setup Git and Essentials").
	for _, p := range packs {
		if strings.Contains(strings.ToLower(p.Name), q) {
			return p, true
		}
	}
	return Pack{}, false
}
