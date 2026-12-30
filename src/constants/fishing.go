package constants

var WATER_SEA_CREATURES = []string{
	// Regular
	"sea_walker",
	"pond_squid", // Squid
	"night_squid",
	"sea_guardian",
	"sea_witch",
	"sea_archer",
	"chicken_deep", // Rider of the Deep
	"catfish",
	"carrot_king",
	"agarimoo",
	"sea_leech",
	"water_hydra",
	"guardian_emperor", // The Loch Emperor

	// Hub
	"guardian_defender",  // Hub Guardian
	"deep_sea_protector", // Outpost Protector

	// Hotspot
	"manta_ray",
	"frog_man",
	"snapping_turtle",
	"blue_ringed_octopus",
	"wiki_tiki",

	// Oasis
	"oasis_rabbit",
	"oasis_sheep",

	// Crystal Hollows
	"water_worm",
	"poisoned_water_worm",
	"zombie_miner", // Abyssal Miner

	// Abandoned Quarry
	"bloated_mithril_grubber",
	"large_mithril_grubber",
	"medium_mithril_grubber",
	"small_mithril_grubber", // Mithril Grubber

	// Backwater Bayou
	"dumpster_diver",
	"trash_gobbler",
	"banshee",
	"bayou_sludge",
	"alligator",
	"titanoboa",

	// Lotus Atoll
	"atoll_croaker",
	"lotus_guardian",
	"gorf",
	"drowned_captain",
	"puddle_jumper",
	"frog_prince",

	// Moonglade Marsh
	"bogged",
	"wetwing_chicken", // Wetwing
	"tadgang_frog",    // Tadgang
	"ent",
	"nessie",

	// Torrhus Canyon
	"haggard",
	"brineling",
	"sprawl",
	"torrid",
	"silkbreeze",
	"giant_isopod",

	// Spooky Festival
	"scarecrow",
	"nightmare",
	"werewolf",
	"phantom_fisherman",
	"grim_reaper",

	// Winter
	"frozen_steve",
	"frosty_the_snowman",
	"grinch",
	"yeti",
	"nutcracker",
	"reindrake",

	// Fishing Festival
	"nurse_shark",
	"blue_shark",
	"tiger_shark",
	"great_white_shark",
}

// Without the Stridersurfer: it also spawns on land, and the kills don't say which ones were fished up.
var LAVA_SEA_CREATURES = []string{
	// Crimsone Isle
	"magma_slug",
	"moogma",
	"lava_leech",
	"pyroclastic_worm",
	"lava_flame",
	"fire_eel",
	"pig_rider",    // Taurus
	"pond_squid_2", // Plhlegblast
	"thunder",
	"lord_jawbus",

	// Hotspot
	"fried_chicken",
	"fireproof_witch",
	"fiery_scuttler",
	"volcanic_snail",
	"magma_pillar",
	"ragnarok",

	// Crystal Hollows
	"flaming_worm",
	"lava_blaze",
	"lava_pigman",
}

// SEA_CREATURE_HEADS stand in for sea creatures without a picture in assets/static/sea_creatures. They are the heads
// NEU's bestiary shows for them.
var SEA_CREATURE_HEADS = map[string]string{
	"atoll_croaker":   "a6b344c726cd93979ff5004909a1c1e52b5a41d56d2f4da51e6f69e42838238a",
	"lotus_guardian":  "22bcaceeb4162f400d44743315932ac820d3119ac8986a0161a726161ccc93fc",
	"gorf":            "b332de5ef7d18cad0173d88032e533c1d4fa0364bde4381c6528cc6284bd1b96",
	"drowned_captain": "468db13895743fd4d4f899ef910042b830c02ae7770e49a00990ae8202a1be8f",
	"puddle_jumper":   "471a243e531008b83938d02671e6f2644ad5dd53305babba2be124c5be2c1f11",
	"frog_prince":     "eb0bc941005a8a6eacd2fa04881cf3126aa3d68793488dac34a6d30b76447a19",
	"bogged":          "a3b9003ba2d05562c75119b8a62185c67130e9282f7acbac4bc2824c21eb95d9",
	"wetwing_chicken": "dbc0f7c9e926c320ba472d4a88763ef932a660c470f786ac0c04c15a78fd505f",
	"tadgang_frog":    "1608d86ffb297bf93b7190d24bc3b2dc094f8086740f7541a752fbe661f175fc",
	"ent":             "30519f79e5829136c3df10b6bd727db255717c87e5c102892ef67e7f46929515",
	"nessie":          "3d6c9f43510cb90d24493e07b7cf8ca9f54132d09a257f20b7048022e3b1b707",
	"haggard":         "837be7781a3ae4454f4670e1686dc17a07dd321d6f670ba80f91e391f0763321",
	"brineling":       "18ddf45f2a16e662c667541422cbbd944398b1a90c500b03308b1c99c10003d3",
	"sprawl":          "6bbe6a78b8b9b1bee4458fae633deca7dc9da31589b98903c9e871efcb416aea",
	"torrid":          "9da145254a59efce57186e6c99b64ba0e86803a4496cdbe8c96cc13dda71aa24",
	"silkbreeze":      "2630c3171c4028544ff979ba87fa03102aacbc1e917ace9984d8ee51a9bbd5ba",
	"giant_isopod":    "3fcb203b029aac4958407daf4072a01a353105162373ce7e559c669d78325bcb",
}
