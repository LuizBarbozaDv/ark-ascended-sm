package main

// Textos em inglês do Config Editor. As chaves são a Key do INI (labels e
// descrições), o nome do grupo em português e o id da aba.

var schemaEN = map[string][2]string{ // Key -> {label, descrição}
	// XP
	"XPMultiplier":                      {"Overall XP", "Multiplies all experience gained."},
	"KillXPMultiplier":                  {"Kill XP", ""},
	"HarvestXPMultiplier":               {"Harvest XP", ""},
	"CraftXPMultiplier":                 {"Crafting XP", ""},
	"GenericXPMultiplier":               {"Generic XP", "XP gained passively over time."},
	"SpecialXPMultiplier":               {"Special XP", "Explorer notes, bosses and special events."},
	"bAllowUnlimitedRespecs":            {"Unlimited mindwipes", "Allows using Mindwipe Tonic without the cooldown."},
	"bAutoUnlockAllEngrams":             {"Unlock all engrams", "Every engram unlocked without spending points."},
	"OverrideMaxExperiencePointsPlayer": {"Max player XP", "Empty = game default limit."},
	"OverrideMaxExperiencePointsDino":   {"Max dino XP", "Empty = game default limit."},
	// Coleta
	"HarvestAmountMultiplier":          {"Harvest amount", "How much each hit yields."},
	"HarvestHealthMultiplier":          {"Resource health", "Higher = trees and rocks take more hits (more total yield)."},
	"ResourcesRespawnPeriodMultiplier": {"Resource respawn time", "Lower = faster."},
	"PlayerHarvestingDamageMultiplier": {"Player harvesting damage", ""},
	"DinoHarvestingDamageMultiplier":   {"Dino harvesting damage", ""},
	"UseOptimizedHarvestingHealth":     {"Optimized harvesting", "Reduces lag when resource health is high."},
	"ItemStackSizeMultiplier":          {"Stack size", "How many items fit in each slot."},
	"CropGrowthSpeedMultiplier":        {"Crop growth", ""},
	"CropDecaySpeedMultiplier":         {"Crop decay speed", ""},
	// Doma
	"TamingSpeedMultiplier":            {"Taming speed", "Multiplies taming progress."},
	"DinoCharacterFoodDrainMultiplier": {"Dino food drain", "Higher = dinos eat faster, which speeds up knockout taming."},
	"WildDinoTorporDrainMultiplier":    {"Wild dino torpor drain", "Lower = knocked-out dinos wake up more slowly."},
	"MaxTamedDinos":                    {"Max tamed dinos on the server", ""},
	"MaxPersonalTamedDinos":            {"Max dinos per tribe", "0 = no per-tribe limit."},
	"TamedDinoDamageMultiplier":        {"Tamed dino damage", ""},
	"TamedDinoResistanceMultiplier":    {"Tamed dino resistance", "Lower = they take less damage."},
	// Breeding
	"MatingIntervalMultiplier":                    {"Mating cooldown", "Lower = faster. Time until the female can mate again."},
	"MatingSpeedMultiplier":                       {"Mating speed", "How fast the mating bar fills."},
	"LayEggIntervalMultiplier":                    {"Egg laying interval", "Lower = faster. Unfertilized eggs."},
	"EggHatchSpeedMultiplier":                     {"Egg hatch speed", "Also speeds up mammal gestation."},
	"BabyMatureSpeedMultiplier":                   {"Maturation speed", "Baby to adult."},
	"BabyFoodConsumptionSpeedMultiplier":          {"Baby food consumption", ""},
	"BabyCuddleIntervalMultiplier":                {"Imprint interval", "Lower = faster. With fast maturation, lower it too so there's time to imprint."},
	"BabyCuddleGracePeriodMultiplier":             {"Imprint grace period", "Extra time to care for the baby before losing imprint."},
	"BabyCuddleLoseImprintQualitySpeedMultiplier": {"Imprint loss when late", ""},
	"BabyImprintAmountMultiplier":                 {"Imprint per cuddle", "How much imprint each cuddle gives."},
	"BabyImprintingStatScaleMultiplier":           {"Imprint stat bonus", ""},
	"AllowAnyoneBabyImprintCuddle":                {"Anyone can imprint", "Not only whoever claimed the egg/baby."},
	"DisableImprintDinoBuff":                      {"Disable imprint bonus when riding", ""},
	// Jogador
	"PlayerDamageMultiplier":                  {"Player damage", ""},
	"PlayerResistanceMultiplier":              {"Player resistance", "Lower = takes less damage."},
	"PlayerCharacterWaterDrainMultiplier":     {"Water drain", ""},
	"PlayerCharacterFoodDrainMultiplier":      {"Food drain", ""},
	"PlayerCharacterStaminaDrainMultiplier":   {"Stamina drain", ""},
	"PlayerCharacterHealthRecoveryMultiplier": {"Health recovery", ""},
	"HairGrowthSpeedMultiplier":               {"Hair growth", ""},
	// Dinos
	"DinoDamageMultiplier":                  {"Wild dino damage", ""},
	"DinoResistanceMultiplier":              {"Wild dino resistance", "Lower = they take less damage."},
	"DinoCountMultiplier":                   {"Wild dino count", ""},
	"DinoCharacterStaminaDrainMultiplier":   {"Stamina drain", ""},
	"DinoCharacterHealthRecoveryMultiplier": {"Health recovery", ""},
	"PoopIntervalMultiplier":                {"Poop interval", "Lower = faster."},
	"AllowSpeedLeveling":                    {"Allow speed leveling", ""},
	"AllowFlyerSpeedLeveling":               {"Allow flyer speed leveling", ""},
	"DisableCryopodFridgeRequirement":       {"Deploy cryopods without a cryofridge", "Allows releasing a dino from its cryopod without being near a powered cryofridge."},
	"DisableCryopodEnemyCheck":              {"Use cryopods with enemies nearby", "In PvP, allows storing and releasing dinos even with enemies nearby."},
	"CryopodNerfDuration":                   {"Cryo sickness duration (seconds)", "How long a dino stays weakened after leaving the cryopod in PvP. 0 = no cryo sickness. Empty = game default."},
	// Estruturas
	"StructureResistanceMultiplier":       {"Structure resistance", "Lower = they take less damage."},
	"StructureDamageMultiplier":           {"Structure damage (turrets etc.)", ""},
	"bDisableStructurePlacementCollision": {"Build without collision", ""},
	"bAllowPlatformSaddleMultiFloors":     {"Multi-floor platform saddles", ""},
	"AlwaysAllowStructurePickup":          {"Always allow pickup", ""},
	"StructurePickupTimeAfterPlacement":   {"Pickup time (s)", ""},
	"ForceAllStructureLocking":            {"Lock everything by default", ""},
	"TheMaxStructuresInRange":             {"Max structures in range", ""},
	"AllowCaveBuildingPvE":                {"Build in caves (PvE)", ""},
	"DisableStructureDecayPvE":            {"Disable decay (PvE)", ""},
	"PvEStructureDecayPeriodMultiplier":   {"Time until decay (PvE)", "Higher = abandoned structures take longer to disappear."},
	// Itens e loot
	"ClampItemStats": {"Clamp item stats like official", "Weapons, saddles and armor get the same cap as official servers " +
		"(armor and damage ItemStatClamps = 19800). Existing items above the cap are reduced permanently: back up the save first."},
	"SupplyCrateLootQualityMultiplier":        {"Supply drop loot quality", ""},
	"FishingLootQualityMultiplier":            {"Fishing loot quality", ""},
	"GlobalSpoilingTimeMultiplier":            {"Spoiling time", "Higher = food lasts longer."},
	"GlobalItemDecompositionTimeMultiplier":   {"Time items stay on the ground", ""},
	"GlobalCorpseDecompositionTimeMultiplier": {"Time corpses stay on the ground", ""},
	// Mundo
	"DifficultyOffset":           {"Difficulty (offset)", ""},
	"OverrideOfficialDifficulty": {"Official difficulty", "5 = dinos up to level 150; 10 = up to 300."},
	"DayCycleSpeedScale":         {"Day cycle speed", ""},
	"DayTimeSpeedScale":          {"Daytime speed", ""},
	"NightTimeSpeedScale":        {"Nighttime speed", ""},
	// Regras
	"ServerPVE":                {"PvE mode", ""},
	"AllowFlyerCarryPvE":       {"Flyers can carry in PvE", ""},
	"EnablePvPGamma":           {"Allow gamma in PvP", ""},
	"AutoSavePeriodMinutes":    {"Auto-save (minutes)", ""},
	"KickIdlePlayersPeriod":    {"Kick idle players after (s)", ""},
	"PreventDownloadSurvivors": {"Block survivor downloads", ""},
	"PreventDownloadItems":     {"Block item downloads", ""},
	"PreventDownloadDinos":     {"Block dino downloads", ""},
	"AllowThirdPersonPlayer":   {"Allow third person", ""},
	"ServerCrosshair":          {"Crosshair", ""},
	"ShowMapPlayerLocation":    {"Show position on map", ""},
	"ShowFloatingDamageText":   {"Floating damage numbers", ""},
	"globalVoiceChat":          {"Global voice chat", ""},
	"proximityChat":            {"Proximity chat", ""},
	"alwaysNotifyPlayerJoined": {"Notify when someone joins", ""},
	"alwaysNotifyPlayerLeft":   {"Notify when someone leaves", ""},
	"Message":                  {"Message of the day", ""},
	"Duration":                 {"Message of the day duration (s)", ""},
}

var groupEN = map[string]string{
	"Taxas de XP":         "XP rates",
	"Engramas e níveis":   "Engrams and levels",
	"Recursos":            "Resources",
	"Itens e plantação":   "Items and crops",
	"Velocidade de doma":  "Taming speed",
	"Limites":             "Limits",
	"Acasalamento":        "Mating",
	"Ovos e crescimento":  "Eggs and maturation",
	"Imprint":             "Imprint",
	"Combate":             "Combat",
	"Necessidades":        "Needs",
	"Selvagens":           "Wild",
	"Todos os dinos":      "All dinos",
	"Criopods":            "Cryopods",
	"Resistência e dano":  "Resistance and damage",
	"Construção":          "Building",
	"Decay":               "Decay",
	"Limite de atributos": "Item stat cap",
	"Loot":                "Loot",
	"Tempo de vida":       "Lifetime",
	"Dificuldade":         "Difficulty",
	"Dia e noite":         "Day and night",
	"Modo de jogo":        "Game mode",
	"Interface":           "Interface",
	"Chat e avisos":       "Chat and notices",
}

var tabEN = map[string][2]string{ // id -> {label, descrição}
	"xp":         {"XP", "Experience earned by players and dinos, and engram rules."},
	"coleta":     {"Harvesting", "Resource amounts, respawn and stack size."},
	"doma":       {"Taming", "Taming speed and tamed dino limits."},
	"breeding":   {"Breeding", "Mating, eggs, maturation and imprint."},
	"jogador":    {"Player", "Survivor damage, resistance and consumption."},
	"dinos":      {"Dinos", "Wild and tamed dinos."},
	"estruturas": {"Structures", "Building, decay and limits."},
	"loot":       {"Items and loot", "Item stat cap, loot quality and item lifetime."},
	"mundo":      {"World", "Difficulty and day/night cycle."},
	"regras":     {"Rules", "PvE/PvP, interface, chat and message of the day."},
}

// local devolve a opção com os textos no idioma atual.
func (s Setting) local() Setting {
	if !isEN() {
		return s
	}
	if t, ok := schemaEN[s.Key]; ok {
		s.Label, s.Desc = t[0], t[1]
	}
	if g, ok := groupEN[s.Group]; ok {
		s.Group = g
	}
	return s
}

func localSchema() []Setting {
	out := make([]Setting, len(Schema))
	for i, s := range Schema {
		out[i] = s.local()
	}
	return out
}

func localTabs() []ConfigTab {
	out := make([]ConfigTab, len(ConfigTabs))
	copy(out, ConfigTabs)
	if isEN() {
		for i := range out {
			if t, ok := tabEN[out[i].ID]; ok {
				out[i].Label, out[i].Desc = t[0], t[1]
			}
		}
	}
	return out
}
