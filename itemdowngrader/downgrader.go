package itemdowngrader

import (
	"fmt"

	"github.com/RedLaderDev/worlddowngrader/define"
)

// Item holds the data that identifies an item. It is implemented by ItemMeta.
type Item interface {
	downgradeToVersion(targetVersion define.Version) ItemMeta
}

// Downgrade downgrades the given item using all registered schemas.
func Downgrade(b Item) ItemMeta {
	return downgradeToVersion(b, define.Version{})
}

// DowngradeToVersion downgrades the given item down to targetVersion.
func DowngradeToVersion(b Item, targetVersion string) ItemMeta {
	target, err := define.ParseVersion(targetVersion)
	if err != nil {
		panic(fmt.Errorf("DowngradeToVersion: %w", err))
	}
	return downgradeToVersion(b, target)
}

func downgradeToVersion(b Item, targetVersion define.Version) ItemMeta {
	return b.downgradeToVersion(targetVersion)
}

// ItemMeta holds the name and meta values of an item.
type ItemMeta struct {
	Name string
	Meta int16
}

func (item ItemMeta) downgradeToVersion(targetVersion define.Version) ItemMeta {
	selected := schemasAfter(targetVersion)
	for i := len(selected) - 1; i >= 0; i-- {
		item = selected[i].downgrade(item)
	}
	return item
}

func (s schema) downgrade(item ItemMeta) ItemMeta {
	for oldName, newName := range s.RenamedIDs {
		if item.Name == newName {
			item.Name = oldName
			return item
		}
	}
	for oldName, remappedMetas := range s.RemappedMetas {
		for oldMeta, newName := range remappedMetas {
			if item.Name == newName {
				item.Name = oldName
				item.Meta = oldMeta
				return item
			}
		}
	}
	return item
}
