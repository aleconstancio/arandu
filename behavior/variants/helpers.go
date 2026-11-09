package variants

import "maps"

func cloneGroup(group *VariantGroup) *VariantGroup {
	out := *group
	return &out
}

func cloneVariant(variant *Variant) *Variant {
	out := *variant
	out.Tools = append([]string(nil), variant.Tools...)
	out.Outputs = cloneOutputs(variant.Outputs)
	return &out
}

func cloneFusion(fusion *FusionResult) *FusionResult {
	out := *fusion
	out.Outputs = cloneOutputs(fusion.Outputs)
	out.Parents = make([]FusionParent, len(fusion.Parents))
	for i := range fusion.Parents {
		out.Parents[i] = fusion.Parents[i]
		out.Parents[i].Outputs = cloneOutputs(fusion.Parents[i].Outputs)
	}
	return &out
}

func cloneOutputs(outputs map[string]string) map[string]string {
	return maps.Clone(outputs)
}
