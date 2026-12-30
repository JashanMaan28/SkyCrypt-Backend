package stats

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skycrypt/src/constants"
)

func TestSeaCreatureKillsAddUpLevels(t *testing.T) {
	kills := killsByMob(map[string]float64{
		"sea_walker": 5, "sea_walker_4": 7, "reindrake_100": 2,
		"pond_squid": 1, "pond_squid_1": 1, "pond_squid_300": 3,
	})
	for id, want := range map[string]float64{"sea_walker": 12, "reindrake": 2, "pond_squid": 2, "pond_squid_2": 3} {
		if kills[id] != want {
			t.Errorf("%s = %v, want %v", id, kills[id], want)
		}
	}
}

func TestEverySeaCreatureHasAnImage(t *testing.T) {
	for _, ids := range [][]string{constants.WATER_SEA_CREATURES, constants.LAVA_SEA_CREATURES} {
		for _, id := range ids {
			if constants.SEA_CREATURE_HEADS[id] != "" {
				continue
			}
			if _, err := os.Stat(filepath.Join("..", "..", "assets", "static", "sea_creatures", id+".webp")); err != nil {
				t.Error(err)
			}
		}
	}
}

func TestNewerSeaCreaturesAreListed(t *testing.T) {
	kills := killsByMob(map[string]float64{
		"frog_prince_132": 2, "tadgang_frog_8": 3, "tadgang_frog_10": 1, "giant_isopod": 1, "giant_isopod_186": 1, "sea_walker_4": 1,
	})
	got := map[string]int{}
	for _, creature := range seaCreatureKills(kills, constants.WATER_SEA_CREATURES) {
		got[creature.Id] = creature.Amount
		if _, isHead := constants.SEA_CREATURE_HEADS[creature.Id]; isHead != strings.Contains(creature.Texture, "/api/head/") {
			t.Errorf("%s has the picture %s", creature.Id, creature.Texture)
		}
	}
	if want := map[string]int{"frog_prince": 2, "tadgang_frog": 4, "giant_isopod": 2, "sea_walker": 1}; !maps.Equal(got, want) {
		t.Errorf("sea creatures = %v, want %v", got, want)
	}
}
