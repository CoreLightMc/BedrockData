package bedrockdata

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
)

// Every embedded file must match its recorded checksum, with no missing or extra files.
func TestChecksums(t *testing.T) {
	b, err := os.ReadFile("assets/checksums.sha256")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for l := range strings.Lines(string(b)) {
		sum, name, ok := strings.Cut(strings.TrimSpace(l), "  ")
		if !ok || len(sum) != 64 || want[name] != "" {
			t.Fatalf("invalid checksum entry %q", l)
		}
		want[name] = sum
	}
	check := func(name string, data []byte) {
		sum := sha256.Sum256(data)
		if want[name] != hex.EncodeToString(sum[:]) {
			t.Errorf("%s isn't the file of checksums.sha256", name)
		}
		delete(want, name)
	}
	files, err := FS()
	if err != nil {
		t.Fatal(err)
	}
	err = fs.WalkDir(files, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := Read(name)
		if err != nil {
			return err
		}
		if strings.HasSuffix(name, ".json") && !json.Valid(data) {
			t.Errorf("%s isn't valid JSON", name)
		}
		check("gamedata/"+name, data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for name := range want {
		t.Errorf("%s is missing", name)
	}
}

func TestProfiles(t *testing.T) {
	used := map[string]bool{}
	for i, p := range Profiles() {
		names := []string{p.BlockStates(), p.BlockMetas(), p.BlockItems(), p.Items()}
		if n, ok := p.BlockProperties(); ok {
			names = append(names, n)
		}
		for _, n := range names {
			used[n] = true
			if !Exists(n) {
				t.Errorf("%s: %s doesn't exist", p.GameVersion, n)
			}
		}
		if i > 0 && (p.Protocol >= profiles[i-1].Protocol || p.ItemSchema > profiles[i-1].ItemSchema) {
			t.Errorf("%s is in the wrong place", p.GameVersion)
		}
		if got, err := ForProtocol(p.Protocol); err != nil || got != p {
			t.Errorf("protocol %d gives %+v, %v", p.Protocol, got, err)
		}
		if got, err := ForGameVersion(p.GameVersion); err != nil || got != p {
			t.Errorf("version %s gives %+v, %v", p.GameVersion, got, err)
		}
	}
	// A file that no version uses is most likely one that was forgotten in the table.
	for _, n := range List("") {
		for _, start := range []string{"canonical_block_states", "block_state_meta_map", "block_id_to_item_id_map", "required_item_list", "data_driven_blocks"} {
			if strings.HasPrefix(n, start) && !used[n] {
				t.Errorf("no version uses %s", n)
			}
		}
	}
	if _, err := ForProtocol(588); !errors.Is(err, ErrUnknownVersion) {
		t.Errorf("a version that is too old gives %v", err)
	}
	if _, err := ForGameVersion("1.0.0"); !errors.Is(err, ErrUnknownVersion) {
		t.Errorf("an unknown version gives %v", err)
	}
	if p, err := ForProtocol(9999); err != nil || p != Latest() {
		t.Errorf("a newer version gives %+v, %v", p, err)
	}
}

func TestRead(t *testing.T) {
	if _, err := Read("nothing.json"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a missing file gives %v", err)
	}
	if err := DecodeJSON("biome_definitions.nbt", new(any)); err == nil {
		t.Error("NBT was read as JSON")
	}
	if Exists("recipes") != true || Exists("recipes/nothing.json") {
		t.Error("Exists is wrong")
	}
	if l := List("recipes"); len(l) == 0 || !slices.IsSorted(l) || !slices.Contains(l, "recipes/shaped_crafting.json") {
		t.Errorf("recipes: %v", l)
	}
	a, _ := Read("item_tags.json")
	clear(a) // must not change what others read
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			b, err := Read("item_tags.json")
			if err != nil || bytes.Equal(a, b) || !json.Valid(b) {
				t.Error("reading at the same time failed")
			}
		})
	}
	wg.Wait()
}

func TestListDirectories(t *testing.T) {
	files, err := FS()
	if err != nil {
		t.Fatal(err)
	}
	err = fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		entries, err := fs.ReadDir(files, path)
		if err != nil {
			return err
		}
		dir, prefix := path, path+"/"
		if path == "." {
			dir, prefix = "", ""
		}
		var want []string
		for _, e := range entries {
			if !e.IsDir() {
				want = append(want, prefix+e.Name())
			}
		}
		if !slices.Equal(List(dir), want) {
			t.Errorf("List(%q) differs from directory entries", dir)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{".", "..", "recipes/", "recipes/../creative", "unknown", "item_tags.json"} {
		if List(invalid) != nil {
			t.Errorf("unexpected entries in %q", invalid)
		}
	}
}
