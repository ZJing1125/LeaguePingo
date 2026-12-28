package livegame

import (
	_ "embed"
	"encoding/json"
	"strconv"
	"strings"
)

// Items are public Riot metadata, independent of the older graphics catalog.
//
//go:embed items.json
var itemData []byte

type item struct {
	Name             string `json:"name"`
	Total            int    `json:"total"`
	Purchasable      bool   `json:"purchasable"`
	From             []int  `json:"from"`
	Into             []int  `json:"into"`
	Maps             []int  `json:"maps"`
	RequiredChampion string `json:"requiredChampion,omitempty"`
	RequiredAlly     string `json:"requiredAlly,omitempty"`
	SpecialRecipe    int    `json:"specialRecipe,omitempty"`
}

type itemCatalog struct {
	Version              string         `json:"version"`
	Source               string         `json:"source"`
	SourceSHA256         string         `json:"sourceSha256"`
	ChampionSource       string         `json:"championSource"`
	ChampionSourceSHA256 string         `json:"championSourceSha256"`
	Champions            map[int]string `json:"champions"`
	Items                map[int]item   `json:"items"`
}

var bundledItems = func() itemCatalog {
	var c itemCatalog
	if json.Unmarshal(itemData, &c) != nil {
		return itemCatalog{}
	}
	return c
}()

func patch(v string) string {
	p := strings.Split(v, ".")
	if len(p) < 2 {
		return ""
	}
	major, e1 := strconv.ParseUint(p[0], 10, 16)
	minor, e2 := strconv.ParseUint(p[1], 10, 16)
	if e1 != nil || e2 != nil || major == 0 {
		return ""
	}
	return strconv.FormatUint(major, 10) + "." + strconv.FormatUint(minor, 10)
}

func sameSeason(a, b string) bool {
	x, _, _ := strings.Cut(patch(a), ".")
	y, _, _ := strings.Cut(patch(b), ".")
	return x != "" && x == y
}
