package stats

import (
	"encoding/json"
	"slices"
	"testing"

	"skycrypt/src/constants"
	"skycrypt/src/models"

	skycrypttypes "github.com/SkyCryptWebsite/SkyCrypt-Types"
)

func TestAbilityLevelForAddsUpLevelCosts(t *testing.T) {
	legendary := []int{1, 1, 1, 2, 2, 2, 3, 3, 4, 5}
	tests := []struct {
		name   string
		table  []int
		amount int
		want   int
	}{
		{name: "nothing syphoned", table: legendary, amount: 0, want: 0},
		{name: "one shard is level one", table: legendary, amount: 1, want: 1},
		{name: "between two levels", table: legendary, amount: 4, want: 3},
		{name: "exactly enough for the next level", table: legendary, amount: 5, want: 4},
		{name: "one short of the last level", table: legendary, amount: 23, want: 9},
		{name: "maxed", table: legendary, amount: 24, want: 10},
		{name: "more than the maximum", table: legendary, amount: 100, want: 10},
		{name: "unknown rarity", table: nil, amount: 5, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := abilityLevelFor(tt.table, tt.amount); got != tt.want {
				t.Fatalf("abilityLevelFor(%d) = %d, want %d", tt.amount, got, tt.want)
			}
		})
	}
}

func TestHuntingListsItsTools(t *testing.T) {
	var known map[string]models.ProcessedHypixelItem
	if err := json.Unmarshal([]byte(`{
		"ABYSMAL_LASSO":           {"category": "LASSO", "museum_data": {"category": "HUNTING"}},
		"BASIC_FISHING_NET":       {"category": "FISHING_NET", "museum_data": {"category": "HUNTING"}},
		"NEX_TITANUM":             {"category": "AXE", "museum_data": {"category": "HUNTING"}},
		"RETIA_BASICA":            {"category": "TRAP", "museum_data": {"category": "HUNTING"}},
		"SMALL_POCKET_BLACK_HOLE": {"category": "DEPLOYABLE", "museum_data": {"category": "HUNTING"}},
		"TALBOTS_THEODOLITE":      {"museum_data": {"category": "HUNTING"}},
		"PELT_BELT":               {"category": "BELT", "museum_data": {"category": "HUNTING"}},
		"FIG_AXE":                 {"category": "AXE", "museum_data": {"category": "FORAGING"}}
	}`), &known); err != nil {
		t.Fatal(err)
	}
	previous := constants.ItemsSnapshot()
	constants.SetItems(known)
	t.Cleanup(func() { constants.SetItems(previous) })

	var items []models.ProcessedItem
	for id := range known {
		item := models.ProcessedItem{DisplayName: id}
		item.Tag = &skycrypttypes.Tag{ExtraAttributes: &skycrypttypes.ExtraAttributes{Id: id}}
		items = append(items, item)
	}
	gear := GetAttributeShards(&skycrypttypes.Member{}, items).Gear

	names := func(items []models.StrippedItem) []string {
		output := []string{}
		for _, item := range items {
			output = append(output, item.DisplayName)
		}
		slices.Sort(output)
		return output
	}
	if got, want := names(gear.Tools), []string{"ABYSMAL_LASSO", "BASIC_FISHING_NET", "NEX_TITANUM", "RETIA_BASICA", "SMALL_POCKET_BLACK_HOLE"}; !slices.Equal(got, want) {
		t.Errorf("tools = %v, want %v", got, want)
	}
	if got, want := names(gear.Misc), []string{"TALBOTS_THEODOLITE"}; !slices.Equal(got, want) {
		t.Errorf("misc = %v, want %v", got, want)
	}
	if gear.Equipment.Belt == nil || gear.Equipment.Belt.DisplayName != "PELT_BELT" {
		t.Errorf("belt = %+v, want the Pelt Belt", gear.Equipment.Belt)
	}
}
