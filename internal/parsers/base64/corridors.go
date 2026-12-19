package base64

type corridor struct {
	model string
	width int
}

var corridors = [...]corridor{
	14: {"ConCornerShort01", 1},
	15: {"ConCrossShort01", 2},
	16: {"ConEWJunctionShort01", 2},
	17: {"ConEWStraightShort01", 1},
	18: {"ConEWStraightShort02", 1},
	19: {"ConNSJunctionShort01", 2},
	20: {"ConNSStraightShort01", 1},
	21: {"ConNSStraightShort02", 1},
	22: {"ConNSStraightShort03", 1},
	23: {"ConCornerShort02", 1},
	24: {"ConStraightEWGreenView", 1},
	25: {"ConCornerPersonalShuttleBay", 2},
	26: {"ConNSJunction03HallwayBattleZone", 2},
	27: {"ConNSJunction02TanksRoom", 2},
	28: {"ConNSStraightShort05", 1},
	29: {"ConEWJunctionShort02", 2},
	30: {"ConCornerShort03", 1},
	31: {"ConNSJunction01OxyGarden", 2},
	32: {"ConCorner01Nook", 1},
	33: {"ConNSStraightShort06", 1},
	34: {"ConNSJunction04Overgrown", 2},
	35: {"ConNSJunction05ShuttleCrash", 2},
	36: {"ConNSJunction06MonumentHalls", 3},
	37: {"ConNSJunction07MonumentShortPass", 2},
	38: {"ConNSJunction01Classroom", 2},
	39: {"ConNSStraightShortCollapsed01", 1},
}
