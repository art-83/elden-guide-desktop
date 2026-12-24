package wiki

import (
	"slices"

	"github.com/art-83/elden-guide-desktop/src/models"
)

func progress(c *models.Character, flag, region uint32) (bool, bool) {
	if region != 0 {
		return slices.Contains(c.UnlockedRegions, region), c.UnlockedRegions != nil
	}
	if flag == 0 || c.EventFlags == nil || c.EventFlags.Check == nil {
		return false, false
	}
	return c.EventFlags.Check(flag)
}
