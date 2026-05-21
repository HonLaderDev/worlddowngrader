package itemdowngrader

type schema struct {
	id int32
	schemaModel
}

// schemaModel represents the schema for loading item downgrade data from a JSON file.
type schemaModel struct {
	RenamedIDs    map[string]string           `json:"renamedIds,omitempty"`
	RemappedMetas map[string]map[int16]string `json:"remappedMetas,omitempty"`
}
