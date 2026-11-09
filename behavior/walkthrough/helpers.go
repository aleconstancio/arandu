package walkthrough

func cloneWalkthrough(walkthrough *Walkthrough) *Walkthrough {
	if walkthrough == nil {
		return nil
	}
	out := *walkthrough
	out.Stops = make([]Stop, len(walkthrough.Stops))
	for i := range walkthrough.Stops {
		out.Stops[i] = walkthrough.Stops[i]
		out.Stops[i].Observations = append([]Observation(nil), walkthrough.Stops[i].Observations...)
	}
	return &out
}
