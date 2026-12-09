package physicalmeasurement

import (
	chantico "chantico/api/v1alpha1"
	"chantico/internal/k8s"

	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	monitoringv1alpha1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"context"
	"fmt"

	"sigs.k8s.io/controller-runtime/pkg/client"
)

type FileTargets struct{}

type PrometheusTargetConfigurer struct {
	Client              client.Client
	Scheme              *runtime.Scheme
	SNMPExporterAddress string
}

func (targets *PrometheusTargetConfigurer) Reconcile(
	ctx context.Context,
	measurement *chantico.PhysicalMeasurement,
) error {
	if err := targets.reconcileScrapeConfig(ctx, measurement); err != nil {
		return err
	}
	return targets.reconcileHealthRule(ctx, measurement)
}

func (targets *PrometheusTargetConfigurer) reconcileScrapeConfig(
	ctx context.Context,
	measurement *chantico.PhysicalMeasurement,
) error {
	metricsPath := measurement.Spec.MetricsPath
	if metricsPath == "" {
		metricsPath = chantico.DefaultMetricsPath(measurement.Spec.Type)
	}

	scrapeConfig := &monitoringv1alpha1.ScrapeConfig{
		ObjectMeta: metav1.ObjectMeta{
			Name:      measurement.Name,
			Namespace: measurement.Namespace,
			Labels:    k8s.ManagedResourceLabels,
		},
		Spec: monitoringv1alpha1.ScrapeConfigSpec{
			MetricsPath: &metricsPath,
			StaticConfigs: []monitoringv1alpha1.StaticConfig{
				{
					Targets: []monitoringv1alpha1.Target{
						monitoringv1alpha1.Target(measurement.Spec.Ip),
					},
					Labels: CreateTargetLabels(measurement),
				},
			},
		},
	}
	if measurement.Spec.Type == chantico.PhysicalMeasurementTypeSNMP {
		if targets.SNMPExporterAddress == "" {
			return fmt.Errorf("SNMP exporter address is required")
		}
		scrapeConfig.Spec.RelabelConfigs = []monitoringv1.RelabelConfig{
			{
				SourceLabels: []monitoringv1.LabelName{"__address__"},
				TargetLabel:  "__param_target",
			},
			{
				SourceLabels: []monitoringv1.LabelName{"__param_target"},
				TargetLabel:  "instance",
			},
			{
				TargetLabel: "__address__",
				Replacement: &targets.SNMPExporterAddress,
			},
		}
	}
	err := k8s.ApplyWithOwner(ctx, targets.Client, targets.Scheme, measurement, scrapeConfig, func(existing, desired *monitoringv1alpha1.ScrapeConfig) {
		existing.Spec = desired.Spec
	})
	if err != nil {
		return fmt.Errorf("reconcile scrape config: %w", err)
	}
	return nil
}

func healthRule(measurement *chantico.PhysicalMeasurement) *monitoringv1.PrometheusRule {
	return &monitoringv1.PrometheusRule{
		ObjectMeta: metav1.ObjectMeta{
			Name:      HealthRuleName(measurement),
			Namespace: measurement.Namespace,
		},
	}
}

func (targets *PrometheusTargetConfigurer) reconcileHealthRule(
	ctx context.Context,
	measurement *chantico.PhysicalMeasurement,
) error {
	rule := healthRule(measurement)
	rule.Labels = k8s.ManagedResourceLabels
	rule.Spec = HealthRuleSpec(measurement)
	err := k8s.ApplyWithOwner(ctx, targets.Client, targets.Scheme, measurement, rule, func(existing, desired *monitoringv1.PrometheusRule) {
		existing.Spec = desired.Spec
	})
	if err != nil {
		return fmt.Errorf("reconcile health rule: %w", err)
	}
	return nil
}

func (targets *PrometheusTargetConfigurer) Delete(
	ctx context.Context,
	measurement *chantico.PhysicalMeasurement,
) error {
	scrapeConfig := &monitoringv1alpha1.ScrapeConfig{
		ObjectMeta: metav1.ObjectMeta{
			Name:      measurement.Name,
			Namespace: measurement.Namespace,
		},
	}
	if err := client.IgnoreNotFound(targets.Client.Delete(ctx, scrapeConfig)); err != nil {
		return fmt.Errorf("delete scrape config: %w", err)
	}
	if err := client.IgnoreNotFound(targets.Client.Delete(ctx, healthRule(measurement))); err != nil {
		return fmt.Errorf("delete health rule: %w", err)
	}
	return nil
}
