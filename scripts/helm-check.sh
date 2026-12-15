#!/usr/bin/env bash
# Lint, render and validate the Helm charts (T-1.1.07).
#   1. helm lint for the umbrella chart and every service chart
#   2. helm template with default and ci/test-values.yaml
#   3. kubeconform -strict against Kubernetes $KUBE_VERSION schemas
#   4. policy checks: pod and container security settings, resources,
#      default-deny NetworkPolicy per namespace, image digest pinning
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
HELM="$ROOT/bin/helm"; KC="$ROOT/bin/kubeconform"
KUBE_VERSION="${KUBE_VERSION:-1.29.0}"
CHART="$ROOT/deploy/helm/snupe"
for b in "$HELM" "$KC"; do [ -x "$b" ] || { echo "missing $b; run make bootstrap"; exit 2; }; done
OUT="$(mktemp -d)"; trap 'rm -rf "$OUT"' EXIT

echo "== dependencies"
for c in "$CHART"/charts/*/; do "$HELM" dependency build "$c" >/dev/null; done

echo "== helm lint"
"$HELM" lint --strict "$CHART" --with-subcharts
"$HELM" lint --strict "$CHART" -f "$CHART/ci/test-values.yaml"

echo "== helm template"
"$HELM" template snupe "$CHART" > "$OUT/default.yaml"
"$HELM" template snupe "$CHART" -f "$CHART/ci/test-values.yaml" > "$OUT/test.yaml"

echo "== kubeconform (Kubernetes $KUBE_VERSION)"
"$KC" -strict -summary -kubernetes-version "$KUBE_VERSION" "$OUT/default.yaml" "$OUT/test.yaml"

echo "== policy checks"
python3 - "$OUT/default.yaml" "$OUT/test.yaml" <<'PY'
import sys, yaml

def check(path, expect_digest):
    docs = [d for d in yaml.safe_load_all(open(path)) if d]
    errs = []
    namespaces = {d["metadata"]["name"] for d in docs if d["kind"] == "Namespace"}
    deny = {d["metadata"]["namespace"] for d in docs if d["kind"] == "NetworkPolicy"
            and d["metadata"]["name"] == "default-deny"
            and d["spec"].get("podSelector") == {}
            and set(d["spec"].get("policyTypes", [])) == {"Ingress", "Egress"}
            and not d["spec"].get("ingress") and not d["spec"].get("egress")}
    for ns in sorted(namespaces - deny):
        errs.append(f"namespace {ns}: no default-deny NetworkPolicy")
    deployments = [d for d in docs if d["kind"] == "Deployment"]
    if not deployments:
        errs.append("no Deployment rendered")
    for d in deployments:
        name = d["metadata"]["name"]
        pod = d["spec"]["template"]["spec"]
        if pod.get("securityContext", {}).get("runAsNonRoot") is not True:
            errs.append(f"{name}: pod runAsNonRoot not true")
        if d["metadata"]["namespace"] not in namespaces:
            errs.append(f"{name}: namespace {d['metadata']['namespace']} not managed")
        for c in pod.get("containers", []) + pod.get("initContainers", []):
            sc = c.get("securityContext", {})
            r = c.get("resources", {})
            where = f"{name}/{c['name']}"
            if sc.get("runAsNonRoot") is not True: errs.append(f"{where}: runAsNonRoot")
            if sc.get("readOnlyRootFilesystem") is not True: errs.append(f"{where}: readOnlyRootFilesystem")
            if sc.get("allowPrivilegeEscalation") is not False: errs.append(f"{where}: allowPrivilegeEscalation")
            if sc.get("capabilities", {}).get("drop") != ["ALL"]: errs.append(f"{where}: capabilities not drop ALL")
            for kind in ("requests", "limits"):
                for res in ("cpu", "memory"):
                    if not r.get(kind, {}).get(res): errs.append(f"{where}: missing {kind}.{res}")
            if name in expect_digest:
                if "@" + expect_digest[name] not in c["image"]: errs.append(f"{where}: image {c['image']} not pinned by digest")
            elif "@sha256:" in c["image"]:
                errs.append(f"{where}: unexpected digest in {c['image']}")
    return docs, errs

digest = "sha256:" + "0" * 63 + "1"
results = [check(sys.argv[1], {}), check(sys.argv[2], {"platform-api": digest})]
_, errs1 = results[0]; docs2, errs2 = results[1]
errs = errs1 + errs2
names = {d["metadata"]["name"] for d in docs2 if d["kind"] == "Namespace"}
for ns in ("sast-run-acme", "sast-run-bank-x"):
    if ns not in names: errs.append(f"tenant namespace {ns} not rendered")
if any(d["kind"] == "Deployment" and d["metadata"]["name"] == "report-service" for d in docs2):
    errs.append("report-service rendered although disabled")
tagged = [c["image"] for d in docs2 if d["kind"] == "Deployment" for c in d["spec"]["template"]["spec"]["containers"] if "@" not in c["image"]]
if any(not i.endswith(":1.2.3") for i in tagged): errs.append(f"global tag not applied: {tagged}")
if errs:
    print("\n".join("FAIL " + e for e in errs)); sys.exit(1)
print(f"ok   {len(results[0][0])} + {len(docs2)} objects: security context, resources, default-deny per namespace, digest pinning")
PY

echo "== negative checks"
if "$HELM" template snupe "$CHART" --set platform-api.image.digest=sha256:bad >/dev/null 2>&1; then
  echo "FAIL malformed digest accepted"; exit 1; fi
if "$HELM" template snupe "$CHART" --set 'tenants[0].key=Bad_Key' >/dev/null 2>&1; then
  echo "FAIL invalid tenant key accepted"; exit 1; fi
if "$HELM" template snupe "$CHART" --set platform-api.resources.limits.cpu= >/dev/null 2>&1; then
  echo "FAIL missing resource limit accepted"; exit 1; fi
echo "ok   malformed digest, invalid tenant key and missing limit are rejected"
echo "helm check passed"
