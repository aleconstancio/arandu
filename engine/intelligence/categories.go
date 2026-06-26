/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package intelligence

import "github.com/aleconstancio/talos/engine/core/classification"

// Category is an alias for classification.Category for backward compatibility.
type Category = classification.Category

const (
	// Core Philosophy - Destrinchado
	Theology              Category = "Teologia & Religião"
	Ontology              Category = "Ontologia & Existência"
	Spiritualism          Category = "Espiritualidade & Esoterismo"
	Geopolitics           Category = "Geopolítica & Poder"
	InstitutionalPolitics Category = "Política Institucional"
	Socioeconomics        Category = "Socioeconomia & Mercado"
	Logic                 Category = "Lógica & Argumentação"
	ScienceMethod         Category = "Ciência & Método"
	VirtueEthics          Category = "Ética das Virtudes"
	MoralSystems          Category = "Sistemas Morais"
	Humor                 Category = "Humor & Risadas"
	Relationships         Category = "Vida & Relacionamentos"
	MetaServer            Category = "Meta & Servidor"
	Greetings             Category = "Protocolo & Saudações"
	Entertainment         Category = "Entretenimento & Mídia"
	WorkStudy             Category = "Trabalho & Estudo"
	Debate                Category = "Debate & Concordância" // Deprecated/Base
	DeepDebate            Category = "Sustentação Teórica"
	SocialDebate          Category = "Apoio Social"
	QuickDebate           Category = "Concordância Rápida"
	InternetCulture       Category = "Cultura da Internet"
	Conflict              Category = "Conflito & Provocação"
	Inquiry               Category = "Dúvidas & Curiosidades" // Deprecated/Base
	ConceptualInquiry     Category = "Perguntas Conceituais"
	SocialInquiry         Category = "Perguntas Sociais"
	QuickInquiry          Category = "Perguntas Rápidas"
	Unknown               Category = "Não Categorizado"
)

var orderedCategories = []Category{
	Theology,
	Ontology,
	Spiritualism,
	Geopolitics,
	InstitutionalPolitics,
	Socioeconomics,
	Logic,
	ScienceMethod,
	VirtueEthics,
	MoralSystems,
	Humor,
	Relationships,
	MetaServer,
	Greetings,
	Entertainment,
	WorkStudy,
	Debate,
	DeepDebate,
	SocialDebate,
	QuickDebate,
	InternetCulture,
	Conflict,
	Inquiry,
	ConceptualInquiry,
	SocialInquiry,
	QuickInquiry,
	Unknown,
}
