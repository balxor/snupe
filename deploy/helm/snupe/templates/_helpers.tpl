{{- define "snupe.labels" -}}
app.kubernetes.io/part-of: snupe
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version }}
{{- end -}}

{{/* Runner namespace of one tenant key. */}}
{{- define "snupe.runnerNamespace" -}}
{{- $key := .key -}}
{{- if not (regexMatch "^[a-z0-9]([a-z0-9-]{0,40}[a-z0-9])?$" $key) -}}
{{- fail (printf "tenant key %q must be a DNS label of at most 42 characters" $key) -}}
{{- end -}}
{{- replace "{tenant}" $key .template -}}
{{- end -}}

{{/*
All namespaces managed by this chart, as a list of dicts {name, role}.
*/}}
{{- define "snupe.namespaces" -}}
{{- $g := .Values.global.namespaces -}}
{{- $list := list (dict "name" $g.platform "role" "platform") (dict "name" $g.data "role" "data") -}}
{{- range .Values.tenants -}}
{{- $list = append $list (dict "name" (include "snupe.runnerNamespace" (dict "key" .key "template" $g.runnerTemplate)) "role" "runner" "tenant" .key) -}}
{{- end -}}
{{- toJson $list -}}
{{- end -}}
