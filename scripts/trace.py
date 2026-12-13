#!/usr/bin/env python3
"""Documentation traceability for Snupe.

Builds a graph of IDs (FR-, NFR-, UI-, EC, ADR-, T-, R-, L-, G-, A-, INJ-),
where they are defined, where they are referenced, markdown links and
frontmatter `trace.depends_on`, then:

  trace.py matrix                 write docs/traceability.md
  trace.py check                  fail on undefined or duplicate IDs, stale matrix
  trace.py impact FILE...         list files affected by changes in FILE...
  trace.py ci --base REF          check that affected files were updated or
                                  acknowledged with "Trace-Reviewed: <path>"
                                  in a commit message of REF..HEAD

Standard library only.
"""
from __future__ import annotations

import argparse
import re
import subprocess
import sys
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
MATRIX = Path("docs/traceability.md")
SCAN_GLOBS = ["*.md", "docs/**/*.md", "adr/*.md", "tasks/**/*.md", "specs/**/*.md",
              ".agents/skills/**/SKILL.md", ".github/*.md"]
EXCLUDE = {MATRIX.as_posix(), "CHANGELOG.md", "progress/log.md"}
NO_PROPAGATE = {"tasks/backlog.md"}  # status index: its edits do not affect referencing docs
INFORMATIVE = ("docs/10-ui/research/",)  # references IDs; defines only its own gap IDs (G-)

ID_RE = re.compile(
    r"\b(FR-\d{3}|NFR-\d{3}|UI-\d{2}|EC\d-\d{2}|ADR-\d{4}|T-\d\.\d\.\d{2}"
    r"|R-\d{2}|L-\d{2}|G-\d{2}|A-\d{2}|INJ-\d{2})\b")
KINDS = {"FR": "Functional requirement", "NFR": "Non-functional requirement",
         "UI": "UI rule", "EC": "Exit criterion", "ADR": "Decision",
         "T": "Task", "R": "Risk", "L": "LLM threat", "G": "Research gap",
         "A": "Assumption", "INJ": "Injection test"}
LINK_RE = re.compile(r"\]\(([^)#\s]+)(?:#[^)]*)?\)")
ROW_DEF_RE = re.compile(r"^\|\s*`?([A-Z]+-?\d[\w.-]*)`?\s*\|")
HEAD_DEF_RE = re.compile(r"^#\s+(ADR-\d{4}|T-\d\.\d\.\d{2})\b")
DEPENDS_RE = re.compile(r"^\s*depends_on:\s*\[(.*)\]\s*$", re.M)


def kind(i: str) -> str:
    return "EC" if i.startswith("EC") else i.split("-")[0]


def files() -> list[str]:
    out = set()
    for g in SCAN_GLOBS:
        for p in ROOT.glob(g):
            rel = p.relative_to(ROOT).as_posix()
            if p.is_file() and rel not in EXCLUDE and "/node_modules/" not in rel:
                out.add(rel)
    return sorted(out)


class Graph:
    def __init__(self) -> None:
        self.defs: dict[str, list[tuple[str, int]]] = defaultdict(list)  # id -> [(file, priority)]
        self.refs: dict[str, set[str]] = defaultdict(set)                # id -> files referencing
        self.links: dict[str, set[str]] = defaultdict(set)               # file -> files it links to
        self.depends: dict[str, set[str]] = defaultdict(set)             # file -> declared deps
        self.ids_in: dict[str, set[str]] = defaultdict(set)              # file -> ids referenced

    def build(self) -> "Graph":
        for rel in files():
            text = (ROOT / rel).read_text(encoding="utf-8", errors="replace")
            informative = rel.startswith(INFORMATIVE)
            for line in text.splitlines():
                m = HEAD_DEF_RE.match(line)
                if m and not informative:
                    self.defs[m.group(1)].append((rel, 2))
                m = ROW_DEF_RE.match(line)
                if m and ID_RE.fullmatch(m.group(1)) and (not informative or kind(m.group(1)) == "G"):
                    self.defs[m.group(1)].append((rel, 1))
                for i in ID_RE.findall(line):
                    self.refs[i].add(rel)
                    self.ids_in[rel].add(i)
            for target in LINK_RE.findall(text):
                if "://" in target or target.startswith("mailto:"):
                    continue
                p = ((ROOT / rel).parent / target).resolve()
                try:
                    t = p.relative_to(ROOT).as_posix()
                except ValueError:
                    continue
                if (ROOT / t).is_file() and t != rel:
                    self.links[rel].add(t)
            fm = text.split("\n---", 1)[0] if text.startswith("---") else ""
            for m in DEPENDS_RE.finditer(fm):
                for d in [x.strip().strip("'\"") for x in m.group(1).split(",") if x.strip()]:
                    self.depends[rel].add(d)
        return self

    def home(self, i: str) -> str | None:
        d = self.defs.get(i)
        if not d:
            return None
        top = max(p for _, p in d)
        return sorted(f for f, p in d if p == top)[0]

    def problems(self) -> list[str]:
        out = []
        for i in sorted(self.refs):
            if i not in self.defs:
                out.append(f"undefined: {i} referenced in {', '.join(sorted(self.refs[i]))}")
        for i, d in sorted(self.defs.items()):
            top = max(p for _, p in d)
            homes = sorted({f for f, p in d if p == top})
            if len(homes) > 1:
                out.append(f"duplicate: {i} defined in {', '.join(homes)}")
        for f, deps in sorted(self.depends.items()):
            for d in sorted(deps):
                if not (ROOT / d).is_file():
                    out.append(f"broken depends_on: {f} -> {d}")
        return out

    def impact(self, changed: list[str], changed_ids: dict[str, set[str]]) -> dict[str, set[str]]:
        """Return {affected_file: reasons} for files not in `changed`."""
        reasons: dict[str, set[str]] = defaultdict(set)
        changed_set = set(changed)
        for f in changed:
            if f in NO_PROPAGATE:
                continue
            ids = changed_ids.get(f)
            if ids is None:  # no diff info: every ID the file defines
                ids = {i for i in self.defs if self.home(i) == f}
            else:  # changed lines, plus document-level IDs (ADR, task) the file defines
                ids = set(ids) | {i for i, d in self.defs.items() if self.home(i) == f and max(p for _, p in d) == 2}
            for i in ids:
                h = self.home(i)
                for r in self.refs.get(i, ()):
                    if r not in changed_set:
                        reasons[r].add(i)
                if h and h not in changed_set:
                    reasons[h].add(i)
            for src, deps in self.depends.items():
                if f in deps and src not in changed_set:
                    reasons[src].add(f"depends_on {f}")
        return reasons

    def link_dependents(self, changed: list[str]) -> dict[str, set[str]]:
        out: dict[str, set[str]] = defaultdict(set)
        for src, targets in self.links.items():
            for f in changed:
                if f in targets and src not in changed:
                    out[src].add(f)
        return out


def render_matrix(g: Graph) -> str:
    def cat(f: str) -> str:
        if f.startswith("adr/"):
            return "adr"
        if f.startswith("tasks/"):
            return "task"
        if f.startswith("specs/"):
            return "spec"
        return "doc"

    lines = ["# Traceability Matrix", "",
             "Generated by `make trace-matrix` from IDs, links and `trace.depends_on`. Do not edit by hand.", "",
             "Impact of a change: `make trace-impact FILES=\"path/one.md path/two.md\"`.", ""]
    for k in ["FR", "NFR", "UI", "EC", "ADR", "A", "R", "L", "G", "INJ", "T"]:
        ids = sorted((i for i in g.defs if kind(i) == k), key=lambda x: [int(n) if n.isdigit() else n for n in re.split(r"(\d+)", x)])
        if not ids:
            continue
        lines += [f"## {KINDS[k]} ({k})", "", "| ID | Defined in | ADRs | Specs | Tasks | Docs |", "|----|-----------|------|-------|-------|------|"]
        for i in ids:
            h = g.home(i)
            refs = sorted(r for r in g.refs.get(i, ()) if r != h)
            col = {c: [r for r in refs if cat(r) == c] for c in ("adr", "spec", "task", "doc")}
            fmt = lambda xs: "<br>".join(f"`{x}`" for x in xs) or "-"
            lines.append(f"| {i} | `{h}` | {fmt(col['adr'])} | {fmt(col['spec'])} | {fmt(col['task'])} | {fmt(col['doc'])} |")
        lines.append("")
    return "\n".join(lines).rstrip() + "\n"


def git(*args: str) -> str:
    return subprocess.run(["git", *args], cwd=ROOT, capture_output=True, text=True, check=True).stdout


def diff_ids(base: str, paths: list[str]) -> dict[str, set[str]]:
    out: dict[str, set[str]] = {}
    for p in paths:
        try:
            d = git("diff", "-U0", f"{base}...HEAD", "--", p)
        except subprocess.CalledProcessError:
            continue
        ids = set()
        for line in d.splitlines():
            if line.startswith(("+", "-")) and not line.startswith(("+++", "---")):
                ids.update(ID_RE.findall(line))
        out[p] = ids
    return out


def main() -> int:
    ap = argparse.ArgumentParser()
    sub = ap.add_subparsers(dest="cmd", required=True)
    sub.add_parser("matrix")
    sub.add_parser("check")
    pi = sub.add_parser("impact")
    pi.add_argument("files", nargs="+")
    pc = sub.add_parser("ci")
    pc.add_argument("--base", required=True)
    a = ap.parse_args()
    g = Graph().build()

    if a.cmd == "matrix":
        (ROOT / MATRIX).write_text(render_matrix(g), encoding="utf-8")
        print(f"wrote {MATRIX}")
        return 0

    if a.cmd == "check":
        probs = g.problems()
        current = (ROOT / MATRIX).read_text(encoding="utf-8") if (ROOT / MATRIX).exists() else ""
        if current != render_matrix(g):
            probs.append(f"stale: {MATRIX} is out of date; run make trace-matrix")
        for p in probs:
            print(p)
        print("trace check: OK" if not probs else f"trace check: {len(probs)} problem(s)")
        return 1 if probs else 0

    if a.cmd == "impact":
        changed = [Path(f).as_posix() for f in a.files]
        imp = g.impact(changed, {})
        weak = g.link_dependents(changed)
        if not imp and not weak:
            print("no affected files")
        for f in sorted(imp):
            print(f"AFFECTED  {f}  ({', '.join(sorted(imp[f]))})")
        for f in sorted(set(weak) - set(imp)):
            print(f"LINKS TO  {f}  ({', '.join(sorted(weak[f]))})")
        return 0

    if a.cmd == "ci":
        changed = [l for l in git("diff", "--name-only", f"{a.base}...HEAD").splitlines() if l.endswith(".md") and l not in EXCLUDE]
        msgs = git("log", "--format=%B", f"{a.base}..HEAD")
        reviewed = {m.strip() for m in re.findall(r"^Trace-Reviewed:\s*(\S+)", msgs, re.M)}
        imp = g.impact(changed, diff_ids(a.base, changed))
        missing = {f: r for f, r in imp.items() if f not in reviewed}
        probs = g.problems()
        for p in probs:
            print(p)
        for f in sorted(missing):
            print(f"not updated: {f} ({', '.join(sorted(missing[f]))}); update it or add 'Trace-Reviewed: {f}' to a commit message")
        ok = not probs and not missing
        print("trace ci: OK" if ok else "trace ci: FAILED")
        return 0 if ok else 1
    return 2


if __name__ == "__main__":
    sys.exit(main())
