package icon

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/egoist/mygo/ui"
)

// Must returns the icon named name; it panics when missing.
func Must(name string) *ui.SVG {
	switch name {
	case "arrow-left":
		return lucide.ArrowLeft()
	case "arrow-right":
		return lucide.ArrowRight()
	case "braces":
		return lucide.Braces()
	case "chevron-down":
		return lucide.ChevronDown()
	case "chevron-right":
		return lucide.ChevronRight()
	case "chevrons-down-up":
		return lucide.ChevronsDownUp()
	case "chevrons-up-down":
		return lucide.ChevronsUpDown()
	case "code":
		return lucide.Code()
	case "cog":
		return lucide.Cog()
	case "database-zap":
		return lucide.DatabaseZap()
	case "dice-6":
		return lucide.Dice6()
	case "fold-horizontal":
		return lucide.FoldHorizontal()
	case "home":
		return lucide.House()
	case "moon":
		return lucide.Moon()
	case "radio-tower":
		return lucide.RadioTower()
	case "refresh-ccw":
		return lucide.RefreshCcw()
	case "snowflake":
		return lucide.Snowflake()
	case "sparkles":
		return lucide.Sparkles()
	case "sun":
		return lucide.Sun()
	case "wand-sparkles":
		return lucide.WandSparkles()
	default:
		panic("icon: no icon " + name)
	}
}
