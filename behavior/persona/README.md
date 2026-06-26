# persona — AI Identity & Persona Management

Package `persona` defines identity profiles, style overlays, adaptive memory,
and a policy-based resolver for selecting the right persona composition
for a given channel, intent, and conversational mode.

```go
resolver := persona.NewResolver(repo)
resolved, _ := resolver.Resolve(ctx, "channel-1", map[string]interface{}{})
prompt := resolved.BuildSystemPrompt()
```
