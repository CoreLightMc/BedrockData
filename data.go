// Package bedrockdata holds the data files of Minecraft: Bedrock Edition that a server needs: block palettes, item
// lists, recipes, creative menus, biomes and the rules to upgrade blocks and items of older worlds.
//
// The files are part of the program, so nothing is read from the disk or the network. Which files belong to which
// version of the game is in profiles.go.
package bedrockdata

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"sync"
)

//go:embed assets/gamedata.zip
var archive []byte

var open = sync.OnceValues(func() (*zip.Reader, error) {
	r, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, fmt.Errorf("gamedata.zip is damaged: %w", err)
	}
	return r, nil
})

// FS returns all files. It may be used by several goroutines at once.
func FS() (fs.FS, error) { return open() }

// Read returns the content of a file, such as "recipes/smithing.json". The caller may change the result.
func Read(name string) ([]byte, error) {
	r, err := open()
	if err != nil {
		return nil, err
	}
	f, err := r.Open(name)
	if err != nil {
		return nil, fmt.Errorf("game data %s: %w", name, err)
	}
	defer f.Close()
	b, err := io.ReadAll(f)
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
	r, err := open()
	if err != nil {
		return false
	}
	_, err = fs.Stat(r, name)
	return err == nil
}

// List returns the names of the files directly inside a folder, sorted. "" is the top folder.
func List(dir string) []string {
	r, err := open()
	if err != nil {
		return nil
	}
	if dir != "" {
		dir += "/"
	}
	var out []string
	for _, f := range r.File { // the archive is sorted
		if rest, ok := strings.CutPrefix(f.Name, dir); ok && !strings.Contains(rest, "/") {
			out = append(out, f.Name)
		}
	}
	return out
}
