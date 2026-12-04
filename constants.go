package main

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
	bridge = regexp.MustCompile(`HighLevelGraph setup ([0-9]+) implicit bridges for zone ([268])\b`)
	zones  = [3]string{"2", "6", "8"}
)

const (
	graphInit    = "CompleteHighLevelGrapInit"
	graphInitAlt = "CompleteHighLevelGraphInit"
	maxLineSize  = 1 << 20
	chunkSize    = 256 << 10
	anchorSize   = 64
	pollInterval = 500 * time.Millisecond
	warzagUsers  = "Library/Application Support/Warzag/Prefixes/warframe-arm64/drive_c/users"
	logSuffix    = "AppData/Local/Warframe/EE.log"
)
