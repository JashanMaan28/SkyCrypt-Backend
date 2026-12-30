package stats

import (
	"fmt"
	notenoughupdates "skycrypt/src/NotEnoughUpdates"
	"skycrypt/src/constants"
	"skycrypt/src/models"
	neu "skycrypt/src/models/NEU"
	neustats "skycrypt/src/stats/neu"
	"skycrypt/src/utility"
	"slices"
	"strconv"
	"strings"

	skycrypttypes "github.com/SkyCryptWebsite/SkyCrypt-Types"
)

// MobName names the mob an id without a level stands for.
func MobName(id string) string {
	if name, ok := constants.MOB_NAMES[id]; ok {
		return name
	}
	mob, master := strings.CutPrefix(id, "master_")
	if name, ok := notenoughupdates.Constants().Bestiary.MobNames[mob]; ok {
		if master {
			return "Master " + name
		}
		return name
	}
	return utility.TitleCase(id)
}

// killsByListedID moves kills of a level NEU doesn't list to one it does: the Epic Cretan Bull is cretan_bull_95, and
// NEU goes from 70 to 150. Levels below the lowest listed one stay out, as those are other mobs: a Blaze Minion's
// blaze_1 is no Crimson Isle Blaze.
func killsByListedID(kills map[string]int, lowestLevels map[string]int) map[string]int {
	output := make(map[string]int, len(kills))
	for id, count := range kills {
		name, level, _ := neustats.SplitMobID(id)
		if lowest, ok := lowestLevels[name]; ok && level > lowest {
			id = fmt.Sprintf("%s_%d", name, lowest)
		}
		output[id] += count
	}
	return output
}

func GetBestiaryFamily(userProfile *skycrypttypes.Member, mobName string) *models.BestiaryMobOutput {
	bestiaryConstants := notenoughupdates.Constants().Bestiary.Islands
	if userProfile.Bestiary == nil {
		return &models.BestiaryMobOutput{}
	}

	bestiary := killsByListedID(userProfile.Bestiary.Kills, notenoughupdates.Constants().Bestiary.LowestLevels)

	for _, category := range bestiaryConstants {
		for _, mob := range category.Mobs {
			if mob.Name == mobName {
				mobOutput := models.BestiaryMobOutput{} // All we care about is kills (Dungeons)
				for _, mobId := range mob.Mobs {
					mobOutput.Kills += bestiary[mobId]
				}
				return &mobOutput
			}
		}
	}

	return &models.BestiaryMobOutput{}
}

func getCategoryMobs(bestiaryKills map[string]int, mobs []neu.BestiaryMob) []models.BestiaryMobOutput {
	mobOutputs := make([]models.BestiaryMobOutput, 0)
	brackets := notenoughupdates.Constants().Bestiary.Brackets
	for _, mobData := range mobs {
		kills := 0
		for _, mobName := range mobData.Mobs {
			kills += bestiaryKills[mobName]
		}

		mobBracket := brackets[strconv.Itoa(mobData.Bracket)]
		nextTierKills := 0
		tier := 0
		maxTier := slices.Index(mobBracket, mobData.Cap)
		if maxTier == -1 {
			maxTier = len(mobBracket)
		} else {
			maxTier++
		}

		for i, bracketKills := range mobBracket {
			if kills < bracketKills && bracketKills <= mobData.Cap {
				nextTierKills = bracketKills
				tier = i
				break
			}
		}

		if nextTierKills == 0 {
			tier = maxTier
		}

		mobOutput := models.BestiaryMobOutput{
			Name:          mobData.Name,
			Texture:       mobData.Texture,
			Kills:         kills,
			NextTierKills: nextTierKills,
			MaxKills:      mobData.Cap,
			Tier:          tier,
			MaxTier:       maxTier,
		}

		mobOutputs = append(mobOutputs, mobOutput)
	}

	return mobOutputs
}

func GetBestiary(userProfile *skycrypttypes.Member) *models.BestiaryOutput {
	output := &models.BestiaryOutput{
		Categories: make(map[string]models.BestiaryCategoryOutput),
	}

	if userProfile.Bestiary == nil {
		userProfile.Bestiary = &skycrypttypes.Bestiary{Kills: make(map[string]int)}
	}
	kills := killsByListedID(userProfile.Bestiary.Kills, notenoughupdates.Constants().Bestiary.LowestLevels)

	for categoryId, categoryData := range notenoughupdates.Constants().Bestiary.Islands {
		categoryData := models.BestiaryCategoryOutput{
			Name:    categoryData.Name,
			Texture: categoryData.Texture,
			Mobs:    getCategoryMobs(kills, categoryData.Mobs),
		}

		tiers, maxTiers := 0, 0
		for _, mob := range categoryData.Mobs {
			tiers += mob.Tier
			maxTiers += mob.MaxTier
			if mob.Kills > 0 {
				categoryData.MobsUnlocked++
			}

			if mob.Tier >= mob.MaxTier {
				categoryData.MobsMaxed++
			}
		}

		output.FamiliesUnlocked += categoryData.MobsUnlocked
		output.FamiliesCompleted += categoryData.MobsMaxed

		output.FamilyTiers += tiers
		output.MaxFamilyTiers += maxTiers
		output.TotalFamilies += len(categoryData.Mobs)

		output.Categories[categoryId] = categoryData
	}

	output.Level = float64(output.FamilyTiers) / 10.0
	output.MaxLevel = float64(output.MaxFamilyTiers) / 10.0

	return output
}
