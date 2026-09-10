/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package intelligence

type weightedKeywords struct {
	Primary   []string // Weight 5
	Secondary []string // Weight 1
}

var pillars = map[Category]weightedKeywords{
	Theology: {
		Primary: []string{
			"teológico", "teologia", "tomismo", "perenialismo", "agnosticismo", "agnóstico", "ateísmo", "teísmo", "eucaristia", "dogma", "ortodoxia", "liturgia", "reformado",
			"catolicismo", "católico", "magistério", "mariologia", "transubstanciação", "tridentino", "concílio", "santa sé", "canonização", "papa", "papado",
			"protestantismo", "protestante", "luterano", "calvinista", "batista", "presbiteriano", "pentecostalismo", "neopentecostal", "sola scriptura", "sola fide", "cinco solas", "reforma protestante",
			"apologética", "heresia", "apostasia", "ecumenismo", "sínodo", "paróquia", "dioceses", "clero",
		},
		Secondary: []string{
			"deus", "igreja", "jesus", "cristo", "bíblia", "divino", "sagrado", "pastor", "dízimo", "são pedro", "religião", "religioso", "sagrada", "escritura", "espirito santo", "evangelho", "cristianismo", "cristão", "cristã",
			"padre", "bispo", "vaticano", "missa", "rosário", "virgem maria", "santo", "santa", "purgatório", "sacramento", "confissão",
			"evangélico", "crente", "culto", "louvor", "pregação", "denominação", "testemunho", "ungido", "unção", "providência", "graça",
		},
	},
	Ontology: {
		Primary: []string{
			"metafísica", "metafísico", "ontologia", "imanência", "imanente", "platão", "heidegger", "kantismo", "fenomenologia", "hermenêutica", "nietzsche", "schopenhauer", "idealismo", "niilismo", "epicurismo",
			"estruturalismo", "pós-estruturalismo", "deleuze", "guattari", "foucault", "lacan", "derrida", "baudrillard", "barthes", "saussure", "levi-strauss", "judith butler", "teoria queer", "desconstrução", "desconstrucionismo", "biopolítica", "micropolítica", "rizoma", "esquizoanálise", "logocentrismo", "panóptico", "dispositivo", "genealogia", "simulacro",
		},
		Secondary: []string{
			"ser", "existência", "essência", "natureza", "realidade", "alma", "transcendência", "matéria", "forma", "substância", "vazio", "nada", "filosofia",
			"signo", "significante", "significado", "discurso", "poder", "sujeito", "subjetividade", "performatividade", "episteme", "estruturas", "diferença",
		},
	},
	Spiritualism: {
		Primary:   []string{"egrégora", "reencarnação", "transcendental", "ancestrais", "caosmose", "gnosticismo", "hermetismo", "ocultismo", "astrologia", "umbanda", "candomblé"},
		Secondary: []string{"espiritual", "espírita", "cruzadas", "templários", "espíritos", "energia", "karma", "chakra", "tarot", "mediunidade"},
	},
	Geopolitics: {
		Primary:   []string{"geopolítica", "irredentismo", "soberania", "imperialismo", "multipolaridade", "hegemonia", "brics", "otan", "onu"},
		Secondary: []string{"israel", "rússia", "ucrânia", "território", "guerra", "poder global", "nação", "fronteira", "diplomacia", "conflito armado", "palestina", "eua", "china"},
	},
	InstitutionalPolitics: {
		Primary: []string{
			"constitucional", "maquiavelismo", "maquiavel", "bolsonarista", "petista", "parlamentar", "parlamentarismo", "presidencialismo", "judiciarismo", "ativismo judicial",
			"bolsonarismo", "lulismo", "voto impresso", "urnas eletrônicas", "impeachment", "golpismo", "militante", "militância", "partisan", "supremo",
			"conservadorismo", "tradicionalismo", "progressismo", "soberanismo", "irredentismo", "nacionalismo", "globalismo",
		},
		Secondary: []string{
			"política", "estado", "contrato", "lei", "direito", "liberdade", "poder", "sociedade", "democracia", "anarquia", "justiça", "propriedade", "lula", "bolsonaro", "governo", "leis", "direitos", "toffoli", "presidente", "vitória", "stf", "dino", "flávio dino", "xandão", "moraes", "alexandre de moraes", "kassio nunes", "zema", "tarcísio", "congresso", "senado", "câmara", "ministro", "prefeito", "governador", "votação", "eleição", "eleitoral", "mandato", " pt ", " pl ", " psol ", " novo ", " mdb ", " psd ", " união brasil ", " pco ", " up ", "haddad", "alckmin", "pacheco", "lira", "gilmar mendes", "barroso", "fux", "renan santos", "kim kataguiri", "kataguiri",
			"direitista", "esquerdista", "centrão", "polarização", "militante", "militância", "ativismo", "oposição", "situação", "base aliada", "clã bolsonaro", "filhos do lula", "gleisi", "boulos", "nikolas", "zambelli", "tábata", "freixo", "ponte", "diálogo",
		},
	},
	Socioeconomics: {
		Primary: []string{
			"socioeconomia", "neoliberal", "proletariado", "burguesia", "ancap", "keynesianismo", "desenvolvimentismo", "fiscalismo", "arcabouço fiscal", "teto de gastos", "reforma tributária",
			"escola austríaca", "liberalismo econômico", "comunismo", "socialismo", "marxismo", "leninismo", "maoísmo", "capitalismo",
			"marxismo-leninismo", "trotskismo", "stalinismo", "hoxhaismo", "guevarismo", "eurocomunismo", "centralismo democrático", "materialismo dialético", "materialismo histórico", "mais-valia", "luta de classes", "ditadura do proletariado", "vanguarda revolucionária", "revolução permanente",
		},
		Secondary: []string{
			"imposto", "tributo", "mbl", "brasil", "brasileiro", "classe operária", "capital", "dinheiro", "pagar", "faria lima", "day trade", "trabalhadores", "trabalho", "trabalhar", "pcc", "organização criminosa", "tráfico",
			"esquerda", "direita", "marx", "hayek", "mises", "rothbard", "privatização", "estatização", "serviço público", "pobreza", "fome", "inflação", "juros", "bc", "copom", "selic", "dividendos", "bitcoin", "clt", "previdência", "agronegócio", "agro", "mst", "reforma agrária",
			"engels", "lenin", "trotsky", "stalin", "mao zedong", "gramsci", "luxemburgo", "frente ampla", "conciliação de classes", "soberana", "jones manoel", "ian neves", "elias jabbour", "história cabeluda", "gaiofato", "comuna", "soviete", "internacional", "manifesto comunista", "o capital",
		},
	},
	Logic: {
		Primary:   []string{"silogismo", "falácia", "premissa", "paradoxo", "sofisma", "dedução", "indução", "ad hominem", "espantalho", "maiêutica", "ônus da prova", "dialética"},
		Secondary: []string{"lógica", "razão", "argumento", "verdade", "pensamento", "crítica", "evidência", "critério", "conceitual", "definição", "definir", "conclusão", "lógico", "racional", "irracional", "coerência"},
	},
	ScienceMethod: {
		Primary:   []string{"epistemologia", "epistemológico", "determinismo", "empirismo", "cartesiano", "causalidade", "karl popper", "falsificacionismo", "pseudociência", "física quântica", "relatividade"},
		Secondary: []string{"ciência", "método", "conhecimento", "tecnologia", "causa", "consequência", "experimental", "teoria", "científico", "pesquisa", "dados", "hipótese", "algoritmo", "ia", "inteligência artificial"},
	},
	VirtueEthics: {
		Primary:   []string{"estoicismo", "temperança", "prudência", "aristóteles", "ética a nicômaco", "eudaimonia"},
		Secondary: []string{"ética", "moral", "virtude", "vício", "coragem", "caráter", "sabedoria", "justiça"},
	},
	MoralSystems: {
		Primary:   []string{"utilitarismo", "hedonismo", "kant", "imperativo categórico", "deontologia"},
		Secondary: []string{"bem", "mal", "valor", "dever", "escolha", "julgamento", "certo", "errado"},
	},
	Humor: {
		Primary:   []string{"lmfao", "zoeira"},
		Secondary: []string{"kkk", "rsrs", "haha", "engraçado", "meme", "lol", "piada", "risada", "engraçada", "lmao"},
	},
	Relationships: {
		Primary:   []string{"relacionamento", "tinder", "webnamoro", "redflag", "ghosting", "casamento", "divórcio", "date", "namoro"},
		Secondary: []string{"mãe", "pai", "irmão", "irmã", "amigo", "amiga", "família", "casa", "namorada", "namorado", "gente", "pessoa", "pessoal", "alguém", "vocês", "nós", "eles", "vida", "dormir", "comer", "fome", "sono", "chuva", "sol", "coke", "red bull", "café", "cara", "mano", "parça", "brother", "todo mundo"},
	},
	MetaServer: {
		Primary:   []string{"moderação", "mencionar", "confraria filosófica", "chat geral", "regras do servidor"},
		Secondary: []string{"bot", "discord", "canal", "cargo", "ban", "mute", "mod", "adm", "mods", "adms", "ticket", "tag", "servidor", "server", "chat", "geral", "anúncio", "ping", "call", "mic", "fone", "áudio", "vídeo", "confraria", "mensagem", "resposta", "host", "instância"},
	},
	Greetings: {
		Primary:   []string{"welcome", "saudações"},
		Secondary: []string{"bom dia", "boa noite", "boa tarde", "oi", "olá", "salve", "tchau", "flw", "fui", "até mais", "bem vindo", "opa", "obrigado", "obrigada", "vlw", "por favor", "tmj"},
	},
	Entertainment: {
		Primary:   []string{"cinema", "youtube", "twitch", "podcast", "streamer", "manga"},
		Secondary: []string{"filme", "série", "anime", "jogo", "game", "jogar", "música", "livro", "ler", "história", "arte", "vídeo", "foto", "netflix", "spotify"},
	},
	WorkStudy: {
		Primary:   []string{"universidade", "programação", "home office", "concurso", "enem", "tcc", "freela", "engenharia", "medicina", "direito"},
		Secondary: []string{"trabalho", "trabalhar", "estudo", "estudar", "escola", "faculdade", "prova", "curso", "código", "dinheiro", "pagar", "salário", "chefe", "empresa", "vaga", "entrevista"},
	},
	Debate: {
		Primary:   []string{"concordo", "discordo", "exatamente"},
		Secondary: []string{"sim", "não", "exato", "verdade", "acho que", "na minha opinião", "faz sentido", "com certeza", "talvez", "depende", "foda", "pior", "ponto de vista", "interessante", "realmente", "achei", "literalmente", "infelizmente", "complicado"},
	},
	InternetCulture: {
		Primary: []string{"redpill", "chad", "shitpost", "tankar", "intankavel", "intankável", "larp", "based", "doomer", "coomer", "soyjak", "mofobaba", "midwit", "aceleracionismo", "acc", "incel"},
		Secondary: []string{
			"<:", "cringe", "baseado", "nerd", "gado", "flop", "hype", "medium", "reels", "prints", "gemini", "mapa astral", "internet", "perfil", "avatar", "tenor", "gif", "https://tenor.com", "lindo", "w/l", "cope", "seethe", "mald", "kek", "pog", "clown", "🤡", "purismo", "revanchismo", "doomerismo",
			"juro", "jurou", "juroo", "juro veyr", "veyr", "veyrr", "babado", "grito", "morto", "passada", "poc", "stan twitter", "diva pop", "serviu", "habla", "hablou", "pajubá",
		},
	},
	Conflict: {
		Primary:   []string{"cala a boca", "burro", "desonesto", "desonestidade", "má fé", "ma fe", "preguiça de leitura", "preguica de leitura"},
		Secondary: []string{"porra", "caralho", "merda", "porrada", "idiota", "puta", "cu", "desgraça", "lixo", "otário", "entendeu nada", "não sabe", "nao sabe", "mentira", "fake", "ofensa", "ofender", "ataque", "ataque pessoal", "tá viajando", "ta viajando", "agressão", "ofensivo", "atacar", "mierda", "asqueroso", "desprezível", "problematizando", "bullying", "imundo", "brioco", "bosta", "tmnc", "fdp", "vtnc"},
	},
	Inquiry: {
		Primary:   []string{"alguém sabe", "pode explicar", "queria saber", "explicar"},
		Secondary: []string{"como ", "onde ", "por que ", "oq ", "qual ", "você acha", "vc acha", "o que é", "?", "entendi", "entender", "confuso", "confundindo", "dúvida", "pergunta"},
	},
}

func isHigherPriorityCategory(candidate, current Category) bool {
	if categoryPrimaryPriority(candidate) != categoryPrimaryPriority(current) {
		return categoryPrimaryPriority(candidate) < categoryPrimaryPriority(current)
	}
	return categoryIndex(candidate) < categoryIndex(current)
}

func categoryPrimaryPriority(category Category) int {
	switch {
	case category == Conflict:
		return 0
	case category == Inquiry:
		return 1
	case isDenseCategory(category):
		return 2
	default:
		return 3
	}
}

func categorySupplementaryPriority(category Category) int {
	switch {
	case category == Conflict:
		return 0
	case isDenseCategory(category):
		return 1
	case category == Inquiry || category == Debate:
		return 2
	default:
		return 3
	}
}

func isDenseCategory(category Category) bool {
	switch category {
	case Theology, Ontology, Spiritualism,
		Geopolitics, InstitutionalPolitics, Socioeconomics,
		Logic, ScienceMethod, VirtueEthics, MoralSystems,
		Conflict, ConceptualInquiry, DeepDebate, Debate:
		return true
	default:
		return false
	}
}

func categoryIndex(category Category) int {
	for idx, current := range orderedCategories {
		if current == category {
			return idx
		}
	}
	return len(orderedCategories) + 1
}
