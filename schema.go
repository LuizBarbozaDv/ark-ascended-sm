package main

// Opções do Config Editor. Cada opção pertence a uma aba (Tab) e a um bloco
// dentro dela (Group). Para pôr uma opção nova no painel, basta uma linha aqui.

type Setting struct {
	ID      string  `json:"id"`
	File    string  `json:"file"` // gus = GameUserSettings.ini | game = Game.ini
	Section string  `json:"section"`
	Key     string  `json:"key"`
	Type    string  `json:"type"` // float | int | bool | string
	Default string  `json:"default"`
	Tab     string  `json:"tab"`
	Group   string  `json:"group"`
	Label   string  `json:"label"`
	Desc    string  `json:"desc,omitempty"`
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
	Step    float64 `json:"step"`
	Rate    bool    `json:"rate,omitempty"`    // entra na "taxa rápida" da aba
	Inverse bool    `json:"inverse,omitempty"` // menor = mais rápido (taxa rápida aplica 1/x)
}

type ConfigTab struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Icon      string `json:"icon"`
	Desc      string `json:"desc"`
	QuickRate bool   `json:"quickRate"` // mostra os botões 1x 2x 3x 5x 10x
}

var ConfigTabs = []ConfigTab{
	{"xp", "XP", "star", "Experiência ganha por jogadores e dinos, e regras de engramas.", true},
	{"coleta", "Coleta", "pickaxe", "Quantidade de recursos, respawn e tamanho dos stacks.", true},
	{"doma", "Doma", "paw", "Velocidade de taming e limites de dinos domados.", true},
	{"breeding", "Breeding", "egg", "Acasalamento, ovos, crescimento e imprint.", true},
	{"jogador", "Jogador", "user", "Dano, resistência e consumo do sobrevivente.", false},
	{"dinos", "Dinos", "dino", "Dinos selvagens e domados.", false},
	{"estruturas", "Estruturas", "home", "Construção, decay e limites.", false},
	{"loot", "Itens e loot", "box", "Limite de atributos, qualidade do loot e tempo de vida dos itens.", false},
	{"mundo", "Mundo", "globe", "Dificuldade e ciclo de dia e noite.", false},
	{"regras", "Regras", "shield", "PvE/PvP, interface, chat e mensagem do dia.", false},
}

const (
	secServer = "ServerSettings"
	secMode   = "/script/shootergame.shootergamemode"
	secMOTD   = "MessageOfTheDay"
)

// --- construtores ---

func mult(file, key, label string) Setting {
	sec := secServer
	if file == "game" {
		sec = secMode
	}
	return Setting{File: file, Section: sec, Key: key, Type: "float", Default: "1.0", Label: label, Min: 0, Max: 10, Step: 0.1}
}

func flag(file, key, def, label string) Setting {
	s := mult(file, key, label)
	s.Type, s.Default, s.Min, s.Max, s.Step = "bool", def, 0, 0, 0
	return s
}

func integer(file, key, def, label string, min, max, step float64) Setting {
	s := mult(file, key, label)
	s.Type, s.Default, s.Min, s.Max, s.Step = "int", def, min, max, step
	return s
}

func (s Setting) def(v string) Setting               { s.Default = v; return s }
func (s Setting) rng(min, max, step float64) Setting { s.Min, s.Max, s.Step = min, max, step; return s }
func (s Setting) rate() Setting                      { s.Rate = true; return s }
func (s Setting) inv() Setting                       { s.Inverse = true; return s }
func (s Setting) desc(d string) Setting              { s.Desc = d; return s }
func (s Setting) in(section string) Setting          { s.Section = section; return s }
func (s Setting) str() Setting                       { s.Type, s.Min, s.Max, s.Step = "string", 0, 0, 0; return s }
func group(tab, name string, items ...Setting) []Setting {
	for i := range items {
		items[i].Tab, items[i].Group = tab, name
	}
	return items
}

const (
	menorMaisRapido = "Menor = mais rápido."
	gus             = "gus"
	game            = "game"
)

var Schema = func() []Setting {
	var all []Setting
	add := func(items []Setting) { all = append(all, items...) }

	// ---------- XP ----------
	add(group("xp", "Taxas de XP",
		mult(gus, "XPMultiplier", "XP geral").rate().rng(0, 20, 0.1).desc("Multiplica toda a experiência ganha."),
		mult(game, "KillXPMultiplier", "XP por abate").rate().rng(0, 20, 0.1),
		mult(game, "HarvestXPMultiplier", "XP por coleta").rate().rng(0, 20, 0.1),
		mult(game, "CraftXPMultiplier", "XP por craft").rate().rng(0, 20, 0.1),
		mult(game, "GenericXPMultiplier", "XP genérico").rate().rng(0, 20, 0.1).desc("XP ganho passivamente com o tempo."),
		mult(game, "SpecialXPMultiplier", "XP especial").rate().rng(0, 20, 0.1).desc("Explorer notes, chefes e eventos especiais."),
	))
	add(group("xp", "Engramas e níveis",
		flag(game, "bAllowUnlimitedRespecs", "False", "Mindwipe ilimitado").desc("Permite usar a Mindwipe Tonic sem o tempo de espera."),
		flag(game, "bAutoUnlockAllEngrams", "False", "Desbloquear todos os engramas").desc("Todos os engramas liberados sem gastar pontos."),
		integer(gus, "OverrideMaxExperiencePointsPlayer", "", "XP máximo do jogador", 0, 0, 1).desc("Vazio = limite padrão do jogo."),
		integer(gus, "OverrideMaxExperiencePointsDino", "", "XP máximo dos dinos", 0, 0, 1).desc("Vazio = limite padrão do jogo."),
	))

	// ---------- Coleta ----------
	add(group("coleta", "Recursos",
		mult(gus, "HarvestAmountMultiplier", "Quantidade coletada").rate().rng(0, 20, 0.1).desc("Quanto cada golpe rende."),
		mult(gus, "HarvestHealthMultiplier", "Vida dos recursos").rate().rng(0, 20, 0.1).desc("Maior = árvores e pedras aguentam mais golpes (rendem mais no total)."),
		mult(gus, "ResourcesRespawnPeriodMultiplier", "Tempo de respawn dos recursos").rate().inv().rng(0, 5, 0.05).desc(menorMaisRapido),
		mult(game, "PlayerHarvestingDamageMultiplier", "Dano de coleta do jogador").rng(0, 10, 0.1),
		mult(game, "DinoHarvestingDamageMultiplier", "Dano de coleta dos dinos").def("3.2").rng(0, 20, 0.1),
		flag(gus, "UseOptimizedHarvestingHealth", "False", "Coleta otimizada").desc("Reduz o lag quando a vida dos recursos está alta."),
	))
	add(group("coleta", "Itens e plantação",
		mult(gus, "ItemStackSizeMultiplier", "Tamanho dos stacks").rng(1, 100, 1).desc("Quantos itens cabem em cada slot."),
		mult(game, "CropGrowthSpeedMultiplier", "Crescimento das plantações").rate().rng(0, 20, 0.1),
		mult(game, "CropDecaySpeedMultiplier", "Velocidade de apodrecer das plantações").rng(0, 10, 0.1),
	))

	// ---------- Doma ----------
	add(group("doma", "Velocidade de doma",
		mult(gus, "TamingSpeedMultiplier", "Velocidade de taming").rate().rng(0, 50, 0.5).desc("Multiplica o progresso de doma."),
		mult(gus, "DinoCharacterFoodDrainMultiplier", "Fome dos dinos").rng(0, 10, 0.1).desc("Maior = dinos comem mais rápido, o que acelera a doma por inconsciência."),
		mult(game, "WildDinoTorporDrainMultiplier", "Perda de torpor dos selvagens").inv().rng(0, 5, 0.05).desc("Menor = o dino desmaiado acorda mais devagar."),
	))
	add(group("doma", "Limites",
		integer(gus, "MaxTamedDinos", "5000", "Máximo de dinos domados no servidor", 0, 20000, 100),
		integer(gus, "MaxPersonalTamedDinos", "0", "Máximo de dinos por tribo", 0, 2000, 10).desc("0 = sem limite por tribo."),
		mult(gus, "TamedDinoDamageMultiplier", "Dano dos domados").rng(0, 10, 0.1),
		mult(gus, "TamedDinoResistanceMultiplier", "Resistência dos domados").rng(0, 5, 0.05).desc("Menor = recebem menos dano."),
	))

	// ---------- Breeding ----------
	add(group("breeding", "Acasalamento",
		mult(game, "MatingIntervalMultiplier", "Cooldown de acasalamento").rate().inv().rng(0, 5, 0.01).desc(menorMaisRapido+" Tempo até a fêmea poder cruzar de novo."),
		mult(game, "MatingSpeedMultiplier", "Velocidade de acasalamento").rate().rng(0, 50, 0.5).desc("Quão rápido a barra de acasalamento enche."),
		mult(game, "LayEggIntervalMultiplier", "Intervalo para botar ovos").inv().rng(0, 5, 0.05).desc(menorMaisRapido+" Ovos não fertilizados."),
	))
	add(group("breeding", "Ovos e crescimento",
		mult(game, "EggHatchSpeedMultiplier", "Velocidade de chocar ovos").rate().rng(0, 100, 1).desc("Também acelera a gestação dos mamíferos."),
		mult(game, "BabyMatureSpeedMultiplier", "Velocidade de crescimento").rate().rng(0, 100, 1).desc("Bebê até adulto."),
		mult(game, "BabyFoodConsumptionSpeedMultiplier", "Consumo de comida dos bebês").rng(0, 10, 0.1),
	))
	add(group("breeding", "Imprint",
		mult(game, "BabyCuddleIntervalMultiplier", "Intervalo entre imprints").rate().inv().rng(0, 5, 0.01).desc(menorMaisRapido+" Com crescimento rápido, baixe junto para dar tempo de imprintar."),
		mult(game, "BabyCuddleGracePeriodMultiplier", "Tolerância para o imprint").rng(0, 10, 0.1).desc("Tempo extra para cuidar antes de perder o imprint."),
		mult(game, "BabyCuddleLoseImprintQualitySpeedMultiplier", "Perda de imprint por atraso").rng(0, 10, 0.1),
		mult(game, "BabyImprintAmountMultiplier", "Imprint por cuidado").rng(0, 10, 0.1).desc("Quanto de imprint cada cuidado dá."),
		mult(game, "BabyImprintingStatScaleMultiplier", "Bônus de status do imprint").rng(0, 10, 0.1),
		flag(gus, "AllowAnyoneBabyImprintCuddle", "False", "Qualquer um pode imprintar").desc("Não só quem pegou o ovo/bebê."),
		flag(gus, "DisableImprintDinoBuff", "False", "Desativar bônus do imprint ao montar"),
	))

	// ---------- Jogador ----------
	add(group("jogador", "Combate",
		mult(gus, "PlayerDamageMultiplier", "Dano do jogador"),
		mult(gus, "PlayerResistanceMultiplier", "Resistência do jogador").rng(0, 5, 0.05).desc("Menor = recebe menos dano."),
	))
	add(group("jogador", "Necessidades",
		mult(gus, "PlayerCharacterWaterDrainMultiplier", "Consumo de água"),
		mult(gus, "PlayerCharacterFoodDrainMultiplier", "Consumo de comida"),
		mult(gus, "PlayerCharacterStaminaDrainMultiplier", "Consumo de stamina"),
		mult(gus, "PlayerCharacterHealthRecoveryMultiplier", "Recuperação de vida"),
		mult(game, "HairGrowthSpeedMultiplier", "Crescimento de cabelo"),
	))

	// ---------- Dinos ----------
	add(group("dinos", "Selvagens",
		mult(gus, "DinoDamageMultiplier", "Dano dos selvagens"),
		mult(gus, "DinoResistanceMultiplier", "Resistência dos selvagens").rng(0, 5, 0.05).desc("Menor = recebem menos dano."),
		mult(gus, "DinoCountMultiplier", "Quantidade de selvagens").rng(0, 5, 0.1),
	))
	add(group("dinos", "Todos os dinos",
		mult(gus, "DinoCharacterStaminaDrainMultiplier", "Consumo de stamina"),
		mult(gus, "DinoCharacterHealthRecoveryMultiplier", "Recuperação de vida"),
		mult(game, "PoopIntervalMultiplier", "Intervalo de fezes").inv().desc(menorMaisRapido),
		flag(gus, "AllowSpeedLeveling", "False", "Permitir upar velocidade"),
		flag(gus, "AllowFlyerSpeedLeveling", "False", "Permitir upar velocidade dos voadores"),
	))
	add(group("dinos", "Criopods",
		flag(gus, "DisableCryopodFridgeRequirement", "False", "Soltar criopods sem criofrio").desc("Permite soltar o dino do criopod sem estar perto de um criofrio ligado."),
		flag(gus, "DisableCryopodEnemyCheck", "False", "Usar criopods com inimigos por perto").desc("No PvP, permite guardar e soltar dinos mesmo com inimigos perto."),
		integer(gus, "CryopodNerfDuration", "", "Duração da cryo sickness (segundos)", 0, 600, 1).desc("Tempo que o dino fica fraco depois de sair do criopod no PvP. 0 = sem cryo sickness. Vazio = padrão do jogo."),
	))

	// ---------- Estruturas ----------
	add(group("estruturas", "Resistência e dano",
		mult(gus, "StructureResistanceMultiplier", "Resistência das estruturas").rng(0, 5, 0.05).desc("Menor = recebem menos dano."),
		mult(gus, "StructureDamageMultiplier", "Dano das estruturas (torretas etc.)"),
	))
	add(group("estruturas", "Construção",
		flag(game, "bDisableStructurePlacementCollision", "False", "Construir sem colisão"),
		flag(game, "bAllowPlatformSaddleMultiFloors", "False", "Plataformas com vários andares"),
		flag(gus, "AlwaysAllowStructurePickup", "False", "Sempre permitir recolher"),
		mult(gus, "StructurePickupTimeAfterPlacement", "Tempo para recolher (s)").def("30").rng(0, 600, 5),
		flag(gus, "ForceAllStructureLocking", "False", "Trancar tudo por padrão"),
		integer(gus, "TheMaxStructuresInRange", "10500", "Máximo de estruturas na área", 0, 50000, 500),
		flag(gus, "AllowCaveBuildingPvE", "False", "Construir em cavernas (PvE)"),
	))
	add(group("estruturas", "Decay",
		flag(gus, "DisableStructureDecayPvE", "False", "Desativar decay (PvE)"),
		mult(gus, "PvEStructureDecayPeriodMultiplier", "Tempo até o decay (PvE)").rng(0, 10, 0.1).desc("Maior = demora mais para estruturas abandonadas sumirem."),
	))

	// ---------- Itens e loot ----------
	add(group("loot", "Limite de atributos",
		flag(gus, clampKey, "False", "Limitar atributos dos itens como no oficial").desc("Armas, selas e armaduras ficam com o mesmo teto dos servidores oficiais "+
			"(ItemStatClamps de armadura e de dano = 19800). Itens que já existem acima do teto são reduzidos de forma permanente: faça backup do save antes."),
	))
	add(group("loot", "Loot",
		mult(game, "SupplyCrateLootQualityMultiplier", "Qualidade do loot dos drops").rng(1, 5, 0.1),
		mult(game, "FishingLootQualityMultiplier", "Qualidade do loot de pesca").rng(1, 5, 0.1),
	))
	add(group("loot", "Tempo de vida",
		mult(game, "GlobalSpoilingTimeMultiplier", "Tempo para estragar").desc("Maior = comida dura mais."),
		mult(game, "GlobalItemDecompositionTimeMultiplier", "Tempo de itens no chão"),
		mult(game, "GlobalCorpseDecompositionTimeMultiplier", "Tempo de corpos no chão"),
	))

	// ---------- Mundo ----------
	add(group("mundo", "Dificuldade",
		mult(gus, "DifficultyOffset", "Dificuldade (offset)").rng(0, 1, 0.05),
		mult(gus, "OverrideOfficialDifficulty", "Dificuldade oficial").def("5.0").rng(1, 10, 0.5).desc("5 = dinos até nível 150; 10 = até 300."),
	))
	add(group("mundo", "Dia e noite",
		mult(gus, "DayCycleSpeedScale", "Velocidade do ciclo").rng(0, 5, 0.05),
		mult(gus, "DayTimeSpeedScale", "Velocidade do dia").rng(0, 5, 0.05),
		mult(gus, "NightTimeSpeedScale", "Velocidade da noite").rng(0, 5, 0.05),
	))

	// ---------- Regras ----------
	add(group("regras", "Modo de jogo",
		flag(gus, "ServerPVE", "False", "Modo PvE"),
		flag(gus, "AllowFlyerCarryPvE", "False", "Voadores carregam no PvE"),
		flag(gus, "EnablePvPGamma", "False", "Permitir gamma no PvP"),
		mult(gus, "AutoSavePeriodMinutes", "Auto-save (minutos)").def("15").rng(5, 120, 5),
		mult(gus, "KickIdlePlayersPeriod", "Expulsar inativos após (s)").def("3600").rng(0, 14400, 300),
		flag(gus, "PreventDownloadSurvivors", "False", "Bloquear download de sobreviventes"),
		flag(gus, "PreventDownloadItems", "False", "Bloquear download de itens"),
		flag(gus, "PreventDownloadDinos", "False", "Bloquear download de dinos"),
	))
	add(group("regras", "Interface",
		flag(gus, "AllowThirdPersonPlayer", "True", "Permitir terceira pessoa"),
		flag(gus, "ServerCrosshair", "True", "Mira na tela"),
		flag(gus, "ShowMapPlayerLocation", "False", "Mostrar posição no mapa"),
		flag(gus, "ShowFloatingDamageText", "False", "Números de dano flutuantes"),
	))
	add(group("regras", "Chat e avisos",
		flag(gus, "globalVoiceChat", "False", "Chat de voz global"),
		flag(gus, "proximityChat", "False", "Chat por proximidade"),
		flag(gus, "alwaysNotifyPlayerJoined", "False", "Avisar quando alguém entra"),
		flag(gus, "alwaysNotifyPlayerLeft", "False", "Avisar quando alguém sai"),
		mult(gus, "Message", "Mensagem do dia").in(secMOTD).str().def(""),
		integer(gus, "Duration", "20", "Duração da mensagem do dia (s)", 5, 120, 5).in(secMOTD),
	))

	for i := range all {
		all[i].ID = all[i].File + "|" + all[i].Section + "|" + all[i].Key
	}
	return all
}()
