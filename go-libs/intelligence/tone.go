/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package intelligence

import (
	"strings"
	"unicode"
)

type ToneProfile struct {
	Intensity float64 `json:"intensity"` // 0.0 to 1.0 (Caps/!)
	Euphoria  float64 `json:"euphoria"` // 0.0 to 1.0 (Laughs/Hype)
	Conflict  float64 `json:"conflict"` // 0.0 to 1.0 (Negative triggers)
}

// AnalyzeTone evaluates intensity, euphoria (hype/laughs), and conflict potential.
func AnalyzeTone(lower, original string) ToneProfile {
	profile := ToneProfile{}

	// 1. Intensity (CAPS and Punctuation)
	profile.Intensity = calculateIntensityScore(lower, original)

	// 2. Euphoria (Laughs and Hype)
	profile.Euphoria = calculateEuphoriaScore(lower)

	// 3. Conflict (Negative triggers and lack of hype)
	profile.Conflict = calculateConflictScore(lower, profile.Intensity, profile.Euphoria)

	return profile
}

func calculateIntensityScore(lower, original string) float64 {
	if len(original) < 5 {
		return 0
	}

	shoutingBonus := 0.0
	if strings.Count(original, "!") >= 2 || strings.Count(original, "?") >= 3 {
		shoutingBonus = 0.3
	}

	letters := 0
	uppers := 0
	for _, r := range original {
		if unicode.IsLetter(r) {
			letters++
			if unicode.IsUpper(r) {
				uppers++
			}
		}
	}

	capsRatio := 0.0
	if letters >= 6 {
		capsRatio = float64(uppers) / float64(letters)
	}

	score := capsRatio + shoutingBonus
	if score > 1.0 {
		score = 1.0
	}
	return score
}

func calculateEuphoriaScore(lower string) float64 {
	laughs := []string{"kkk", "hahaha", "rsrs", "lol", "lmao", "lmfao", "foda", "brabo", "hype", "boa", "uhul", "lindo", "demais", "maravilha"}
	matches := 0
	for _, l := range laughs {
		if strings.Contains(lower, l) {
			matches++
		}
	}

	score := float64(matches) * 0.4
	if score > 1.0 {
		score = 1.0
	}
	return score
}

func calculateConflictScore(lower string, intensity, euphoria float64) float64 {
	if euphoria > 0.5 && intensity > 0.4 {
		return 0 // High intensity + high euphoria = Hype/Joy, not conflict
	}

	negativeTriggers := []string{
		"porra", "caralho", "merda", "cala a boca", "burro", "idiota", "desonesto",
		"mentira", "fake", "ofensa", "ataque", "ma fe", "má fé", "viajando",
	}

	matches := 0
	for _, t := range negativeTriggers {
		if strings.Contains(lower, t) {
			matches++
		}
	}

	score := (float64(matches) * 0.3) + (intensity * 0.5) - (euphoria * 0.5)
	if score < 0 {
		score = 0
	}
	if score > 1.0 {
		score = 1.0
	}
	return score
}

// HasShouting is now a legacy wrapper around AnalyzeTone.
func HasShouting(lower, original string) bool {
	tone := AnalyzeTone(lower, original)
	return tone.Intensity >= 0.35 && tone.Conflict > 0.2
}
