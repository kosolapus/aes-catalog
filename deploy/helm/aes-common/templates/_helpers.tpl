{{/*
Shared helpers for AES service subcharts. Platform-wide config lives in
.Values.global (Helm global values from the umbrella chart).
*/}}

{{- define "aes-common.labels" -}}
app.kubernetes.io/part-of: aes-platform
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version }}
{{- end }}

{{- define "aes-common.serviceAccountName" -}}
{{- if .Values.global.serviceAccount.name }}{{ .Values.global.serviceAccount.name }}{{- else }}{{ .Release.Name }}{{- end }}
{{- end }}

{{- define "aes-common.secretName" -}}
{{- if .Values.global.secrets.existingSecret }}{{ .Values.global.secrets.existingSecret }}{{- else }}{{ .Release.Name }}-secrets{{- end }}
{{- end }}

{{- define "aes-common.image" -}}
{{- if eq .name "admin" -}}
{{ (.svc.image | default (printf "%s/aes-admin:%s" .root.Values.global.image.registry .root.Values.global.image.tag)) }}
{{- else -}}
{{ .root.Values.global.image.registry }}/aes-{{ .name }}:{{ .root.Values.global.image.tag }}
{{- end -}}
{{- end }}

{{- define "aes-common.tlsEnv" -}}
{{- if .root.Values.global.tls.enabled }}
{{- $needsTLS := or .svc.grpc (eq .name "gateway") -}}
{{- if $needsTLS }}
- name: AES_{{ upper .name }}_TLS_CERT
  value: {{ .root.Values.global.tls.mountPath }}/tls.crt
- name: AES_{{ upper .name }}_TLS_KEY
  value: {{ .root.Values.global.tls.mountPath }}/tls.key
- name: AES_{{ upper .name }}_TLS_CA
  value: {{ .root.Values.global.tls.mountPath }}/ca.crt
{{- end }}
{{- end }}
{{- end }}

{{- define "aes-common.kafkaTransportEnv" -}}
{{- end }}

{{- define "aes-common.commonEnv" -}}
- name: AES_LOG_LEVEL
  value: {{ .root.Values.global.config.logLevel | quote }}
{{- if .root.Values.global.config.otlpEndpoint }}
- name: AES_{{ upper .name }}_OTLP_ENDPOINT
  value: {{ .root.Values.global.config.otlpEndpoint | quote }}
{{- end }}
{{- if .svc.needsDB }}
- name: AES_PG_DSN
  valueFrom:
    secretKeyRef:
      name: {{ include "aes-common.secretName" .root }}
      key: pg-dsn
{{- end }}
{{- range $k, $v := (.svc.env | default dict) }}
- name: {{ $k }}
  value: {{ $v | quote }}
{{- end }}
{{- include "aes-common.tlsEnv" . | nindent 0 }}
{{- end }}

{{/*
Renders Deployment, Service and optional HPA for one AES microservice.
Context: dict "root" <subchart> "name" <svc> "svc" <cfg>
*/}}
{{- define "aes-common.serviceWorkload" -}}
{{- $root := .root -}}
{{- $name := .name -}}
{{- $svc := .svc -}}
{{- if $svc.enabled }}
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ $root.Release.Name }}-{{ $name }}
  labels:
    app.kubernetes.io/name: aes-{{ $name }}
    {{- include "aes-common.labels" $root | nindent 4 }}
spec:
  {{- if not $svc.hpa.enabled }}
  replicas: {{ $svc.replicas }}
  {{- end }}
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 0
      maxSurge: 1
  selector:
    matchLabels:
      app.kubernetes.io/name: aes-{{ $name }}
  template:
    metadata:
      labels:
        app.kubernetes.io/name: aes-{{ $name }}
        {{- include "aes-common.labels" $root | nindent 8 }}
    spec:
      serviceAccountName: {{ include "aes-common.serviceAccountName" $root }}
      securityContext:
        runAsNonRoot: true
        runAsUser: 65532
      {{- if $root.Values.global.tls.enabled }}
      volumes:
        {{- $needsTLS := or $svc.grpc false }}
        {{- if $needsTLS }}
        - name: mtls-certs
          secret:
            secretName: {{ $root.Release.Name }}-{{ $name }}-mtls
            items:
              - key: tls.crt
                path: tls.crt
              - key: tls.key
                path: tls.key
              - key: ca.crt
                path: ca.crt
        {{- end }}
      {{- end }}
      containers:
        - name: {{ $name }}
          image: {{ include "aes-common.image" (dict "root" $root "name" $name "svc" $svc) }}
          imagePullPolicy: {{ $root.Values.global.image.pullPolicy }}
          ports:
            - name: http
              containerPort: {{ default 8080 $svc.httpPort }}
            {{- if $svc.grpc }}
            - name: grpc
              containerPort: 9090
            {{- end }}
            {{- if $svc.mcp }}
            - name: mcp
              containerPort: 8090
            {{- end }}
          env:
            {{- include "aes-common.commonEnv" (dict "root" $root "name" $name "svc" $svc) | nindent 12 }}
          {{- if $root.Values.global.tls.enabled }}
          volumeMounts:
            {{- $needsTLS := or $svc.grpc false }}
            {{- if $needsTLS }}
            - name: mtls-certs
              mountPath: {{ $root.Values.global.tls.mountPath }}
              readOnly: true
            {{- end }}
          {{- end }}
          livenessProbe:
            httpGet: { path: /healthz, port: http }
            initialDelaySeconds: 5
            periodSeconds: 10
          readinessProbe:
            httpGet: { path: /readyz, port: http }
            initialDelaySeconds: 5
            periodSeconds: 5
          resources:
            {{- toYaml $svc.resources | nindent 12 }}
---
apiVersion: v1
kind: Service
metadata:
  name: {{ $root.Release.Name }}-{{ $name }}
  labels:
    app.kubernetes.io/name: aes-{{ $name }}
    {{- include "aes-common.labels" $root | nindent 4 }}
spec:
  selector:
    app.kubernetes.io/name: aes-{{ $name }}
  ports:
    - name: http
      port: {{ default 8080 $svc.httpPort }}
      targetPort: http
    {{- if $svc.grpc }}
    - name: grpc
      port: 9090
      targetPort: grpc
    {{- end }}
    {{- if $svc.mcp }}
    - name: mcp
      port: 8090
      targetPort: mcp
    {{- end }}
{{- if $svc.hpa.enabled }}
---
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: {{ $root.Release.Name }}-{{ $name }}
  labels:
    {{- include "aes-common.labels" $root | nindent 4 }}
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: {{ $root.Release.Name }}-{{ $name }}
  minReplicas: {{ $svc.hpa.minReplicas }}
  maxReplicas: {{ $svc.hpa.maxReplicas }}
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: {{ $svc.hpa.targetCPU }}
{{- end }}
{{- end }}
{{- end }}
