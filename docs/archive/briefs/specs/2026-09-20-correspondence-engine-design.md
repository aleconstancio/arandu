> Frozen 2026-11-05 — superseded by git history + PROJECT.md

# Correspondence Engine v1 — Design

## Overview

A service that finds structural isomorphisms across knowledge domains. Takes a knowledge graph and finds cross-domain connections using structural similarity via JEV (JSON Entity Verification).

## Location

`engine/correspondence/`

## Files

| File | Purpose |
|------|---------|
| `doc.go` | Package documentation |
| `correspondence.go` | Domain types: Domain, Scale, RelationshipType, Node, Correspondence, Graph |
| `engine.go` | Engine: FindCorrespondences, AddNode, UpdateGraph |
| `jev_client.go` | Mock JEV client for v1 (real integration later) |

## Types

### Domain
Knowledge domains: biology, psychology, technology, politics, esotericism.

### Scale
Analysis levels: individual, collective, systemic.

### RelationshipType
How nodes correspond: analogy, isomorphism, metaphor, homology.

### Node
A concept in the knowledge graph with ID, domain, scale, content, structure, and metadata.

### Correspondence
A cross-domain connection with structural similarity score (0-1), relationship type, confidence, and explanation.

### Graph
The full knowledge graph with nodes, correspondences map (node_id → []Correspondence), and timestamp.

## Engine

- `NewEngine(graph *Graph) *Engine` — constructor
- `FindCorrespondences(node Node, topK int) []Correspondence` — find top-k cross-domain matches sorted by structural similarity
- `AddNode(node Node)` — append node to graph
- `UpdateGraph()` — batch rebuild all correspondences (TODO for v1)

## JEV Client (Mock)

- `JEVClient` with `Classify(JEVRequest) (JEVResponse, error)`
- Returns placeholder 0.5 values for all fields
- Ready for real JEV API integration later

## Dependencies

None — self-contained types, no `domain/` or `engine/` imports.

## Verification

```bash
cd /home/ale/Projects/urupe/arandu && go build ./engine/correspondence/...
```
