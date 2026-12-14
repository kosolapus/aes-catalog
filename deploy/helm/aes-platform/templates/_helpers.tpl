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
{{- if eq .name "admin" -}}
{{ (.root.Values.admin.image | default (printf "%s/aes-admin:%s" .root.Values.image.registry .root.Values.image.tag)) }}
{{- else if eq .name "migrate" -}}
{{ .root.Values.image.registry }}/aes-migrate:{{ .root.Values.image.tag }}
{{- else -}}
{{ .root.Values.image.registry }}/aes-{{ .name }}:{{ .root.Values.image.tag }}
{{- end -}}
{{- end }}

{{/* Enabled workload subcharts for cert-manager iteration */}}
{{- define "aes.workloadServices" -}}
ontology,repository,registry
{{- end }}
