{{/*
Returns the Chantico services that can be exposed through a route, keyed by route name.
Shared by the gateway HTTPRoutes and the Ingresses.
*/}}
{{- define "chantico.routeBackends" -}}
{{- $backends := dict -}}
{{- $grafana := index .Values "kube-prometheus-stack" "grafana" -}}
{{- if and .Values.prometheus.useOperator $grafana.enabled -}}
{{- $_ := set $backends "grafana" (dict "service" "chantico-grafana" "port" 3000) -}}
{{- end -}}
{{- $_ := set $backends "filebrowser" (dict "service" "chantico-filebrowser" "port" 80) -}}
{{- if (index .Values "visualisationWebapp").enabled -}}
{{- $_ := set $backends "visualisationWebapp" (dict "service" "chantico-visualisation-webapp" "port" 80) -}}
{{- end -}}
{{- $_ := set $backends "prometheus" (dict "service" "chantico-prometheus" "port" 9090 "hostRequired" true) -}}
{{- if .Values.victoriaMetrics.enabled -}}
{{- $_ := set $backends "victoriaMetrics" (dict "service" "chantico-victoriametrics" "port" 8428 "hostRequired" true) -}}
{{- end -}}
{{- toYaml $backends -}}
{{- end -}}

{{/*
Renders an image reference from an image values block.
The global imageRegistry, when set, takes precedence over the image registry.
A digest, when set, is used instead of the tag.
*/}}
{{- define "chantico.image" -}}
{{- $registry := .global.imageRegistry | default .image.registry -}}
{{- $image := .image.repository -}}
{{- if $registry -}}
{{- $image = printf "%s/%s" $registry .image.repository -}}
{{- end -}}
{{- if .image.digest -}}
{{- printf "%s@%s" $image .image.digest -}}
{{- else -}}
{{- printf "%s:%s" $image (.image.tag | default .defaultTag) -}}
{{- end -}}
{{- end -}}

{{/* Non-empty when a controller, in the cluster or at alertWebhook.hostAddress, receives health alerts */}}
{{- define "chantico.alertWebhookEnabled" -}}
{{- if or .Values.alertWebhook.hostAddress (and .Values.controller.include .Values.controller.image.repository) -}}
true
{{- end -}}
{{- end -}}
