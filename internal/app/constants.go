package app

import (
	"regexp"
	"time"
)

const (
	hideAfter = 2
	cleanse   = "Cleansed aura set for pillar at Vector("
	batch     = "LevelLoader, added batch /Lotus/Levels/Proc/"
	cascade   = batch + "Zariman/ZarimanDirectionalSurvival/"
	completed = "Zariman Survival (Void Cascade): State Change: MISSION_COMPLETED"
	ended     = "GameRulesImpl - changing state from SS_ENDING to SS_ENDED"
)

var (
	roomScope        = regexp.MustCompile(`/Lotus/Levels/Zariman/(\w+)/Scope(?:\s|$)`)
	backdropPatterns = []*regexp.Regexp{
		regexp.MustCompile(`\[(\w+)\] as backdrop for /Layer255/Layer([268])/CsgZone\d+\b`),
		regexp.MustCompile(`valid backdrop ID was specified: (\w+) .*?Backdrop for zone: /Layer255/Layer([268])/CsgZone\d+\b`),
	}
	bridge = regexp.MustCompile(`HighLevelGraph setup ([0-9]+) implicit bridges for zone ([268])\b`)
	zones  = [3]string{"2", "6", "8"}
)

const (
	graphInit    = "CompleteHighLevelGrapInit"
	graphInitAlt = "CompleteHighLevelGraphInit"
	chunkSize    = 256 << 10
	pollInterval = 500 * time.Millisecond
)
