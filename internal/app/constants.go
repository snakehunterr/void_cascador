package app

import "time"

const (
	hideAfter     = 2
	cleanse       = "Cleansed aura set for pillar at Vector("
	batch         = "LevelLoader, added batch /Lotus/Levels/Proc/"
	cascade       = batch + "Zariman/ZarimanDirectionalSurvival/"
	firstReward   = "ZarimanSurvivalMission.lua: Gave reward tier 1 at "
	portalTrigger = "TeleportToElevatorScriptTrigger"
	completed     = "Zariman Survival (Void Cascade): State Change: MISSION_COMPLETED"
	ended         = "GameRulesImpl - changing state from SS_ENDING to SS_ENDED"
)

const (
	chunkSize    = 256 << 10
	pollInterval = 500 * time.Millisecond
)
