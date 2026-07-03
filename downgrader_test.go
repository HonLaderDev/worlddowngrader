package worlddowngrader

import (
	"testing"

	"github.com/RedLaderDev/worlddowngrader/blockdowngrader"
	"github.com/RedLaderDev/worlddowngrader/itemdowngrader"
	"github.com/stretchr/testify/assert"
)

func TestBlockDowngraderFlattened(t *testing.T) {
	state := blockdowngrader.BlockState{
		Name:       "minecraft:red_wool",
		Properties: map[string]any{},
		Version:    blockVersion(1, 19, 70, 26),
	}
	downgraded := blockdowngrader.DowngradeToVersion(state, "1.19.60")
	assert.Equal(t, "minecraft:wool", downgraded.Name)
	assert.Equal(t, map[string]any{
		"color": "red",
	}, downgraded.Properties)
	assert.Equal(t, blockVersion(1, 19, 70, 26), downgraded.Version)
}

func TestBlockDowngraderToVersion(t *testing.T) {
	state := blockdowngrader.BlockState{
		Name:       "minecraft:red_wool",
		Properties: map[string]any{},
		Version:    blockVersion(1, 19, 70, 26),
	}
	downgraded := blockdowngrader.DowngradeToVersion(state, "1.19.70.26")
	assert.Equal(t, "minecraft:red_wool", downgraded.Name)
	assert.Equal(t, map[string]any{}, downgraded.Properties)
}

func TestBlockDowngraderFlattenedSkipsInvalidValue(t *testing.T) {
	state := blockdowngrader.BlockState{
		Name:       "minecraft:colored_torch_blue",
		Properties: map[string]any{},
		Version:    blockVersion(1, 21, 30, 24),
	}
	downgraded := blockdowngrader.DowngradeToVersion(state, "1.21.20.24")
	assert.Equal(t, "minecraft:colored_torch_bp", downgraded.Name)
	assert.Equal(t, map[string]any{
		"color_bit": byte(0),
	}, downgraded.Properties)
}

func TestItemDowngraderRemappedMeta(t *testing.T) {
	item := itemdowngrader.ItemMeta{
		Name: "minecraft:green_concrete",
	}
	downgraded := itemdowngrader.DowngradeToVersion(item, "1.20.0.23")
	assert.Equal(t, "minecraft:concrete", downgraded.Name)
	assert.Equal(t, int16(13), downgraded.Meta)
}

func TestItemDowngraderToVersion(t *testing.T) {
	item := itemdowngrader.ItemMeta{
		Name: "minecraft:green_concrete",
	}
	downgraded := itemdowngrader.DowngradeToVersion(item, "1.20.10.24")
	assert.Equal(t, "minecraft:green_concrete", downgraded.Name)
	assert.Equal(t, int16(0), downgraded.Meta)
}

func blockVersion(major, minor, patch, revision int32) int32 {
	return major<<24 | minor<<16 | patch<<8 | revision
}
