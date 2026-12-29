package bedrockdata

import (
	"errors"
	"fmt"
)

// Profile says which data files one version of the game uses. Versions that have the same data share its files.
type Profile struct {
	// Protocol is the number that clients of this version send.
	Protocol int32
	// GameVersion is the first version of the game with this protocol.
	GameVersion string
	// ItemSchema is the number of the last item upgrade that this version already includes.
	ItemSchema int

	blocks, blockItems, items, properties string // the versions in the names of the files; "" is the newest
}

const none = "-"

// profiles has every version of the game that there is data for, newest first.
//
// The files are named after the first version that had them. Three things that look like mistakes and aren't:
// protocols 844 to 943 have the blocks of 1.26.0, and 1.21.50 and 1.21.80 the block items of a later version.
var profiles = []Profile{
	//                       blocks     blockItems items      properties
	{2259, "1.26.70", 301, "", "", "", ""},
	{2225, "1.26.60", 291, "1.26.60", "1.26.60", "1.26.60", "1.26.60"},
	{2193, "1.26.50", 281, "1.26.50", "1.26.50", "1.26.50", "1.26.50"},
	{2169, "1.26.45", 271, "1.26.40", "1.26.40", "1.26.40", none},
	{2168, "1.26.44", 271, "1.26.40", "1.26.40", "1.26.40", none},
	{2167, "1.26.40", 271, "1.26.40", "1.26.40", "1.26.40", none},
	{1001, "1.26.30", 261, "1.26.30", "1.26.30", "1.26.30", none},
	{975, "1.26.20", 261, "1.26.20", "1.26.20", "1.26.20", none},
	{944, "1.26.10", 251, "1.26.10", "1.26.10", "1.26.10", none},
	{924, "1.26.0", 251, "1.26.0", "1.26.0", "1.26.0", none},
	{898, "1.21.130", 251, "1.26.0", "1.26.0", "1.21.130", none},
	{860, "1.21.124", 251, "1.26.0", "1.26.0", "1.21.120", none},
	{859, "1.21.120", 251, "1.26.0", "1.26.0", "1.21.120", none},
	{844, "1.21.111", 251, "1.26.0", "1.26.0", "1.21.111", none},
	{827, "1.21.100", 241, "1.21.100", "1.21.100", "1.21.100", none},
	{819, "1.21.93", 231, "1.21.93", "1.21.93", "1.21.93", none},
	{818, "1.21.90", 231, "1.21.93", "1.21.93", "1.21.90", none},
	{800, "1.21.80", 231, "1.21.93", "1.21.93", "1.21.80", none},
	{786, "1.21.70", 231, "1.21.70", "1.21.70", "1.21.70", none},
	{776, "1.21.60", 231, "1.21.60", "1.21.60", "1.21.60", none},
	{766, "1.21.50", 231, "1.21.50", "1.21.60", "1.21.50", none},
	{748, "1.21.40", 221, "1.21.40", "1.21.40", "1.21.40", none},
	{729, "1.21.30", 211, "1.21.30", "1.21.30", "1.21.30", none},
	{712, "1.21.20", 201, "1.21.20", "1.21.20", "1.21.20", none},
	{686, "1.21.2", 191, "1.21.2", "1.21.2", "1.21.2", none},
	{685, "1.21.0", 191, "1.21.2", "1.21.2", "1.21.2", none},
	{671, "1.20.80", 181, "1.20.80", "1.20.80", "1.20.80", none},
	{662, "1.20.70", 171, "1.20.70", "1.20.70", "1.20.70", none},
	{649, "1.20.60", 161, "1.20.60", "1.20.60", "1.20.60", none},
	{630, "1.20.50", 151, "1.20.50", "1.20.50", "1.20.50", none},
	{622, "1.20.40", 141, "1.20.40", "1.20.40", "1.20.40", none},
	{618, "1.20.30", 141, "1.20.30", "1.20.40", "1.20.40", none},
	{594, "1.20.10", 121, "1.20.10", "1.20.10", "1.20.10", none},
	{589, "1.20.0", 111, "1.20.0", "1.20.0", "1.20.0", none},
}

// ErrUnknownVersion is returned for versions of the game that there is no data for.
var ErrUnknownVersion = errors.New("no game data for this version")

// Profiles returns all versions of the game that there is data for, newest first.
func Profiles() []Profile { return append([]Profile(nil), profiles...) }

// Latest returns the newest version.
func Latest() Profile { return profiles[0] }

// ForProtocol returns the version with a protocol number. The numbers between two versions, which only betas have,
// belong to the older one, and higher ones than all to the newest.
func ForProtocol(protocol int32) (Profile, error) {
	for _, p := range profiles {
		if protocol >= p.Protocol {
			return p, nil
		}
	}
	return Profile{}, fmt.Errorf("%w: protocol %d", ErrUnknownVersion, protocol)
}

// ForGameVersion returns the version with a name such as "1.21.40".
func ForGameVersion(name string) (Profile, error) {
	for _, p := range profiles {
		if p.GameVersion == name {
			return p, nil
		}
	}
	return Profile{}, fmt.Errorf("%w: %s", ErrUnknownVersion, name)
}

func file(name, version, ending string) string {
	if version != "" {
		version = "-" + version
	}
	return name + version + ending
}

// BlockStates is the file with all block states, in the order of their network IDs. It has network NBT.
func (p Profile) BlockStates() string { return file("canonical_block_states", p.blocks, ".nbt") }

// BlockMetas is the file with the old meta value of every state in BlockStates.
func (p Profile) BlockMetas() string { return file("block_state_meta_map", p.blocks, ".json") }

// BlockItems is the file that says as which item each block is held.
func (p Profile) BlockItems() string { return file("block_id_to_item_id_map", p.blockItems, ".json") }

// Items is the file with the item list that is sent to clients when they join.
func (p Profile) Items() string { return file("required_item_list", p.items, ".json") }

// BlockProperties is the file with the blocks that the game wants described by the server. ok is false for versions
// that know all of their blocks by themselves.
func (p Profile) BlockProperties() (name string, ok bool) {
	if p.properties == none {
		return "", false
	}
	return file("data_driven_blocks", p.properties, ".nbt"), true
}
