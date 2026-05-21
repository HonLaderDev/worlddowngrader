package define

import (
	"fmt"
	"strconv"
	"strings"
)

// Version is a four-part Minecraft version.
type Version struct {
	Major    int32
	Minor    int32
	Patch    int32
	Revision int32
}

// ParseVersion parses a Minecraft version string such as "1.20.10.24".
func ParseVersion(text string) (Version, error) {
	text = strings.TrimSpace(strings.TrimPrefix(text, "v"))
	text = strings.TrimSuffix(text, "_beta")
	parts := strings.Split(text, ".")
	if len(parts) < 2 || len(parts) > 4 {
		return Version{}, fmt.Errorf("invalid version %q", text)
	}

	var values [4]int32
	for i, part := range parts {
		value, err := strconv.ParseInt(part, 10, 32)
		if err != nil {
			return Version{}, fmt.Errorf("invalid version %q: %w", text, err)
		}
		if value < 0 || value > 255 {
			return Version{}, fmt.Errorf("invalid version %q: part %q is out of range", text, part)
		}
		values[i] = int32(value)
	}
	return Version{
		Major:    values[0],
		Minor:    values[1],
		Patch:    values[2],
		Revision: values[3],
	}, nil
}

// ParseSchemaFileVersion parses the target version from a schema file name.
func ParseSchemaFileVersion(name string) (Version, error) {
	versionText := strings.TrimSuffix(name, ".json")
	if index := strings.LastIndex(versionText, "_to_"); index >= 0 {
		versionText = versionText[index+4:]
	}
	return ParseVersion(versionText)
}

// VersionFromID decodes a block state version ID into a Version.
func VersionFromID(id int32) Version {
	return Version{
		Major:    (id >> 24) & 0xff,
		Minor:    (id >> 16) & 0xff,
		Patch:    (id >> 8) & 0xff,
		Revision: id & 0xff,
	}
}

// ID encodes v into the block state version ID format.
func (v Version) ID() int32 {
	return v.Major<<24 | v.Minor<<16 | v.Patch<<8 | v.Revision
}

// Next returns the next representable version after v.
func (v Version) Next() Version {
	v.Revision++
	return v
}

// Compare compares v with other.
func (v Version) Compare(other Version) int {
	if v.Major != other.Major {
		return int(v.Major - other.Major)
	}
	if v.Minor != other.Minor {
		return int(v.Minor - other.Minor)
	}
	if v.Patch != other.Patch {
		return int(v.Patch - other.Patch)
	}
	return int(v.Revision - other.Revision)
}
