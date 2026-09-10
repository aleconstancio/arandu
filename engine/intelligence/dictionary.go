/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package intelligence

// stopwords is a robust map of common Brazilian Portuguese words and Discord slang
// with low semantic value for focus/topic extraction.
var stopwords = map[string]bool{
	// Articles
	"o": true, "a": true, "os": true, "as": true,
	"um": true, "uma": true, "uns": true, "umas": true,

	// Prepositions & Contractions
	"de": true, "do": true, "da": true, "dos": true, "das": true,
	"em": true, "no": true, "na": true, "nas": true,
	"para": true, "pra": true, "pro": true, "pras": true, "pros": true,
	"por": true, "pelo": true, "pela": true, "pelos": true, "pelas": true,
	"com": true, "sem": true, "sob": true, "sobre": true, "ate": true, "até": true,
	"ante": true, "apos": true, "após": true, "contra": true, "desde": true,
	"entre": true, "perante": true, "tras": true, "trás": true,
	"num": true, "numa": true, "nuns": true, "numas": true,
	"daqui": true, "daquela": true, "daquele": true, "disso": true, "disto": true,

	// Pronouns
	"eu": true, "tu": true, "ele": true, "ela": true,
	"nos": true, "nós": true, "vos": true, "vós": true,
	"eles": true, "elas": true, "me": true, "te": true, "se": true,
	"lhe": true, "lhes": true, "mim": true, "ti": true, "si": true,
	"este": true, "esta": true, "estes": true, "estas": true,
	"esse": true, "essa": true, "esses": true, "essas": true,
	"aquele": true, "aquela": true, "aqueles": true, "aquelas": true,
	"isto": true, "isso": true, "aquilo": true,
	"meu": true, "minha": true, "meus": true, "minhas": true,
	"teu": true, "tua": true, "teus": true, "tuas": true,
	"seu": true, "sua": true, "seus": true, "suas": true,
	"nosso": true, "nossa": true, "nossos": true, "nossas": true,
	"vosso": true, "vossa": true, "vossos": true, "vossas": true,
	"quem": true, "que": true, "q": true, "qual": true, "quais": true,
	"quanto": true, "quanta": true, "quantos": true, "quantas": true,
	"cujo": true, "cuja": true, "cujos": true, "cujas": true,
	"onde": true, "oq": true, "algum": true, "alguma": true, "alguns": true, "algumas": true,
	"nenhum": true, "nenhuma": true, "nenhuns": true, "nenhumas": true,
	"todo": true, "toda": true, "todos": true, "todas": true,
	"outro": true, "outra": true, "outros": true, "outras": true,
	"muito": true, "muita": true, "muitos": true, "muitas": true, "mt": true, "mto": true,
	"pouco": true, "pouca": true, "poucos": true, "poucas": true,
	"certo": true, "certa": true, "certos": true, "certas": true,
	"vario": true, "varia": true, "vários": true, "várias": true,
	"tanto": true, "tanta": true, "tantos": true, "tantas": true,
	"algo": true, "alguem": true, "alguém": true, "nada": true, "ninguem": true, "ninguém": true,
	"tudo": true, "cada": true, "outrem": true,
	"voce": true, "você": true, "vcs": true, "vocês": true,

	// Conjunctions
	"e": true, "mas": true, "porem": true, "porém": true, "todavia": true, "contudo": true,
	"entretanto": true, "ou": true, "ora": true, "quer": true, "logo": true, "portanto": true,
	"porque": true, "pq": true, "pois": true, "como": true, "caso": true,
	"embora": true, "consoante": true, "conforme": true, "segundo": true, "quando": true, "qnd": true,
	"enquanto": true, "mal": true,

	// Common Verbs & Inflections
	"ser": true, "sou": true, "é": true, "somos": true, "são": true, "sao": true,
	"era": true, "fui": true, "foi": true, "fomos": true, "foram": true,
	"estar": true, "estou": true, "ta": true, "tá": true, "estamos": true, "estão": true, "estao": true,
	"to": true, "tô": true, "tava": true, "esteve": true, "estive": true,
	"ter": true, "tenho": true, "tem": true, "temos": true, "têm": true, "tinha": true, "teve": true,
	"haver": true, "ha": true, "há": true, "houve": true,
	"fazer": true, "faço": true, "faz": true, "fazemos": true, "fazem": true, "fez": true, "feito": true,
	"ir": true, "vou": true, "vai": true, "vamos": true, "vão": true, "vao": true,
	"vir": true, "venho": true, "vem": true, "viemos": true, "vêm": true,
	"poder": true, "posso": true, "pode": true, "podemos": true, "podem": true, "pôde": true,
	"dever": true, "devo": true, "deve": true, "devemos": true, "devem": true,
	"querer": true, "quero": true, "queremos": true, "querem": true, "quis": true,
	"saber": true, "sei": true, "sabe": true, "sabemos": true, "sabem": true, "soube": true,
	"dizer": true, "digo": true, "diz": true, "disse": true,
	"ver": true, "vejo": true, "vê": true, "vemos": true, "vêem": true, "vi": true, "viu": true,
	"dar": true, "dou": true, "dá": true, "damos": true, "dão": true, "dei": true, "deu": true,
	"ficar": true, "fico": true, "fica": true, "ficamos": true, "ficam": true, "ficou": true,
	"parecer": true, "parece": true, "parecem": true, "pareceu": true,
	"passar": true, "passa": true, "passamos": true, "passam": true, "passou": true,
	"chegar": true, "chega": true, "chegamos": true, "chegam": true, "chegou": true,

	// Adverbs & Particles
	"nao": true, "não": true, "sim": true, "mais": true, "menos": true, "tambem": true, "também": true, "tbm": true, "tb": true,
	"ainda": true, "ja": true, "já": true, "agora": true, "nunca": true, "sempre": true, "talvez": true,
	"aqui": true, "ali": true, "la": true, "lá": true, "ai": true, "aí": true,
	"assim": true, "então": true, "entao": true, "bastante": true,
	"tao": true, "tão": true, "quase": true, "apenas": true, "somente": true, "ne": true, "né": true,
	"sla": true, "sl": true,

	// Discord & Casual Slang (The requested injection)
	"mano": true, "cara": true, "vei": true, "véi": true, "tlgd": true, "pdp": true,
	"kkk": true, "kkkk": true, "kkkkk": true, "kkkkkk": true,
	"rs": true, "haha": true, "hahaha": true, "tipo": true,
	"dps": true, "blz": true, "bom": true, "ruim": true,
}
