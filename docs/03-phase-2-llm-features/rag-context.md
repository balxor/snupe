# Code Context Retrieval

## Index

The `code-indexer` builds a per-project index at the default branch head and on demand for MR commits.

| Element | Method |
|---------|--------|
| Parsing | tree-sitter grammars per language |
| Chunk unit | Function or method; classes split by method; files without functions split by 120-line windows |
| Symbol table | Definitions and references (fully qualified name, file, line range) |
| Call graph | From Joern CPG when available, otherwise tree-sitter call sites resolved by name and import |
| Embedding | Code embedding model via TEI, vector stored in pgvector |

## Retrieval order

Retrieval is structural first, semantic second. Embedding search fills gaps only.

1. Exact symbols on the taint trace (definition lookup).
2. Callers and callees one hop away (call graph).
3. Symbols referenced in those functions that match sanitizer or guard heuristics.
4. Semantic search (cosine similarity, top 5) using the finding message as query, filtered to the same project.

## Storage and tenancy

- Schema per tenant: `rag_<tenant_id>.chunks(id, project_id, commit, file, start_line, end_line, symbol, embedding vector(1024))`.
- HNSW index per schema.
- Chunks hold code text, encrypted with the tenant data key at rest.
- Index for a commit is deleted 30 days after the commit is no longer the head of any tracked branch.

## Agent and CI-embedded modes

When code does not reach the platform, the tenant selects one option:

| Option | Behaviour |
|--------|-----------|
| `snippet-upload` | Agent uploads only the chunks selected by steps 1 to 3, computed locally |
| `local-inference` | Agent runs `code-indexer` and calls a vLLM node inside the customer network |
| `disabled` | Phase 2 functions off for the tenant |
