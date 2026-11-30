---
name: llm-prompt-change
description: Change a Phase 2 prompt template, retrieval config, context builder or model, then measure the effect with the evaluation harness before release.
---

# Change an LLM prompt or model (Phase 2)

## Steps

1. Prompts live in `workers/<worker>/prompts/<function>/v<N>.md`, retrieval configs in `workers/code-indexer/retrieval/v<N>.yaml`. Never edit a released version; copy to `v<N+1>`.
2. Output must keep matching the JSON schema in `specs/llm/`. Schema changes follow `.agents/skills/contract-change/SKILL.md`.
3. Code from scanned repositories goes only inside the delimited data block of the template. Do not add instructions that depend on content inside that block.
4. Run the evaluation: `make -C workers/eval-harness run PROMPT=<function>/v<N+1> MODEL=<id>`.
5. Compare with the current release:

   | Metric | Ship condition |
   |--------|----------------|
   | Precision on `false_positive` | Drop at most 0.02 |
   | Recall on `true_positive` | Drop at most 0.03 |
   | Calibration error (ECE) | Not worse by more than 0.02 |
   | Autofix pass rate | Drop at most 2 points |
   | Injection suite | All cases pass |

6. Put the comparison table in the PR.
7. Release behind a feature flag per tenant; switch `prompt_version` in config, not in code.
