package blockdowngrader

import (
	"fmt"
	"maps"

	"github.com/HonLaderDev/worlddowngrader/define"
)

// Block holds the data that identifies a block. It is implemented by BlockState
// and BlockMeta.
type Block interface {
	downgradeToVersion(targetVersion define.Version) BlockState
}

// Downgrade downgrades the given block using all registered schemas.
func Downgrade(b Block) BlockState {
	return downgradeToVersion(b, define.Version{})
}

// DowngradeToVersion downgrades the given block down to targetVersion. If there
// is no schema for targetVersion, all schemas newer than targetVersion are used.
func DowngradeToVersion(b Block, targetVersion string) BlockState {
	target, err := define.ParseVersion(targetVersion)
	if err != nil {
		panic(fmt.Errorf("DowngradeToVersion: %w", err))
	}
	return downgradeToVersion(b, target)
}

func downgradeToVersion(b Block, targetVersion define.Version) BlockState {
	return b.downgradeToVersion(targetVersion)
}

// BlockMeta holds the name and metadata value (int16) of a block.
type BlockMeta struct {
	Name     string `nbt:"name"`
	Metadata int16  `nbt:"meta"`
}

func (b BlockMeta) downgradeToVersion(targetVersion define.Version) BlockState {
	panic("BlockMeta.downgradeToVersion: not currently implemented")
}

// BlockState holds the name, properties and version of a block.
type BlockState struct {
	Name       string         `nbt:"name"`
	Properties map[string]any `nbt:"states"`
	Version    int32          `nbt:"version"`
}

func (state BlockState) downgradeToVersion(targetVersion define.Version) BlockState {
	selected := schemasAfter(targetVersion)
	for i := len(selected) - 1; i >= 0; i-- {
		s := selected[i]
		if state.Version < s.id {
			continue
		}
		state = s.downgrade(state)
	}
	return state
}

func (s schema) downgrade(state BlockState) BlockState {
	oldName := state.Name
	properties := maps.Clone(state.Properties)
	if properties == nil {
		properties = make(map[string]any)
	}

	if downgraded, ok := s.downgradeRemappedState(oldName, properties); ok {
		return downgraded
	}

	name := oldName
	modified := false
	for schemaOldName, info := range s.flattenedProperties {
		unflattenedName, unflattenedProperties, ok := s.applyPropertyUnflattened(info, oldName, properties)
		if ok {
			name, properties = schemaOldName, unflattenedProperties
			_ = unflattenedName
			modified = true
			break
		}
	}
	if renamedName, ok := s.applyIDRenamed(name); ok {
		name = renamedName
		modified = true
	}

	schemaOldName := name
	propertyRenamedOrValueChanged := s.applyPropertyRenamedOrValueChanged(schemaOldName, properties)
	propertyValueChanged := s.applyPropertyValueChanged(schemaOldName, properties)
	propertyAdded := s.applyPropertyAdded(schemaOldName, properties)
	propertyRemoved := s.applyPropertyRemoved(schemaOldName, properties)

	if modified || propertyAdded || propertyRemoved || propertyRenamedOrValueChanged || propertyValueChanged {
		state = BlockState{
			Name:       name,
			Properties: properties,
			Version:    s.id,
		}
	}
	return state
}

func (s schema) downgradeRemappedState(name string, properties map[string]any) (BlockState, bool) {
	for oldName, remaps := range s.remappedStates {
		for _, remap := range remaps {
			newName := remap.newName
			if newName == "" {
				newName, _ = s.applyPropertyFlattenedForMatch(remap.newFlattenedName, oldName, remap.oldProperties)
			}
			if name != newName {
				continue
			}
			if !propertiesContain(properties, remap.newProperties) {
				continue
			}
			oldProperties := maps.Clone(remap.oldProperties)
			for _, k := range remap.copiedProperties {
				if v, ok := properties[k]; ok {
					oldProperties[k] = v
				}
			}
			return BlockState{
				Name:       oldName,
				Properties: oldProperties,
				Version:    s.id,
			}, true
		}
	}
	return BlockState{}, false
}

func (s schema) applyPropertyFlattenedForMatch(info schemaFlattenInfo, oldName string, properties map[string]any) (string, map[string]any) {
	var embedKey string
	val, _ := properties[info.FlattenedProperty]
	switch info.FlattenedPropertyType {
	case "", "string":
		if v, ok := val.(string); ok {
			embedKey = v
		}
	case "int":
		switch v := val.(type) {
		case int32:
			embedKey = fmt.Sprint(v)
		case int:
			embedKey = fmt.Sprint(v)
		}
	case "byte":
		if v, ok := val.(byte); ok {
			embedKey = fmt.Sprint(v)
		}
	}
	if embedKey == "" {
		return oldName, properties
	}
	embedValue, ok := info.FlattenedValueRemaps[embedKey]
	if !ok {
		embedValue = embedKey
	}
	return info.Prefix + embedValue + info.Suffix, properties
}

func propertiesContain(properties, expected map[string]any) bool {
	for k, v := range expected {
		if actual, ok := properties[k]; !ok || actual != v {
			return false
		}
	}
	return true
}
