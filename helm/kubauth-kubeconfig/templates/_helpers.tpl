


{{/*
Create a default fully qualified app name, to use as base bame for all ressources.
Use the release name by default
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
*/}}
{{- define "kubauth-kit.baseName" -}}
{{- if .Values.baseNameOverride }}
{{- .Values.baseNameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}



{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "kubauth-kit.chartName" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "kubauth-kit.labels" -}}
helm.sh/chart: {{ include "kubauth-kit.chartName" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}


{{/*
Selector labels
*/}}
{{- define "kubauth-kit.selectorLabels" -}}
app.kubernetes.io/name: {{ include "kubauth-kit.baseName" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Create the name of the deployment to use
*/}}
{{- define "kubauth-kit.deploymentName" -}}
{{- default (printf "%s" (include "kubauth-kit.baseName" .)) .Values.deploymentName }}
{{- end }}



{{/* --------------------------------------------------------------------- server */}}


{{/*
Create the name of the userdb server certificate
*/}}
{{- define "kubauth-kit.server.certificateName" -}}
{{- default (printf "%s-server" (include "kubauth-kit.baseName" .)) .Values.serveCertificateName }}
{{- end }}

{{/*
Create the name of the secret hosting the server certificate
*/}}
{{- define "kubauth-kit.server.certificateSecretName" -}}
{{- default (printf "%s-server-cert" (include "kubauth-kit.baseName" .)) .Values.serverCertificateSecretName }}
{{- end }}


{{/*
Create the name of the userdb service
*/}}
{{- define "kubauth-kit.server.serviceName" -}}
{{- default (printf "%s-server" (include "kubauth-kit.baseName" .)) .Values.serverServiceName }}
{{- end }}

{{/*
Create the name of the ingress
*/}}
{{- define "kubauth-kit.ingressName" -}}
{{- default (printf "%s" (include "kubauth-kit.baseName" .)) .Values.ingressName }}
{{- end }}

{{/*
Create the name of the netpol to allow ingress => service
*/}}
{{- define "kubauth-kit.ingressNetworkPolicyName" -}}
{{- default (printf "%s-ingress" (include "kubauth-kit.baseName" .)) .Values.ingressNetworkPolicyName }}
{{- end }}


{{/* --------------------------------------------------------------------- rbac */}}

{{/*
Create the name of the service account to use
*/}}
{{- define "kubauth-kit.serviceAccountName" -}}
{{- default (printf "%s" (include "kubauth-kit.baseName" .)) .Values.serviceAccountName }}
{{- end }}

{{/*
Create the name of the associated clusterRole
*/}}
{{- define "kubauth-kit.roleName" -}}
{{- default (printf "%s" (include "kubauth-kit.baseName" .)) .Values.roleName }}
{{- end }}

