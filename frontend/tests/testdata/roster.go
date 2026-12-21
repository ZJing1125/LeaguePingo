// Browser contract fixture. Only synthetic LCU inputs are used.
package main

import (
	"encoding/json"
	"os"

	"leaguepingo/internal/core"
)

func main() {
	players, err := core.ParseChampSelectRoster([]byte(`{
 "myTeam":[
 {"assignedPosition":"TOP","championId":23},
 {"assignedPosition":"JUNGLE","championId":64},
 {"assignedPosition":"MIDDLE","championPickIntent":103},
 {"assignedPosition":"BOTTOM","championId":51},
 {"assignedPosition":"UTILITY","championId":117}],
 "theirTeam":[{"championId":81}]}`))
	if err != nil {
		panic(err)
	}
	if err = json.NewEncoder(os.Stdout).Encode(players); err != nil {
		panic(err)
	}
}
