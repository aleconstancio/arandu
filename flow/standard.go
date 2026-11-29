package flow

import (
	"context"
	"sync"
	"time"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/guard"
	"github.com/aleconstancio/arandu/prompt"
	"github.com/aleconstancio/arandu/tool"
)

// PipelineState carries data through the deterministic StandardPipeline preset.
type PipelineState struct {
	Input     string                      `json:"input"`
	AsOf      *time.Time                  `json:"as_of,omitempty"`
	PIITokens map[string]guard.TokenEntry `json:"-"`
	SealedPII []byte                      `json:"sealed_pii,omitempty"`
	Artifacts []arandu.ArtifactRef        `json:"artifacts,omitempty"`
	Assembled arandu.AssembledContext     `json:"assembled"`
	Output    LLMOutput                   `json:"output"`
	Blocked   bool                        `json:"blocked,omitempty"`
	Reason    string                      `json:"reason,omitempty"`
}

type anonymizerCodec struct {
	anon *guard.Anonymizer
	mu   sync.Mutex
	tm   *guard.TokenMap
}

func (c *anonymizerCodec) Mask(text string) string {
	if c.anon == nil || text == "" {
		return text
	}
	masked, newTM := c.anon.AnonymizePII(text)
	if newTM != nil && newTM.Len() > 0 {
		c.mu.Lock()
		entries := c.tm.Entries()
		if entries == nil {
			entries = make(map[string]guard.TokenEntry)
		}
		newTM.Range(func(tok string, e guard.TokenEntry) {
			entries[tok] = e
		})
		c.tm = guard.NewTokenMapFromEntries(entries)
		c.mu.Unlock()
	}
	return masked
}

func (c *anonymizerCodec) Unmask(text string) string {
	if c.anon == nil || text == "" {
		return text
	}
	c.mu.Lock()
	tm := c.tm
	c.mu.Unlock()
	return c.anon.Deanonymize(text, tm)
}

// StandardPipeline constructs the canonical flow (retrieve -> gate -> generate)
// with Control-vs-Data IFC, optional bi-temporal AsOf recall, symmetric LGPD/HIPAA PII
// protection across tool calls, optional AES-GCM SealedPII for cross-pod HITL, and
// deterministic CitationVerifier enforcement.
func StandardPipeline(
	builder *prompt.Engine,
	preGate arandu.Gate,
	llmCfg LLMNodeConfig,
	opts ...GraphOption,
) *Graph[PipelineState] {
	g := NewGraph[PipelineState]("standard_pipeline", opts...)
	var piiMu sync.Mutex
	piiVault := make(map[string]map[string]guard.TokenEntry)

	g.AddNode("retrieve", func(ctx context.Context, st *PipelineState, _ func(arandu.Event)) (string, error) {
		if builder == nil {
			st.Assembled = arandu.AssembledContext{
				Messages:     []arandu.Message{{Role: arandu.RoleUser, Content: st.Input, Trust: arandu.TrustUserAssertion}},
				SessionTrust: arandu.TrustUserAssertion,
			}
			return "gate", nil
		}
		query := st.Input
		var tm *guard.TokenMap
		if anon := builder.Anonymizer(); anon != nil && query != "" {
			var masked string
			masked, tm = anon.AnonymizePII(query)
			query = masked
			st.PIITokens = tm.Entries()
		}
		scope, _ := arandu.ScopeFrom(ctx)
		asm, err := builder.Build(ctx, arandu.ContextRequest{
			Scope: scope,
			Query: query,
			AsOf:  st.AsOf,
		})
		if err != nil {
			return "", err
		}
		st.Assembled = asm
		if tm != nil && tm.Len() > 0 {
			if g.cfg.tokenVault != nil {
				sealed, sealErr := g.cfg.tokenVault.Seal(ctx, scope, g.cfg.runID, tm)
				if sealErr != nil {
					return "", sealErr
				}
				st.SealedPII = sealed
			} else if asm.SnapshotHash != "" {
				piiMu.Lock()
				piiVault[asm.SnapshotHash] = st.PIITokens
				piiMu.Unlock()
			}
		}
		return "gate", nil
	})

	g.AddNode("gate", func(ctx context.Context, st *PipelineState, _ func(arandu.Event)) (string, error) {
		if preGate == nil {
			return "generate", nil
		}
		scope, _ := arandu.ScopeFrom(ctx)
		dec, err := preGate.Evaluate(ctx, arandu.GateRequest{
			Scope:        scope,
			SessionTrust: st.Assembled.SessionTrust,
			Action:       "prompt.assemble",
			Content:      st.Input,
		})
		if err != nil {
			return "", err
		}
		if dec.Kind == arandu.DecisionBlock {
			st.Blocked = true
			st.Reason = dec.Reason
			return "", nil
		}
		return "generate", nil
	})

	g.AddNode("generate", func(ctx context.Context, st *PipelineState, emit func(arandu.Event)) (string, error) {
		cfg := llmCfg
		trust := st.Assembled.SessionTrust
		if trust == 0 {
			trust = arandu.TrustUserAssertion
		}
		var mws []tool.Middleware
		if cfg.Tools != nil {
			mws = append(mws, tool.GateMiddleware(cfg.Tools, &guard.IFCGate{}, func() arandu.TrustLevel { return trust }))
		}
		mws = append(mws, cfg.Middlewares...)
		cfg.Middlewares = mws

		var codec *anonymizerCodec
		if builder != nil && builder.Anonymizer() != nil {
			tm := resolveTokenMap(ctx, g.cfg.tokenVault, g.cfg.runID, st, &piiMu, piiVault)
			codec = &anonymizerCodec{anon: builder.Anonymizer(), tm: tm}
			if cfg.PIICodec == nil {
				cfg.PIICodec = codec
			}
		}

		if cfg.MinCitations > 0 {
			allowed := make(map[string]bool, len(st.Assembled.MemoryRefs)+len(st.Artifacts))
			for _, ref := range st.Assembled.MemoryRefs {
				allowed[ref.ID] = true
			}
			for i := range st.Artifacts {
				allowed[st.Artifacts[i].ID] = true
			}
			cfg.Verifiers = append(cfg.Verifiers, guard.NewCitationVerifier(guard.CitationConfig{
				AllowedIDs:   allowed,
				MinCitations: cfg.MinCitations,
			}))
		}

		out, next, err := RunLLMNode(ctx, cfg, st.Assembled.Messages, emit)
		if codec != nil && st.Assembled.SnapshotHash != "" {
			if err == nil {
				out.Text = codec.Unmask(out.Text)
				piiMu.Lock()
				delete(piiVault, st.Assembled.SnapshotHash)
				piiMu.Unlock()
			} else if g.cfg.tokenVault != nil && codec.tm != nil && codec.tm.Len() > 0 {
				scope, _ := arandu.ScopeFrom(ctx)
				if sealed, sealErr := g.cfg.tokenVault.Seal(ctx, scope, g.cfg.runID, codec.tm); sealErr == nil {
					st.SealedPII = sealed
				}
			}
		}
		st.Output = out
		return next, err
	})

	return g.SetEntry("retrieve")
}

func resolveTokenMap(
	ctx context.Context,
	vault guard.TokenVault,
	runID string,
	st *PipelineState,
	piiMu *sync.Mutex,
	piiVault map[string]map[string]guard.TokenEntry,
) *guard.TokenMap {
	if len(st.PIITokens) > 0 {
		return guard.NewTokenMapFromEntries(st.PIITokens)
	}
	if vault != nil && len(st.SealedPII) > 0 {
		scope, _ := arandu.ScopeFrom(ctx)
		if tm, err := vault.Unseal(ctx, scope, runID, st.SealedPII); err == nil {
			return tm
		}
	}
	if st.Assembled.SnapshotHash != "" {
		piiMu.Lock()
		entries := piiVault[st.Assembled.SnapshotHash]
		piiMu.Unlock()
		if len(entries) > 0 {
			return guard.NewTokenMapFromEntries(entries)
		}
	}
	return guard.NewTokenMap()
}
