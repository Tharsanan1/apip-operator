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

package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// OperatorConfig holds the runtime configuration for the operator
type OperatorConfig struct {
	// Gateway configuration
	Gateway GatewayConfig

	// Reconciliation configuration
	Reconciliation ReconciliationConfig

	// Logging configuration
	Logging LoggingConfig
}

// GatewayConfig holds configuration for gateway deployments
type GatewayConfig struct {
	// ManifestPath is the path to the Kubernetes manifest file to apply
	// Deprecated: Use ManifestTemplatePath instead
	ManifestPath string

	// ManifestTemplatePath is the path to the templated Kubernetes manifest file
	ManifestTemplatePath string

	// ControlPlaneHost is the gateway control plane host
	ControlPlaneHost string

	// ControlPlaneToken is the authentication token for control plane
	ControlPlaneToken string

	// StorageType defines the storage backend (sqlite, postgres, etc.)
	StorageType string

	// StorageSQLitePath is the path for SQLite database
	StorageSQLitePath string

	// DefaultImage is the default gateway controller image
	DefaultImage string

	// DefaultRouterImage is the default router image
	DefaultRouterImage string

	// DefaultReplicas is the default number of replicas
	DefaultReplicas int32
}

// ReconciliationConfig holds reconciliation loop configuration
type ReconciliationConfig struct {
	// SyncPeriod is the minimum frequency at which watched resources are reconciled
	SyncPeriod time.Duration

	// MaxConcurrentReconciles is the maximum number of concurrent reconciles
	MaxConcurrentReconciles int
}

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	// Level is the log level (debug, info, warn, error)
	Level string

	// Development enables development mode logging
	Development bool
}

// NewDefaultConfig returns a new OperatorConfig with default values
func NewDefaultConfig() *OperatorConfig {
	return &OperatorConfig{
		Gateway: GatewayConfig{
			ManifestPath:         "internal/controller/resources/api-platform-gateway-k8s-manifests.yaml",
			ManifestTemplatePath: "internal/controller/resources/api-platform-gateway-k8s-manifests.yaml.tmpl",
			ControlPlaneHost:     "host.docker.internal:8443",
			ControlPlaneToken:    "",
			StorageType:          "sqlite",
			StorageSQLitePath:    "./data/gateway.db",
			DefaultImage:         "wso2/gateway-controller:latest",
			DefaultRouterImage:   "wso2/gateway-router:latest",
			DefaultReplicas:      1,
		},
		Reconciliation: ReconciliationConfig{
			SyncPeriod:              10 * time.Minute,
			MaxConcurrentReconciles: 1,
		},
		Logging: LoggingConfig{
			Level:       "info",
			Development: true,
		},
	}
}

// LoadConfig loads configuration from environment variables and flags
func LoadConfig() (*OperatorConfig, error) {
	cfg := NewDefaultConfig()

	// Load from environment variables
	if manifestPath := os.Getenv("GATEWAY_MANIFEST_PATH"); manifestPath != "" {
		cfg.Gateway.ManifestPath = manifestPath
	}

	if manifestTemplatePath := os.Getenv("GATEWAY_MANIFEST_TEMPLATE_PATH"); manifestTemplatePath != "" {
		cfg.Gateway.ManifestTemplatePath = manifestTemplatePath
	}

	if cpHost := os.Getenv("GATEWAY_CONTROLPLANE_HOST"); cpHost != "" {
		cfg.Gateway.ControlPlaneHost = cpHost
	}

	if cpToken := os.Getenv("GATEWAY_CONTROLPLANE_TOKEN"); cpToken != "" {
		cfg.Gateway.ControlPlaneToken = cpToken
	}

	if storageType := os.Getenv("GATEWAY_STORAGE_TYPE"); storageType != "" {
		cfg.Gateway.StorageType = storageType
	}

	if sqlitePath := os.Getenv("GATEWAY_STORAGE_SQLITE_PATH"); sqlitePath != "" {
		cfg.Gateway.StorageSQLitePath = sqlitePath
	}

	if image := os.Getenv("GATEWAY_DEFAULT_IMAGE"); image != "" {
		cfg.Gateway.DefaultImage = image
	}

	if routerImage := os.Getenv("GATEWAY_ROUTER_IMAGE"); routerImage != "" {
		cfg.Gateway.DefaultRouterImage = routerImage
	}

	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		cfg.Logging.Level = logLevel
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

// Validate validates the configuration
func (c *OperatorConfig) Validate() error {
	// Validate manifest path exists
	if c.Gateway.ManifestPath != "" {
		absPath, err := filepath.Abs(c.Gateway.ManifestPath)
		if err != nil {
			return fmt.Errorf("invalid manifest path: %w", err)
		}

		if _, err := os.Stat(absPath); err != nil {
			return fmt.Errorf("manifest file not found at %s: %w", absPath, err)
		}

		// Update to absolute path
		c.Gateway.ManifestPath = absPath
	}

	// Validate log level
	validLogLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
	}
	if !validLogLevels[c.Logging.Level] {
		return fmt.Errorf("invalid log level: %s (must be debug, info, warn, or error)", c.Logging.Level)
	}

	// Validate reconciliation config
	if c.Reconciliation.MaxConcurrentReconciles < 1 {
		return fmt.Errorf("max concurrent reconciles must be at least 1")
	}

	return nil
}
