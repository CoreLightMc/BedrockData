# Changelog

## Unreleased

- Replaced the tracked ZIP with 208 browsable files in `assets/gamedata/`. Go embeds them directly, preserving their bytes, lookup paths and version profiles. The executable grows by about 62 MiB.
- The generator now verifies the directory and per-file SHA-256 checksums against the pinned sources.

- First version, taken out of CoreLight 0.5.6. The initial import used the original archive.
- Added one table of game versions (`profiles.go`) in place of three separate ones in CoreLight.
- Functions return errors instead of panicking.
- Added checksums, a list of sources with exact commits, and a check that the data can be reproduced from them.
