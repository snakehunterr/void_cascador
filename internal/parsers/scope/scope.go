package scope

import (
	"regexp"
	"slices"
	"strings"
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
)

type scope struct {
	rooms      roomCatalog
	bridgeKeys map[string]string
	scopes     []string
	backdrops  map[string]string
}

func New() (*scope, error) {
	rooms, err := loadCatalog()
	if err != nil {
		return nil, err
	}
	p := &scope{rooms: rooms}
	p.Reset()
	return p, nil
}

func (p *scope) Reset() {
	p.scopes = nil
	p.bridgeKeys = make(map[string]string)
	p.backdrops = make(map[string]string)
}

func (p *scope) RoomAt(i int) (Room, string) {
	zone := zones[i]
	if len(p.scopes) == len(zones) {
		scope := p.scopes[i]
		return p.rooms.byScope[scope], "scope=" + scope
	}
	key := p.bridgeKeys[zone]
	if r, ok := p.rooms.byBridges[key]; ok {
		return r, "bridges=" + key
	}
	name := p.backdrops[zone]
	if scope := p.rooms.backdropScope[name]; scope != "" {
		return p.rooms.byScope[scope], "backdrop=" + name
	}
	if key != "" {
		return Room{}, "bridges=" + key
	}
	return Room{}, ""
}

func (p *scope) Feed(s string) bool {
	if m := roomScope.FindStringSubmatch(s); m != nil {
		if _, known := p.rooms.byScope[m[1]]; known && !slices.Contains(p.scopes, m[1]) {
			p.scopes = append(p.scopes, m[1])
		}
	}
	for _, pattern := range backdropPatterns {
		if m := pattern.FindStringSubmatch(s); m != nil && p.rooms.backdropScope[m[1]] != "" {
			old, exists := p.backdrops[m[2]]
			if !exists || old == m[1] {
				p.backdrops[m[2]] = m[1]
			} else {
				p.backdrops[m[2]] = ""
			}
		}
	}
	if m := bridge.FindStringSubmatch(s); m != nil {
		p.bridgeKeys[m[2]] = m[1]
	}

	return len(p.scopes) == 0 && len(p.bridgeKeys) == len(zones) || strings.Contains(s, graphInit) || strings.Contains(s, graphInitAlt)
}
