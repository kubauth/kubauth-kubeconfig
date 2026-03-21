/*
Copyright 2025 Kubotal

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

package cmd

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"kubauth-kubeconfig/internal/global"
	"kubauth-kubeconfig/internal/httpsrv"
	"kubauth-kubeconfig/internal/k8sapi"
	"kubauth-kubeconfig/internal/misc"
	"kubauth-kubeconfig/pkg/proto"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/go-logr/logr"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

var serverParams struct {
	logConfig  misc.LogConfig
	httpConfig httpsrv.Config
	//issuerCA   struct {
	//	secretName string
	//	caName     string
	//}
	namespace string
}

func init() {
	serverCmd.PersistentFlags().StringVarP(&serverParams.logConfig.Mode, "logMode", "", "text", "Log mode ('text' or 'json')")
	serverCmd.PersistentFlags().StringVarP(&serverParams.logConfig.Level, "logLevel", "l", "INFO", "Log level(DEBUG, INFO, WARN, ERROR)")
	serverCmd.PersistentFlags().BoolVarP(&serverParams.httpConfig.Tls, "tls", "t", false, "enable TLS")
	serverCmd.PersistentFlags().IntVar(&serverParams.httpConfig.DumpExchanges, "dumpExchanges", 0, "Dump http server req/resp (0, 1, 2 or 3)")
	serverCmd.PersistentFlags().StringVarP(&serverParams.httpConfig.BindAddr, "bindAddr", "a", "0.0.0.0", "Bind Address")
	serverCmd.PersistentFlags().IntVarP(&serverParams.httpConfig.BindPort, "bindPort", "p", 8282, "Bind port")
	serverCmd.PersistentFlags().StringVarP(&serverParams.httpConfig.CertDir, "certDir", "", "", "Certificate Directory")
	serverCmd.PersistentFlags().StringVar(&serverParams.httpConfig.CertName, "certName", "tls.crt", "Certificate Directory")
	serverCmd.PersistentFlags().StringVar(&serverParams.httpConfig.KeyName, "keyName", "tls.key", "Certificate Directory")

	//serverCmd.PersistentFlags().StringVar(&serverParams.issuerCA.secretName, "issuerCaSecretName", "", "Secret holding issuer CA certificate")
	//serverCmd.PersistentFlags().StringVar(&serverParams.issuerCA.caName, "issuerCaName", "ca.crt", "CA Certificate Name in the secret")

	serverCmd.PersistentFlags().StringVar(&serverParams.namespace, "namespace", "", "kubauth-kit namespace. For out of kubernetes launch")

}

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Provide configuration info for kubectl clients",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		ctx := context.Background()

		// Set up logger
		logger, err := misc.NewLogger(&serverParams.logConfig)
		if err != nil {
			fmt.Printf("Error creating logger: %v\n", err)
			os.Exit(1)
		}

		logger.Info("Starting Kubauth-kit kubeconfig server", slog.String("logLevel", serverParams.logConfig.Level), slog.String("version", global.Version), slog.String("build", global.BuildTs))

		// Inject logger into context
		ctx = logr.NewContextWithSlogLogger(ctx, logger)

		namespace := serverParams.namespace
		if namespace == "" {
			namespace, err = getCurrentNamespace()
			if err != nil {
				logger.Error(err.Error())
				os.Exit(1)
			}
		}

		clientSet, err := k8sapi.GetClientSet("")
		if err != nil {
			logger.Error("Error creating Kubernetes client", "error", err)
			os.Exit(1)
		}

		// Create HTTP router
		mux := http.NewServeMux()

		// Handler for /namespace/configMap and /configMap patterns
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
				return
			}

			handleConfigMapRequest(w, r, clientSet, namespace, logger)
		})

		// Create and start HTTP server
		httpServer := httpsrv.New("kubauth-kit-server", &serverParams.httpConfig, mux)

		if err := httpServer.Start(ctx); err != nil {
			logger.Error("Error starting HTTP server", "error", err)
			os.Exit(1)
		}
	},
}

// handleConfigMapRequest handles HTTP requests for configMaps
func handleConfigMapRequest(w http.ResponseWriter, r *http.Request, clientset kubernetes.Interface, namespace string, logger *slog.Logger) {
	path := strings.Trim(r.URL.Path, "/")

	if path == "" {
		http.Error(w, "Path cannot be empty", http.StatusBadRequest)
		return
	}

	var configMapName string

	// Parse the path: must start with "kubeconfig"
	// Formats: /kubeconfig, /kubeconfig/configMap or /kubeconfig/namespace/configMap
	parts := strings.Split(path, "/")
	if len(parts) < 1 || parts[0] != "kubeconfig" {
		http.Error(w, "Invalid path format. Expected /kubeconfig or /kubeconfig/<configName>", http.StatusBadRequest)
		return
	}

	if len(parts) == 1 {
		// Format: /kubeconfig (fetch 'default' configMap)
		configMapName = "default"
	} else if len(parts) == 2 {
		// Format: /kubeconfig/configMap
		configMapName = parts[1]
	} else {
		http.Error(w, "Invalid path format. Expected /kubeconfig or /kubeconfig/<configName>", http.StatusBadRequest)
		return
	}

	logger.Info("Fetching configMap", "namespace", namespace, "configMap", configMapName)

	// Fetch the configMap
	cm, err := clientset.CoreV1().ConfigMaps(namespace).Get(context.Background(), configMapName, metav1.GetOptions{})
	if err != nil {
		logger.Error("Error fetching configMap", "error", err, "namespace", namespace, "configMap", configMapName)
		if errors.IsNotFound(err) {
			http.Error(w, fmt.Sprintf("Configuration '%s/%s' does not exists", namespace, configMapName), http.StatusNotFound)
		} else {
			http.Error(w, fmt.Sprintf("Failed to fetch configMap: %v", err), http.StatusInternalServerError)
		}
		return
	}

	// Parse configMap data into KubeconfigConfig
	kubeconfigConfig, err := parseConfigMapToKubeconfigConfig(cm)
	if err != nil {
		logger.Error("Error parsing configMap", "error", err)
		http.Error(w, fmt.Sprintf("Failed to parse configMap: %v", err), http.StatusInternalServerError)
		return
	}

	// Set default values
	err = setDefaultValues(kubeconfigConfig, clientset, namespace, logger)
	if err != nil {
		logger.Error("Error setting default values", "error", err)
		http.Error(w, fmt.Sprintf("Failed to set default values: %v", err), http.StatusInternalServerError)
		return
	}

	// Return the response
	w.Header().Set("Content-Type", "application/json")
	response := proto.KubeconfigResponse{KubeconfigConfig: *kubeconfigConfig}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		logger.Error("Error encoding response", "error", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}

	logger.Info("Successfully returned configMap response", "namespace", namespace, "configMap", configMapName)
}

// parseConfigMapToKubeconfigConfig parses ConfigMap data into KubeconfigConfig
func parseConfigMapToKubeconfigConfig(cm *corev1.ConfigMap) (*proto.KubeconfigConfig, error) {
	var config proto.KubeconfigConfig

	// Look for a key that contains the configuration
	// Try common keys: "config", "kubeconfig", or the first available key
	var configData string
	for _, key := range []string{"kubeconfig", "kubeconfig.yaml", "kubeconfig.json"} {
		if data, exists := cm.Data[key]; exists {
			configData = data
			break
		}
	}

	if configData == "" {
		return nil, fmt.Errorf("no configuration data found in configMap")
	}

	// Try to parse as YAML first, then as JSON
	err := yaml.Unmarshal([]byte(configData), &config)
	if err != nil {
		// If YAML parsing fails, try JSON
		err2 := json.Unmarshal([]byte(configData), &config)
		if err2 != nil {
			return nil, fmt.Errorf("failed to parse configMap data as YAML (%w) or JSON (%w)", err, err2)
		}
	}

	return &config, nil
}

// setDefaultValues sets default values for the KubeconfigConfig
func setDefaultValues(config *proto.KubeconfigConfig, clientset kubernetes.Interface, namespace string, logger *slog.Logger) error {
	// Set default RootCaData from service account CA
	if config.Cluster.RootCaData == "" {
		caFile := "/var/run/secrets/kubernetes.io/serviceaccount/ca.crt"
		caData, err := os.ReadFile(caFile)
		if err != nil {
			logger.Error("Failed to read service account CA file", "error", err, "file", caFile)
			return fmt.Errorf("failed to read service account CA file")
		} else {
			config.Cluster.RootCaData = base64.StdEncoding.EncodeToString(caData)
			logger.Debug("Set default RootCaData from service account")
		}
	}

	// Set default IssuerCaData from the specified secret
	if config.Oidc.IssuerCaData == "" {
		if config.Oidc.IssuerCaSecretName == "" {
			return fmt.Errorf("oidc issuer CA secret name is required")
		}
		issuerSecretNamespace := namespace

		secret, err := clientset.CoreV1().Secrets(issuerSecretNamespace).Get(
			context.Background(),
			config.Oidc.IssuerCaSecretName,
			metav1.GetOptions{},
		)
		if err != nil {
			logger.Warn("Failed to fetch issuer CA secret", "error", err, "namespace", issuerSecretNamespace, "secret", config.Oidc.IssuerCaSecretName)
		} else {
			caName := config.Oidc.IssuerCaName
			if caName == "" {
				caName = "ca.crt"
			}
			if caData, exists := secret.Data[caName]; exists {
				config.Oidc.IssuerCaData = base64.StdEncoding.EncodeToString(caData)
				logger.Debug("Set default IssuerCaData from secret", "namespace", issuerSecretNamespace, "secret", config.Oidc.IssuerCaSecretName)
			} else {
				logger.Warn("CA data not found in secret", "namespace", issuerSecretNamespace, "secret", config.Oidc.IssuerCaSecretName, "key", caName)
			}
		}
	}

	// ENV variable override potential config one.
	clientSecret := os.Getenv("KUBECONFIG_CLIENT_SECRET")
	if clientSecret != "" {
		config.Oidc.ClientSecret = clientSecret
	}

	// Validate HTTPS issuer URL requires CA data
	if strings.HasPrefix(config.Oidc.IssuerURL, "https://") && config.Oidc.IssuerCaData == "" {
		return fmt.Errorf("issuer URL uses HTTPS but no CA certificate data is available")
	}

	return nil
}

// getCurrentNamespace returns the namespace of the current pod
func getCurrentNamespace() (string, error) {
	namespaceFile := "/var/run/secrets/kubernetes.io/serviceaccount/namespace"
	data, err := os.ReadFile(namespaceFile)
	if err != nil {
		return "", fmt.Errorf("failed to read namespace file: %w. If running out or Kubernetes context, set namespace explicitly (--namespace)", err)
	}
	return strings.TrimSpace(string(data)), nil
}
