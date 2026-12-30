package constants

// MOB_NAMES are the names of mobs whose id says something else. stats.MobName takes most of those from the bestiary, so
// this only needs the ones it doesn't name well.
var MOB_NAMES = map[string]string{
	"pond_squid":            "Squid",
	"unburried_zombie":      "Crypt Ghoul",
	"zealot_enderman":       "Zealot",
	"invisible_creeper":     "Sneaky Creeper",
	"generator_ghast":       "Minion Ghast",
	"generator_magma_cube":  "Minion Magma Cube",
	"generator_slime":       "Minion Slime",
	"brood_mother_spider":   "Broodmother",
	"obsidian_wither":       "Obsidian Defender",
	"sadan_statue":          "Terracotta",
	"diamond_guy":           "Angry Archaeologist",
	"tentaclees":            "Fels",
	"master_diamond_guy":    "Master Angry Archaeologist",
	"master_sadan_statue":   "Master Terracotta",
	"master_tentaclees":     "Master Fels",
	"maxor":                 "Necron",
	"pig_rider":             "Taurus",
	"chicken_deep":          "Rider of the Deep",
	"guardian_emperor":      "The Loch Emperor",
	"zombie_miner":          "Abyssal Miner",
	"small_mithril_grubber": "Mithril Grubber",
	"pond_squid_2":          "Plhlegblast",
	"pond_squid_300":        "Plhlegblast",
	"hellwisp":              "Hellwisp", // Its family is "Tentacle".
	// Renamed in 0.28. Hypixel kept the ids.
	"deep_sea_protector": "Outpost Protector",
	"guardian_defender":  "Hub Guardian",
}
