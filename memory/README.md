# memory - Memory Compilation & Storage

Package `memory` provides memory types, providers, segmenters, compilers, and decay strategies for agent learning.

## Key Types

- `MemoryUnit` - Core memory record with tier, salience, typed facts
- `MemoryProvider` - Storage backend interface
- `Segmenter` - Splits observations into compilable segments
- `Compiler` - Turns segments into memory units
- `DecayStrategy` - Controls memory fading over time

## Quick Usage

```go
import "github.com/aleconstancio/thoth/go-libs/memory"

// Create memory stack
provider := memoryproviders.NewInMemoryProvider()
segmenter := &memory.TimeSegmenter{}
compiler := compilers.NewRuleBasedCompiler()

// Store a memory
unit := memory.MemoryUnit{
    Tier:      memory.TierEpisodic,
    Content:   "User prefers formal tone",
    Salience:  0.8,
    Source:    "conversation",
}
provider.Store(ctx, unit)

// Recall memories
results, _ := provider.Recall(ctx, "tone preference", memory.RecallOptions{
    Limit: 5,
    Tiers: []memory.MemoryTier{memory.TierSemantic},
})
```

## Features

- Multiple memory tiers (working, episodic, semantic, procedural)
- Time-based segmentation and rule-based compilation
- Exponential decay with access-count boosting
- Postgres and in-memory provider implementations
