package blockdowngrader

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/RedLaderDev/worlddowngrader/define"
)

var (
	//go:embed schemas/*.json
	schemasFS embed.FS
	// schemas is a list of all registered block state downgrade schemas.
	schemas []schema
)

func init() {
	files, err := schemasFS.ReadDir("schemas")
	if err != nil {
		panic(err)
	}
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		if !strings.HasSuffix(f.Name(), ".json") {
			continue
		}
		file, err := schemasFS.Open("schemas/" + f.Name())
		if err != nil {
			panic(fmt.Errorf("failed to open schema: %w", err))
		}
		version, err := define.ParseSchemaFileVersion(f.Name())
		if err != nil {
			panic(fmt.Errorf("failed to parse schema version: %w", err))
		}
		err = registerSchema(file, version)
		if err != nil {
			panic(fmt.Errorf("failed to register schema: %w", err))
		}
	}
	sortSchemas()
}

// RegisterSchema attempts to decode and parse a schema from the provided file reader.
func RegisterSchema(r io.Reader) error {
	version := latestSchemaVersion().Next()
	return registerSchema(r, version)
}

func registerSchema(r io.Reader, version define.Version) error {
	var m schemaModel
	err := json.NewDecoder(r).Decode(&m)
	if err != nil {
		return err
	}
	s, err := parseSchemaModel(m, version)
	if err != nil {
		return err
	}
	schemas = append(schemas, s)
	sortSchemas()
	return nil
}

func sortSchemas() {
	sort.Slice(schemas, func(i, j int) bool {
		return schemas[i].id < schemas[j].id
	})
}

func latestSchemaVersion() define.Version {
	if len(schemas) == 0 {
		return define.Version{}
	}
	return define.VersionFromID(schemas[len(schemas)-1].id)
}

func schemasAfter(target define.Version) []schema {
	index := sort.Search(len(schemas), func(i int) bool {
		return define.VersionFromID(schemas[i].id).Compare(target) > 0
	})
	return schemas[index:]
}
