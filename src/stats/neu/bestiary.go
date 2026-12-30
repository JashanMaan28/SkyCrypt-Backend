package neustats

import (
	"fmt"
	"maps"
	neu "skycrypt/src/models/NEU"
	"skycrypt/src/utility"
	"strconv"
	"strings"
)

// SplitMobID splits a mob id such as "cretan_bull_95" into the mob's name and its level.
func SplitMobID(id string) (name string, level int, ok bool) {
	i := strings.LastIndexByte(id, '_')
	if i <= 0 {
		return id, 0, false
	}
	parsed, err := strconv.ParseUint(id[i+1:], 10, 31)
	if err != nil {
		return id, 0, false
	}
	return id[:i], int(parsed), true
}

// lowestLevels finds the lowest level of every mob name. A name two families share is left out, since only the level
// tells them apart: goblin_50 is a Golden Goblin and goblin_500 a Diamond Goblin.
func lowestLevels(islands map[string]neu.BestiaryCategory) map[string]int {
	lowest, families, shared := map[string]int{}, map[string]*neu.BestiaryMob{}, map[string]bool{}
	for _, island := range islands {
		for i := range island.Mobs {
			family := &island.Mobs[i]
			for _, id := range family.Mobs {
				name, level, ok := SplitMobID(id)
				if !ok {
					continue
				}
				if other := families[name]; other != nil && other != family {
					shared[name] = true
				}
				families[name] = family
				if known, seen := lowest[name]; !seen || level < known {
					lowest[name] = level
				}
			}
		}
	}
	for name := range shared {
		delete(lowest, name)
	}
	return lowest
}

// mobNames names the mobs whose family is theirs alone, which a mob and its Master Mode version count as. The name of
// any other family fits none of its mobs: a Young Dragon's is "Dragon".
func mobNames(islands map[string]neu.BestiaryCategory) map[string]string {
	names, ambiguous := map[string]string{}, map[string]bool{}
	for _, island := range islands {
		for _, family := range island.Mobs {
			mobs := map[string]bool{}
			for _, id := range family.Mobs {
				mob, _, _ := SplitMobID(id)
				mobs[strings.TrimPrefix(mob, "master_")] = true
			}
			for mob := range mobs {
				if other, seen := names[mob]; len(mobs) > 1 || (seen && other != family.Name) {
					ambiguous[mob] = true
				}
				names[mob] = family.Name
			}
		}
	}
	maps.DeleteFunc(names, func(mob, _ string) bool { return ambiguous[mob] })
	return names
}

// renamedMobs are names 0.28 changed and NEU still has the old way.
var renamedMobs = map[string]string{
	"Deep Sea Protector": "Outpost Protector",
	"Guardian Defender":  "Hub Guardian",
}

func mobName(mob neu.NEUBestiaryRawMob) string {
	name := utility.GetRawLore(mob.Name)
	if renamed, ok := renamedMobs[name]; ok {
		return renamed
	}
	return name
}

func GetTexture(mob neu.NEUBestiaryRawMob) string {
	if mob.Texture == "" {
		return fmt.Sprintf("%s/api/item/%s", utility.GetDomain(), mob.Item)
	}

	skinHash := utility.GetSkinHash(mob.Texture)
	if skinHash == "" {
		return fmt.Sprintf("%s/api/item/BARRIER", utility.GetDomain())
	}

	return fmt.Sprintf("%s/api/head/%s", utility.GetDomain(), skinHash)
}

func GetIslandTexture(island neu.NEUBestiaryRawIslandData) string {
	if island.Icon.Texture == "" {
		return fmt.Sprintf("%s/api/item/%s", utility.GetDomain(), island.Icon.Item)
	}

	return fmt.Sprintf("%s/api/head/%s", utility.GetDomain(), utility.GetSkinHash(island.Icon.Texture))
}

func FormatBestiaryConstants(bestiaryConstants neu.NEUBestiaryRaw) neu.BestiaryConstants {
	formatted := neu.BestiaryConstants{
		Brackets: bestiaryConstants.Brackets,
		Islands:  make(map[string]neu.BestiaryCategory),
	}

	for name, islandData := range bestiaryConstants.Islands {
		if islandData.HasSubcategories {
			for subcategoryName, subcategoryMobs := range islandData.SubcategoryIslands {
				category := neu.BestiaryCategory{
					Name:    utility.GetRawLore(subcategoryName),
					Texture: GetIslandTexture(islandData),
					Mobs:    make([]neu.BestiaryMob, len(subcategoryMobs.Mobs)),
				}

				for i, mob := range subcategoryMobs.Mobs {
					category.Mobs[i] = neu.BestiaryMob{
						Name:    mobName(mob),
						Texture: GetTexture(mob),
						Cap:     mob.Cap,
						Mobs:    mob.Mobs,
						Bracket: mob.Bracket,
					}
				}

				formatted.Islands[fmt.Sprintf("%s_%s", name, subcategoryName)] = category
			}
			continue
		}

		category := neu.BestiaryCategory{
			Name:    utility.GetRawLore(islandData.Name),
			Texture: GetIslandTexture(islandData),
			Mobs:    make([]neu.BestiaryMob, len(islandData.Mobs)),
		}

		for i, mob := range islandData.Mobs {
			category.Mobs[i] = neu.BestiaryMob{
				Name:    mobName(mob),
				Texture: GetTexture(mob),
				Cap:     mob.Cap,
				Mobs:    mob.Mobs,
				Bracket: mob.Bracket,
			}
		}

		formatted.Islands[name] = category
	}

	formatted.LowestLevels = lowestLevels(formatted.Islands)
	formatted.MobNames = mobNames(formatted.Islands)

	return formatted
}
