{{/*
Full set of objects for one core service: ServiceAccount, Deployment, Service.
Every container runs as non-root with a read-only root filesystem, no
privilege escalation, all capabilities dropped, and resource requests and
limits (both required, see values.schema.json of each service chart).
*/}}
{{- define "snupe-lib.service" -}}
apiVersion: v1
kind: ServiceAccount
metadata:
  name: {{ include "snupe-lib.name" . }}
  namespace: {{ include "snupe-lib.namespace" . }}
  labels:
    {{- include "snupe-lib.labels" . | nindent 4 }}
automountServiceAccountToken: {{ .Values.serviceAccount.automountToken }}
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ include "snupe-lib.name" . }}
  namespace: {{ include "snupe-lib.namespace" . }}
  labels:
    {{- include "snupe-lib.labels" . | nindent 4 }}
spec:
  replicas: {{ .Values.replicas }}
  revisionHistoryLimit: 5
  selector:
    matchLabels:
      {{- include "snupe-lib.selectorLabels" . | nindent 6 }}
  template:
    metadata:
      labels:
        {{- include "snupe-lib.selectorLabels" . | nindent 8 }}
        snupe.io/component: core
        {{- if .Values.exposed }}
        snupe.io/exposed: "true"
        {{- end }}
    spec:
      serviceAccountName: {{ include "snupe-lib.name" . }}
      automountServiceAccountToken: {{ .Values.serviceAccount.automountToken }}
      securityContext:
        runAsNonRoot: true
        runAsUser: 65532
        runAsGroup: 65532
        fsGroup: 65532
        seccompProfile:
          type: RuntimeDefault
      {{- with .Values.global.imagePullSecrets }}
      imagePullSecrets:
        {{- toYaml . | nindent 8 }}
      {{- end }}
      containers:
        - name: {{ include "snupe-lib.name" . }}
          image: {{ include "snupe-lib.image" . | quote }}
          imagePullPolicy: IfNotPresent
          {{- with .Values.args }}
          args:
            {{- toYaml . | nindent 12 }}
          {{- end }}
          env:
            - name: SNUPE_SERVICE
              value: {{ include "snupe-lib.name" . | quote }}
            - name: SNUPE_BLOBSTORE_MODE
              value: {{ .Values.global.blobstore.mode | quote }}
            {{- with .Values.env }}
            {{- toYaml . | nindent 12 }}
            {{- end }}
          ports:
            - name: http
              containerPort: {{ .Values.ports.http }}
              protocol: TCP
            - name: metrics
              containerPort: {{ .Values.ports.metrics }}
              protocol: TCP
          readinessProbe:
            httpGet:
              path: /readyz
              port: http
            periodSeconds: 5
          livenessProbe:
            httpGet:
              path: /healthz
              port: http
            periodSeconds: 10
            failureThreshold: 3
          resources:
            requests:
              cpu: {{ required "resources.requests.cpu is required" .Values.resources.requests.cpu | quote }}
              memory: {{ required "resources.requests.memory is required" .Values.resources.requests.memory | quote }}
            limits:
              cpu: {{ required "resources.limits.cpu is required" .Values.resources.limits.cpu | quote }}
              memory: {{ required "resources.limits.memory is required" .Values.resources.limits.memory | quote }}
          securityContext:
            runAsNonRoot: true
            readOnlyRootFilesystem: true
            allowPrivilegeEscalation: false
            capabilities:
              drop: ["ALL"]
          volumeMounts:
            - name: tmp
              mountPath: /tmp
      volumes:
        - name: tmp
          emptyDir:
            sizeLimit: 256Mi
---
apiVersion: v1
kind: Service
metadata:
  name: {{ include "snupe-lib.name" . }}
  namespace: {{ include "snupe-lib.namespace" . }}
  labels:
    {{- include "snupe-lib.labels" . | nindent 4 }}
spec:
  selector:
    {{- include "snupe-lib.selectorLabels" . | nindent 4 }}
  ports:
    - name: http
      port: {{ .Values.ports.http }}
      targetPort: http
    - name: metrics
      port: {{ .Values.ports.metrics }}
      targetPort: metrics
{{- end -}}
