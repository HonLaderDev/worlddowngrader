package blockdowngrader

import (
	"fmt"
	"strconv"
	"strings"
)

type schema struct {
	id int32

	renamedIDs             map[string]string
	addedProperties        map[string]map[string]any
	removedProperties      map[string][]string
	renamedProperties      map[string]map[string]string
	flattenedProperties    map[string]schemaFlattenInfo
	remappedPropertyValues map[string]map[string][]schemaValueRemap
	remappedStates         map[string][]schemaBlockRemap
}

type schemaBlockRemap struct {
	oldProperties    map[string]any
	newName          string
	newFlattenedName schemaFlattenInfo
	newProperties    map[string]any
	copiedProperties []string
}

type schemaValueRemap struct {
	old any
	new any
}

func (s schema) applyIDRenamed(name string) (string, bool) {
	for oldName, newName := range s.renamedIDs {
		if name == newName {
			return oldName, true
		}
	}
	return name, false
}

func (s schema) applyPropertyAdded(oldName string, properties map[string]any) (modified bool) {
	if props, ok := s.addedProperties[oldName]; ok {
		for propName := range props {
			if _, ok := properties[propName]; ok {
				delete(properties, propName)
				modified = true
			}
		}
	}
	return modified
}

func (s schema) applyPropertyRemoved(oldName string, properties map[string]any) (modified bool) {
	if props, ok := s.removedProperties[oldName]; ok {
		for _, propName := range props {
			if _, ok := properties[propName]; !ok {
				properties[propName] = zeroPropertyValue()
				modified = true
			}
		}
	}
	return modified
}

func (s schema) applyPropertyRenamedOrValueChanged(oldName string, properties map[string]any) (modified bool) {
	if props, ok := s.renamedProperties[oldName]; ok {
		for oldPropName, newPropName := range props {
			if newVal, ok := properties[newPropName]; ok {
				delete(properties, newPropName)
				properties[oldPropName] = s.locateOldPropertyValue(oldName, oldPropName, newVal)
				modified = true
			}
		}
	}
	return modified
}

func (s schema) applyPropertyValueChanged(oldName string, properties map[string]any) (modified bool) {
	if remapped, ok := s.remappedPropertyValues[oldName]; ok {
		for oldPropName := range remapped {
			if newVal, ok := properties[oldPropName]; ok {
				if oldVal := s.locateOldPropertyValue(oldName, oldPropName, newVal); oldVal != newVal {
					properties[oldPropName] = oldVal
					modified = true
				}
			}
		}
	}
	return modified
}

func (s schema) applyPropertyUnflattened(info schemaFlattenInfo, name string, properties map[string]any) (string, map[string]any, bool) {
	if !strings.HasPrefix(name, info.Prefix) || !strings.HasSuffix(name, info.Suffix) {
		return name, properties, false
	}
	embedValue := strings.TrimSuffix(strings.TrimPrefix(name, info.Prefix), info.Suffix)
	if embedValue == "" {
		return name, properties, false
	}
	flattenedValue := embedValue
	for oldValue, newValue := range info.FlattenedValueRemaps {
		if newValue == embedValue {
			flattenedValue = oldValue
			break
		}
	}
	flattenedProperty, ok := tryParseFlattenedValue(flattenedValue, info.FlattenedPropertyType)
	if !ok {
		return name, properties, false
	}
	properties[info.FlattenedProperty] = flattenedProperty
	return nameFromFlattenInfo(info), properties, true
}

func (s schema) locateOldPropertyValue(oldName, oldPropName string, newVal any) any {
	if remapped, ok := s.remappedPropertyValues[oldName]; ok {
		if remap, ok := remapped[oldPropName]; ok {
			for _, pair := range remap {
				if pair.new == newVal {
					return pair.old
				}
			}
		}
	}
	return newVal
}

func nameFromFlattenInfo(info schemaFlattenInfo) string {
	if info.Suffix == "" {
		return info.Prefix
	}
	return strings.TrimSuffix(info.Prefix, ":") + strings.TrimSuffix(info.Suffix, "_")
}

func parseFlattenedValue(value, valueType string) any {
	parsed, ok := tryParseFlattenedValue(value, valueType)
	if ok {
		return parsed
	}

	switch valueType {
	case "int":
		panic(fmt.Errorf("invalid flattened int value %q", value))
	case "byte":
		panic(fmt.Errorf("invalid flattened byte value %q", value))
	default:
		panic(fmt.Errorf("unsupported flattened property type: %v", valueType))
	}
}

func tryParseFlattenedValue(value, valueType string) (any, bool) {
	switch valueType {
	case "", "string":
		return value, true
	case "int":
		v, err := strconv.Atoi(value)
		if err != nil {
			return nil, false
		}
		return int32(v), true
	case "byte":
		v, err := strconv.Atoi(value)
		if err != nil {
			return nil, false
		}
		return byte(v), true
	default:
		return nil, false
	}
}

func zeroPropertyValue() any {
	return byte(0)
}
