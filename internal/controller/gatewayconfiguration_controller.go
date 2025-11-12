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

package controller

import (
	"context"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	apiv1 "github.com/openchoreo/openchoreo/api/v1"
	"github.com/openchoreo/openchoreo/internal/config"
	"github.com/openchoreo/openchoreo/internal/k8sutil"
)

// GatewayConfigurationReconciler reconciles a GatewayConfiguration object
type GatewayConfigurationReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	Config *config.OperatorConfig
}

//+kubebuilder:rbac:groups=api.openchoreo.dev,resources=gatewayconfigurations,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=api.openchoreo.dev,resources=gatewayconfigurations/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=api.openchoreo.dev,resources=gatewayconfigurations/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the GatewayConfiguration object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.17.3/pkg/reconcile
func (r *GatewayConfigurationReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx)

	// Fetch the GatewayConfiguration instance
	gatewayConfig := &apiv1.GatewayConfiguration{}
	if err := r.Get(ctx, req.NamespacedName, gatewayConfig); err != nil {
		log.Error(err, "unable to fetch GatewayConfiguration")
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	log.Info("Reconciling GatewayConfiguration",
		"name", gatewayConfig.Name,
		"namespace", gatewayConfig.Namespace)

	// Apply the gateway manifest
	if err := r.applyGatewayManifest(ctx, gatewayConfig); err != nil {
		log.Error(err, "failed to apply gateway manifest")
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// applyGatewayManifest applies the Kubernetes manifest for the gateway
func (r *GatewayConfigurationReconciler) applyGatewayManifest(ctx context.Context, owner *apiv1.GatewayConfiguration) error {
	log := log.FromContext(ctx)

	manifestPath := r.Config.Gateway.ManifestPath
	log.Info("Applying gateway manifest", "path", manifestPath)

	// Create manifest applier
	applier := k8sutil.NewManifestApplier(r.Client, r.Scheme)

	// Apply manifest with the GatewayConfiguration as owner
	namespace := owner.Namespace
	if namespace == "" {
		namespace = "default"
	}

	return applier.ApplyManifestFile(ctx, manifestPath, namespace, owner)
}

// SetupWithManager sets up the controller with the Manager.
func (r *GatewayConfigurationReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&apiv1.GatewayConfiguration{}).
		Complete(r)
}
