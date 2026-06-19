package memory

import "context"

// CompilationPipeline orchestrates the Segmenter -> Compiler -> Consolidator flow.
type CompilationPipeline struct {
	Segmenter    Segmenter
	Compilers    []Compiler
	Consolidator Consolidator
}

// Process runs observations through the pipeline and returns compiled memory units.
func (p *CompilationPipeline) Process(ctx context.Context, observations []Observation) ([]*MemoryUnit, error) {
	segments, err := p.Segmenter.Segment(ctx, observations)
	if err != nil {
		return nil, err
	}
	var units []*MemoryUnit
	for _, seg := range segments {
		var unit *MemoryUnit
		for _, c := range p.Compilers {
			u, err := c.Compile(ctx, seg)
			if err == nil {
				unit = u
				break
			}
		}
		if unit != nil {
			units = append(units, unit)
		}
	}
	return units, nil
}
