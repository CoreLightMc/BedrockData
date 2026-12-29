# BedrockData

The data files of Minecraft: Bedrock Edition that a server needs, as a Go module: block palettes, item lists, recipes, creative menus, biomes, and the rules for upgrading blocks and items of older worlds. It covers every version from 1.20.0 to 1.26.70.

The files are built into the program. Nothing is read from the disk or downloaded when it runs, and the module needs nothing but Go's standard library.

```go
import bedrockdata "github.com/CoreLightMc/BedrockData"

v, err := bedrockdata.ForProtocol(766) // 1.21.50
states, err := bedrockdata.Read(v.BlockStates())

var recipes any
err = bedrockdata.DecodeJSON("recipes/shaped_crafting.json", &recipes)
```

## Layout

| Path | Content |
|---|---|
| `data.go` | Reading files: `Read`, `DecodeJSON`, `Exists`, `List`, `FS`. |
| `profiles.go` | The only table that says which files belong to which version of the game. |
| [`assets/gamedata/`](assets/gamedata/) | Vanilla files embedded directly by Go. Update them with the generator. |
| `assets/checksums.sha256` | SHA-256 of every data file, relative to `assets/`. |
| `sources/` | Where the files come from, with exact commits and licenses. |
| `tools/datagen/` | Rebuilds the files from the pinned sources. |

Versions that share data reference the same files. The paths used by `Read` and `FS` are relative to `assets/gamedata/`. Recipes, creative menus, biomes and tags exist only for the newest version; servers translate them for older ones.

## Building

A normal `go build` or `go test ./...` uses the checked-in directory. No Python, archive or generation step is needed by consumers. Direct embedding increases executable size by about 62 MiB for this dataset and avoids decompression on reads. Binary size does not measure resident memory. If download size matters, compress the finished distribution separately.

## Adding a version of the game

1. Check out the new commits of the sources, each in a folder with the name it has in `sources/sources.lock.json`, and write the commits into that file.
2. Run `python tools/datagen/build.py <folder>` with Python 3.10+ and clean source checkouts with LF line endings. Review any obsolete files reported by the generator before removing them and running it again.
3. Add a line to the table in `profiles.go`.
4. Run `go test ./...`. The tests fail if a version names a file that doesn't exist, or if a palette or item list belongs to no version.
5. Describe the change in `CHANGELOG.md`.

`python tools/datagen/build.py <folder> --check` checks every file and the checksum list against the pinned sources without writing anything.

## License

The code is licensed under the [LGPL-3.0](LICENSE). The data comes from projects under CC0-1.0, see [NOTICE.md](NOTICE.md).
