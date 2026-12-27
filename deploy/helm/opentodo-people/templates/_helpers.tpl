{{/* Name and labels, as in helm create. */}}
{{- define "opentodo-people.name" -}}
{{- .Chart.Name | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "opentodo-people.fullname" -}}
{{- if contains .Chart.Name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name .Chart.Name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}

{{- define "opentodo-people.selectorLabels" -}}
app.kubernetes.io/name: {{ include "opentodo-people.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "opentodo-people.labels" -}}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{ include "opentodo-people.selectorLabels" . }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/* The image: the tag defaults to the chart's appVersion, the release it was published with. */}}
{{- define "opentodo-people.image" -}}
{{- printf "%s:%s" .Values.image.repository (.Values.image.tag | default .Chart.AppVersion) }}
{{- end }}

{{/* The Secret holding OTPE_SETUP_CODE, or empty when there is none. */}}
{{- define "opentodo-people.setupCodeSecret" -}}
{{- if .Values.setupCode.existingSecret }}
{{- .Values.setupCode.existingSecret }}
{{- else if .Values.setupCode.generate }}
{{- printf "%s-setup-code" (include "opentodo-people.fullname" .) }}
{{- end }}
{{- end }}

{{/* OTPE_PUBLIC_URL: the value from env, or https://<ingress.host> for an Ingress with tls. */}}
{{- define "opentodo-people.publicUrl" -}}
{{- $v := index .Values.env "OTPE_PUBLIC_URL" | default "" }}
{{- if and (not $v) .Values.ingress.enabled .Values.ingress.tls }}
{{- printf "https://%s" .Values.ingress.host }}
{{- else }}
{{- $v }}
{{- end }}
{{- end }}
