// Package bedrockdata holds the data files of Minecraft: Bedrock Edition that a server needs: block palettes, item
// lists, recipes, creative menus, biomes and the rules to upgrade blocks and items of older worlds.
//
// The files are part of the program, so nothing is read from the disk or the network. Which files belong to which
// version of the game is in profiles.go.
package bedrockdata

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
)

//go:embed assets/gamedata
var assets embed.FS

var files, openErr = fs.Sub(assets, "assets/gamedata")

// FS returns all files. It may be used by several goroutines at once.
func FS() (fs.FS, error) { return files, openErr }

// Read returns the content of a file, such as "recipes/smithing.json". The caller may change the result.
func Read(name string) ([]byte, error) {
	r, err := FS()
	if err != nil {
		return nil, err
	}
	b, err := fs.ReadFile(r, name)
	if err != nil {
		return nil, fmt.Errorf("game data %s: %w", name, err)
	}
	return b, nil
}

// DecodeJSON decodes a JSON file into v.
func DecodeJSON(name string, v any) error {
	b, err := Read(name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("game data %s: %w", name, err)
	}
	return nil
}

// Exists tells whether there is a file with this name.
func Exists(name string) bool {
	r, err := FS()
	if err != nil {
		return false
	}
	_, err = fs.Stat(r, name)
	return err == nil
}

// List returns the names of the files directly inside a folder, sorted. "" is the top folder.
func List(dir string) []string {
	r, err := FS()
	if err != nil {
		return nil
	}
	path := dir
	if dir == "" {
		path = "."
	} else if dir == "." || !fs.ValidPath(dir) {
		return nil // Only the empty string denotes the top folder in List.
	}
	entries, err := fs.ReadDir(r, path)
	if err != nil {
		return nil
	}
	var out []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if dir != "" {
			name = dir + "/" + name
		}
		out = append(out, name)
	}
	return out
}
