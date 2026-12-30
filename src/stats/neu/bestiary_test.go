package neustats

import (
	"maps"
	"testing"

	neu "skycrypt/src/models/NEU"
)

func TestBestiaryUsesTheNewNames(t *testing.T) {
	bestiary := FormatBestiaryConstants(neu.NEUBestiaryRaw{Islands: map[string]neu.NEUBestiaryRawIslandData{
		"fishing": {HasSubcategories: true, SubcategoryIslands: map[string]neu.NEUBestiaryRawIslandData{
			"fishing": {Mobs: []neu.NEUBestiaryRawMob{{Name: "§aGuardian Defender"}, {Name: "§aDeep Sea Protector"}, {Name: "§aSea Walker"}}},
		}},
	}})
	for i, want := range []string{"Hub Guardian", "Outpost Protector", "Sea Walker"} {
		if got := bestiary.Islands["fishing_fishing"].Mobs[i].Name; got != want {
			t.Errorf("family %d = %q, want %q", i, got, want)
		}
	}
}

func TestMobNamesOfFamiliesWithOneMob(t *testing.T) {
	got := FormatBestiaryConstants(neu.NEUBestiaryRaw{Islands: map[string]neu.NEUBestiaryRawIslandData{
		"hub":  {Mobs: []neu.NEUBestiaryRawMob{{Name: "§aCrypt Ghoul", Mobs: []string{"unburried_zombie_30"}}, {Name: "§6Golden Ghoul", Mobs: []string{"unburried_zombie_60"}}}},
		"end":  {Mobs: []neu.NEUBestiaryRawMob{{Name: "§aDragon", Mobs: []string{"young_dragon_100", "old_dragon_100"}}, {Name: "§aFlint Skeleton", Mobs: []string{"respawning_skeleton_2"}}}},
		"tomb": {Mobs: []neu.NEUBestiaryRawMob{{Name: "§aSniper", Mobs: []string{"sniper_skeleton_43", "master_sniper_skeleton_43"}}}},
	}}).MobNames
	if want := map[string]string{"respawning_skeleton": "Flint Skeleton", "sniper_skeleton": "Sniper"}; !maps.Equal(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
}
