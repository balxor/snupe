{{/* Name of the service: subchart name. */}}
{{- define "snupe-lib.name" -}}
{{- .Chart.Name -}}
{{- end -}}

{{- define "snupe-lib.labels" -}}
app.kubernetes.io/name: {{ include "snupe-lib.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/part-of: snupe
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version }}
{{- end -}}

{{- define "snupe-lib.selectorLabels" -}}
app.kubernetes.io/name: {{ include "snupe-lib.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}

{{/* Namespace of core services. */}}
{{- define "snupe-lib.namespace" -}}
{{- .Values.global.namespaces.platform -}}
{{- end -}}

{{/*
Image reference. With image.digest set the image is pinned by digest
(registry/repository@sha256:...), otherwise registry/repository:tag, where the
tag defaults to global.image.tag and then to the chart appVersion.
*/}}
{{- define "snupe-lib.image" -}}
{{- $registry := .Values.global.image.registry -}}
{{- $repo := default (printf "snupe/%s" (include "snupe-lib.name" .)) .Values.image.repository -}}
{{- if .Values.image.digest -}}
{{- if not (regexMatch "^sha256:[a-f0-9]{64}$" .Values.image.digest) -}}
{{- fail (printf "%s: image.digest must be sha256:<64 hex>" (include "snupe-lib.name" .)) -}}
{{- end -}}
{{- printf "%s/%s@%s" $registry $repo .Values.image.digest -}}
{{- else -}}
{{- printf "%s/%s:%s" $registry $repo (default (default .Chart.AppVersion .Values.global.image.tag) .Values.image.tag) -}}
{{- end -}}
{{- end -}}
