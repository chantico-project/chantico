/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"context"
	"crypto/tls"
	"flag"
	"net"
	"os"

	// Import all Kubernetes client auth plugins (e.g. Azure, GCP, OIDC, etc.)
	// to ensure that exec-entrypoint and run can make use of them.
	_ "k8s.io/client-go/plugin/pkg/client/auth"

	uzap "go.uber.org/zap"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/metrics/filters"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/webhook"

	chanticov1alpha1 "chantico/api/v1alpha1"
	"chantico/internal/alerts"
	config "chantico/internal/configuration"
	"chantico/internal/controller"
	"chantico/internal/datacenterresource"
	"chantico/internal/filestore"
	md "chantico/internal/measurementdevice"
	"chantico/internal/physicalmeasurement"

	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	monitoringv1alpha1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1alpha1"
	// +kubebuilder:scaffold:imports
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
)

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))

	utilruntime.Must(chanticov1alpha1.AddToScheme(scheme))

	// Kube Prometheus Operator Schemas
	utilruntime.Must(monitoringv1.AddToScheme(scheme))
	utilruntime.Must(monitoringv1alpha1.AddToScheme(scheme))
	// +kubebuilder:scaffold:scheme
}

func configureWatchNamespace() cache.Options {
	cacheOpts := cache.Options{}
	if config.ValidatedEnv.WatchNamespace != config.AllNamespaces {
		setupLog.Info("restricting watches to a single namespace", "namespace", config.ValidatedEnv.WatchNamespace)
		cacheOpts.DefaultNamespaces = map[string]cache.Config{
			config.ValidatedEnv.WatchNamespace: {},
		}
		// The SNMP exporter Deployment always lives in the operator's own namespace,
		// regardless of which namespace is being watched for custom resources, so
		// include operator namespace when it differs from the watch namespace.
		if config.ValidatedEnv.PodNamespace != config.ValidatedEnv.WatchNamespace {
			cacheOpts.DefaultNamespaces[config.ValidatedEnv.PodNamespace] = cache.Config{}
		}
	} else {
		setupLog.Info("watching resources in all namespaces")
	}
	return cacheOpts
}

func setupDatacenterResourceController(_ context.Context, mgr ctrl.Manager, f flags) error {
	ruleConfigurer := &datacenterresource.PrometheusRecordingRuleConfigurer{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}
	return (&controller.DataCenterResourceReconciler{
		Client:         mgr.GetClient(),
		RuleConfigurer: ruleConfigurer,
		Alerting:       f.alerting,
	}).SetupWithManager(mgr)
}

func setupMeasurementDeviceController(ctx context.Context, mgr ctrl.Manager, _ flags) error {
	if err := controller.EnsureMergedSNMPConfig(ctx, mgr.GetAPIReader(), mgr.GetClient(), config.ValidatedEnv.PodNamespace); err != nil {
		return err
	}

	return (&controller.MeasurementDeviceReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
		Jobs:   md.SNMPGeneratorJobBuilder{},
		Files:  filestore.VolumeFileStore{Root: config.ValidatedEnv.VolumeLocation},
	}).SetupWithManager(mgr)
}

func setupPhysicalMeasurementController(_ context.Context, mgr ctrl.Manager, f flags) error {
	targetConfigurer := &physicalmeasurement.PrometheusTargetConfigurer{
		Client:              mgr.GetClient(),
		Scheme:              mgr.GetScheme(),
		SNMPExporterAddress: net.JoinHostPort(config.ValidatedEnv.SnmpExporterServiceHost, config.ValidatedEnv.SnmpExporterServicePort),
	}

	return (&controller.PhysicalMeasurementReconciler{
		Client:           mgr.GetClient(),
		TargetConfigurer: targetConfigurer,
		Alerting:         f.alerting,
	}).SetupWithManager(mgr)
}

var controllerSetupFuncs = []struct {
	name  string
	setup func(context.Context, ctrl.Manager, flags) error
}{
	{name: "DataCenterResource", setup: setupDatacenterResourceController},
	{name: "MeasurementDevice", setup: setupMeasurementDeviceController},
	{name: "PhysicalMeasurement", setup: setupPhysicalMeasurementController},
}

type flags struct {
	metricsAddr          string
	enableLeaderElection bool
	probeAddr            string
	secureMetrics        bool
	enableHTTP2          bool
	webhookCertDir       string
	alerting             bool
}

// parseFlags parses the command line flags and sets up the logger.
func parseFlags() flags {
	var f flags
	flag.StringVar(&f.metricsAddr, "metrics-bind-address", "0", "The address the metrics endpoint binds to. "+
		"Use :8443 for HTTPS or :8080 for HTTP, or leave as 0 to disable the metrics service.")
	flag.StringVar(&f.probeAddr, "health-probe-bind-address", ":8081", "The address the probe endpoint binds to.")
	flag.BoolVar(&f.enableLeaderElection, "leader-elect", false,
		"Enable leader election for controller manager. "+
			"Enabling this will ensure there is only one active controller manager.")
	flag.BoolVar(&f.secureMetrics, "metrics-secure", true,
		"If set, the metrics endpoint is served securely via HTTPS. Use --metrics-secure=false to use HTTP instead.")
	flag.BoolVar(&f.enableHTTP2, "enable-http2", false,
		"If set, HTTP/2 will be enabled for the metrics and webhook servers")
	flag.StringVar(&f.webhookCertDir, "webhook-cert-dir", "",
		"The directory with the tls.crt, tls.key and ca.crt files of the webhook server, which receives "+
			"Alertmanager notifications. Defaults to the controller-runtime directory, where the chart mounts them.")
	flag.BoolVar(&f.alerting, "alerting", true,
		"If set, Alertmanager sends health alerts to the webhook server. Use --alerting=false to mark the health "+
			"conditions of resources as Unknown with reason AlertingDisabled.")

	opts := zap.Options{
		Development: true,
		ZapOpts:     []uzap.Option{uzap.WithCaller(true)},
	}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()
	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))
	return f
}

func tlsOptions(enableHTTP2 bool) []func(*tls.Config) {
	if enableHTTP2 {
		return nil
	}
	// if the enable-http2 flag is false (the default), http/2 should be disabled
	// due to its vulnerabilities. More specifically, disabling http/2 will
	// prevent from being vulnerable to the HTTP/2 Stream Cancellation and
	// Rapid Reset CVEs. For more information see:
	// - https://github.com/advisories/GHSA-qppj-fm5r-hxr3
	// - https://github.com/advisories/GHSA-4374-p667-p6c8
	disableHTTP2 := func(c *tls.Config) {
		setupLog.Info("disabling http/2")
		c.NextProtos = []string{"http/1.1"}
	}
	return []func(*tls.Config){disableHTTP2}
}

func metricsOptions(f flags, tlsOpts []func(*tls.Config)) metricsserver.Options {
	// Metrics endpoint is enabled in 'config/default/kustomization.yaml'. The Metrics options configure the server.
	// More info:
	// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.19.0/pkg/metrics/server
	// - https://book.kubebuilder.io/reference/metrics.html
	metricsServerOptions := metricsserver.Options{
		BindAddress:   f.metricsAddr,
		SecureServing: f.secureMetrics,
		// TODO(user): TLSOpts is used to allow configuring the TLS config used for the server. If certificates are
		// not provided, self-signed certificates will be generated by default. This option is not recommended for
		// production environments as self-signed certificates do not offer the same level of trust and security
		// as certificates issued by a trusted Certificate Authority (CA). The primary risk is potentially allowing
		// unauthorized access to sensitive metrics data. Consider replacing with CertDir, CertName, and KeyName
		// to provide certificates, ensuring the server communicates using trusted and secure certificates.
		TLSOpts: tlsOpts,
	}

	if f.secureMetrics {
		// FilterProvider is used to protect the metrics endpoint with authn/authz.
		// These configurations ensure that only authorized users and service accounts
		// can access the metrics endpoint. The RBAC are configured in 'config/rbac/kustomization.yaml'. More info:
		// https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.19.0/pkg/metrics/filters#WithAuthenticationAndAuthorization
		metricsServerOptions.FilterProvider = filters.WithAuthenticationAndAuthorization
	}
	return metricsServerOptions
}

func validateEnv() {
	var errs []error
	config.ValidatedEnv, errs = config.ValidateEnv()
	if errs != nil {
		for _, err := range errs {
			setupLog.Error(err, "error reading environment variable")
		}
		os.Exit(1)
	}
}

// seedFileStore creates the directories that MIB uploads and the generator Jobs expect on the data volume.
func seedFileStore() {
	fileStore := filestore.VolumeFileStore{Root: config.ValidatedEnv.VolumeLocation}
	mibsDir := fileStore.Resolve(md.MibsSubDir)
	if err := os.MkdirAll(mibsDir, 0777); err != nil {
		setupLog.Error(err, "unable to create MIB directory", "path", mibsDir)
		os.Exit(1)
	}
	outputDir := fileStore.Resolve(md.GeneratorOutputSubDir)
	if err := os.MkdirAll(outputDir, 0750); err != nil {
		setupLog.Error(err, "unable to create generator output directory", "path", outputDir)
		os.Exit(1)
	}
}

func setupControllers(ctx context.Context, mgr ctrl.Manager, f flags) {
	for _, controllerSetup := range controllerSetupFuncs {
		if err := controllerSetup.setup(ctx, mgr, f); err != nil {
			setupLog.Error(err, "unable to set up controller", "controller", controllerSetup.name)
			os.Exit(1)
		}
	}
	// +kubebuilder:scaffold:builder

	mgr.GetWebhookServer().Register(alerts.WebhookPath, &alerts.Handler{
		Client:   mgr.GetClient(),
		Log:      ctrl.Log.WithName("AlertWebhook"),
		Recorder: mgr.GetEventRecorder("chantico-alert-webhook"),
	})
}

func setupHealthChecks(mgr ctrl.Manager) {
	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up health check")
		os.Exit(1)
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up ready check")
		os.Exit(1)
	}
}

func main() {
	f := parseFlags()
	tlsOpts := tlsOptions(f.enableHTTP2)
	validateEnv()
	seedFileStore()

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:  scheme,
		Metrics: metricsOptions(f, tlsOpts),
		WebhookServer: alerts.NewServer(webhook.Options{
			TLSOpts: tlsOpts,
			CertDir: f.webhookCertDir,
		}, ctrl.Log.WithName("AlertWebhook")),
		HealthProbeBindAddress: f.probeAddr,
		LeaderElection:         f.enableLeaderElection,
		LeaderElectionID:       "c8b0fb2f.chantico-project.github.io",
		Cache:                  configureWatchNamespace(),
	})
	if err != nil {
		setupLog.Error(err, "unable to start manager")
		os.Exit(1)
	}

	ctx := ctrl.SetupSignalHandler()
	setupControllers(ctx, mgr, f)
	setupHealthChecks(mgr)

	setupLog.Info("Starting Chantico manager")
	if err := mgr.Start(ctx); err != nil {
		setupLog.Error(err, "problem running manager")
		os.Exit(1)
	}
}
