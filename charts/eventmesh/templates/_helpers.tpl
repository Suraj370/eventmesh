{{/*
Expand the name of the chart.
*/}}
{{- define "eventmesh.name" -}}
{{- .Chart.Name }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "eventmesh.labels" -}}
app.kubernetes.io/name: {{ include "eventmesh.name" . }}
app.kubernetes.io/version: {{ .Chart.AppVersion }}
helm.sh/chart: {{ .Chart.Name }}-{{ .Chart.Version }}
{{- end }}

{{/*
Busybox init container that blocks until the given DNS name resolves.
Usage: {{ include "eventmesh.waitFor" (dict "name" "kafka" "host" "eventmesh-kafka") }}
*/}}
{{- define "eventmesh.waitFor" -}}
- name: wait-for-{{ .name }}
  image: busybox:1.28
  command: ['sh', '-c', 'until nslookup {{ .host }}; do echo waiting for {{ .name }}; sleep 2; done']
{{- end }}
