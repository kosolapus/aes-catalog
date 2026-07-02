{{/* Common labels */}}
{{- define "aes.labels" -}}
app.kubernetes.io/part-of: aes-platform
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version }}
{{- end }}

{{/* Service account name */}}
{{- define "aes.serviceAccountName" -}}
{{- if .Values.serviceAccount.name }}{{ .Values.serviceAccount.name }}{{- else }}{{ .Release.Name }}{{- end }}
{{- end }}

{{/* Secret name holding platform credentials */}}
{{- define "aes.secretName" -}}
{{- if .Values.secrets.existingSecret }}{{ .Values.secrets.existingSecret }}{{- else }}{{ .Release.Name }}-secrets{{- end }}
{{- end }}

{{/* Full image reference for a service. Context: dict "root" . "name" <svc> */}}
{{- define "aes.image" -}}
{{ .root.Values.image.registry }}/aes-{{ .name }}:{{ .root.Values.image.tag }}
{{- end }}

{{/* Common env for every AES service. Context: dict "root" . "name" <svc> "svc" <cfg> */}}
{{- define "aes.commonEnv" -}}
- name: AES_LOG_LEVEL
  value: {{ .root.Values.config.logLevel | quote }}
- name: AES_KAFKA_BROKERS
  value: {{ .root.Values.config.kafkaBrokers | quote }}
- name: AES_REDIS_ADDR
  value: {{ .root.Values.config.redisAddr | quote }}
- name: AES_MINIO_ENDPOINT
  value: {{ .root.Values.config.minioEndpoint | quote }}
{{- if .root.Values.config.otlpEndpoint }}
- name: AES_{{ upper .name }}_OTLP_ENDPOINT
  value: {{ .root.Values.config.otlpEndpoint | quote }}
{{- end }}
{{- if .svc.needsDB }}
- name: AES_PG_DSN
  valueFrom:
    secretKeyRef:
      name: {{ include "aes.secretName" .root }}
      key: pg-dsn
{{- end }}
- name: AES_MINIO_ACCESS_KEY
  valueFrom:
    secretKeyRef:
      name: {{ include "aes.secretName" .root }}
      key: minio-access-key
- name: AES_MINIO_SECRET_KEY
  valueFrom:
    secretKeyRef:
      name: {{ include "aes.secretName" .root }}
      key: minio-secret-key
{{- if eq .name "gateway" }}
- name: AES_GATEWAY_API_KEYS
  valueFrom:
    secretKeyRef:
      name: {{ include "aes.secretName" .root }}
      key: gateway-api-keys
{{- end }}
{{- range $k, $v := (.svc.env | default dict) }}
- name: {{ $k }}
  value: {{ $v | quote }}
{{- end }}
{{- end }}
