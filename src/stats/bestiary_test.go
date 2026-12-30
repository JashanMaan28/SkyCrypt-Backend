package stats

import (
	"os"
	"testing"

	notenoughupdates "skycrypt/src/NotEnoughUpdates"
	neu "skycrypt/src/models/NEU"
	neustats "skycrypt/src/stats/neu"

	skycrypttypes "github.com/SkyCryptWebsite/SkyCrypt-Types"
)

// Needs a NEU checkout, like TestActivePetStatsMatchesGetPets.
func TestBestiaryFamilyKills(t *testing.T) {
	root := os.Getenv("NEU_REPO_ROOT")
	if root == "" {
		t.Skip("NEU_REPO_ROOT not set")
	}
	t.Chdir(root)
	if err := notenoughupdates.ParseNEURepository(); err != nil {
		t.Fatal(err)
	}

	member := &skycrypttypes.Member{Bestiary: &skycrypttypes.Bestiary{Kills: map[string]int{"watcher_summon_undead_1": 3, "master_watcher_summon_undead_2": 4}}}
	if kills := GetBestiaryFamily(member, "Undead").Kills; kills != 7 {
		t.Errorf("blood mob kills = %d, want 7", kills)
	}
}

// NEU lists some mobs without all of their levels, and Hypixel changes levels now and then.
func TestBestiaryCountsLevelsNEUDoesNotList(t *testing.T) {
	bestiary := neustats.FormatBestiaryConstants(neu.NEUBestiaryRaw{Islands: map[string]neu.NEUBestiaryRawIslandData{
		"mythological_creatures": {Mobs: []neu.NEUBestiaryRawMob{{Name: "§aCretan Bull", Mobs: []string{"cretan_bull_70", "cretan_bull_40", "cretan_bull_150"}}}},
		"crimson_isle":           {Mobs: []neu.NEUBestiaryRawMob{{Name: "§aBlaze", Mobs: []string{"blaze_25", "blaze_70", "bezal_80"}}}},
		"mining_3": {Mobs: []neu.NEUBestiaryRawMob{
			{Name: "§aDiamond Goblin", Mobs: []string{"goblin_500"}},
			{Name: "§aGolden Goblin", Mobs: []string{"goblin_50"}},
		}},
	}})
	kills := killsByListedID(map[string]int{
		"cretan_bull_40": 1, "cretan_bull_95": 2, "cretan_bull_150": 4,
		"blaze_1": 1, "blaze_15": 1, "blaze_70": 2, "bezal_80": 4,
		"goblin_50": 1, "goblin_500": 2, "goblin_100": 4,
		"unknown_mob_5": 1,
	}, bestiary.LowestLevels)

	want := map[string]int{
		"Cretan Bull":    7, // 95 isn't listed
		"Blaze":          6, // the ones of a Blaze Minion (1) and Bal (15) don't count
		"Diamond Goblin": 2, // 100 could be either goblin
		"Golden Goblin":  1,
	}
	for _, island := range bestiary.Islands {
		for _, family := range island.Mobs {
			got := 0
			for _, id := range family.Mobs {
				got += kills[id]
			}
			if got != want[family.Name] {
				t.Errorf("%s = %d kills, want %d", family.Name, got, want[family.Name])
			}
		}
	}
}

// Needs a NEU checkout, like TestActivePetStatsMatchesGetPets.
func TestEpicMythologicalCreaturesCount(t *testing.T) {
	root := os.Getenv("NEU_REPO_ROOT")
	if root == "" {
		t.Skip("NEU_REPO_ROOT not set")
	}
	t.Chdir(root)
	if err := notenoughupdates.ParseNEURepository(); err != nil {
		t.Fatal(err)
	}

	member := &skycrypttypes.Member{Bestiary: &skycrypttypes.Bestiary{Kills: map[string]int{
		"cretan_bull_70": 1, "cretan_bull_95": 2, "stranded_nymph_95": 3, "minos_hunter_80": 3,
	}}}
	for _, family := range GetBestiary(member).Categories["mythological_creatures"].Mobs {
		switch family.Name {
		case "Cretan Bull", "Stranded Nymph", "Minos Hunter":
			if family.Kills != 3 {
				t.Errorf("%s = %d kills, want 3", family.Name, family.Kills)
			}
		}
	}
}

// Needs a NEU checkout, like TestActivePetStatsMatchesGetPets.
func TestMobName(t *testing.T) {
	root := os.Getenv("NEU_REPO_ROOT")
	if root == "" {
		t.Skip("NEU_REPO_ROOT not set")
	}
	t.Chdir(root)
	if err := notenoughupdates.ParseNEURepository(); err != nil {
		t.Fatal(err)
	}

	for id, want := range map[string]string{
		"batty_witch":            "Crazy Witch",
		"gorf":                   "gorF",
		"sniper_skeleton":        "Sniper",
		"master_sniper_skeleton": "Master Sniper",
		"young_dragon":           "Young Dragon", // its family is every dragon
		"zealot_enderman":        "Zealot",
		"hellwisp":               "Hellwisp",
		"someone_new":            "Someone New",
	} {
		if got := MobName(id); got != want {
			t.Errorf("MobName(%q) = %q, want %q", id, got, want)
		}
	}
}
