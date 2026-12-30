package neustats

import (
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
