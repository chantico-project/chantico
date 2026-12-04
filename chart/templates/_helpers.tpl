{{/* Non-empty when a controller, in the cluster or at controller.hostAddress, receives health alerts */}}
{{- define "chantico.alertWebhookEnabled" -}}
{{- if or .Values.controller.hostAddress (and .Values.controller.include .Values.controller.image.repository) -}}
true
{{- end -}}
{{- end -}}
