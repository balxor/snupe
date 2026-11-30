# ADR-0001: Use Opengrep as the Core Analysis Engine

- Status: Accepted
- Date: 2026-11-30

## Context

The platform needs a multi-language engine with pattern and taint rules, SARIF output, and a licence that allows hosted use for third parties. Candidates: Semgrep CE, Opengrep, CodeQL, SonarQube Community Build analyzers, Joern.

- Semgrep CE engine is LGPL-2.1, but Semgrep-maintained rules use the Semgrep Rules License v1.0, which prohibits use in competing hosted products. Taint analysis in CE is limited to a single function.
- Opengrep forked Semgrep CE at v1.100.0 under LGPL-2.1. It ships intra-file taint (`--taint-intrafile`); inter-file taint is in alpha pre-releases `[VERIFY]`. It has had frequent releases since the fork. It ships no ruleset.
- CodeQL and Sonar analyzers are excluded by licence ([ADR-0003](0003-exclude-codeql-and-sonar-analyzers.md)).
- Joern gives deeper dataflow but has a high per-scan cost and a Scala query language.

## Decision

Use Opengrep as the primary engine for all MR and full scans. Write and maintain an internal rule set in Opengrep YAML. Use Joern as a secondary engine for nightly scans of projects tagged `critical`.

## Consequences

- Rule authoring is a core engineering activity and is staffed accordingly.
- Rule syntax stays compatible with Semgrep CE, which keeps a fallback option.
- Opengrep is invoked as a separate process; the LGPL-2.1 obligations apply to any modification of Opengrep itself, which will be published if made.
- Cross-file detection on MR scans depends on Opengrep inter-file taint reaching a stable release.
