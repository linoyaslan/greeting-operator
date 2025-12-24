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
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	greetingv1alpha1 "github.com/greeting-operator/api/v1alpha1"
)

// GreetingReconciler reconciles a Greeting object
type GreetingReconciler struct {
	client.Client
	Scheme   *runtime.Scheme
	Recorder record.EventRecorder
}

// +kubebuilder:rbac:groups=greeting.example.com,resources=greetings,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=greeting.example.com,resources=greetings/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=greeting.example.com,resources=greetings/finalizers,verbs=update
// +kubebuilder:rbac:groups=core,resources=configmaps,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,resources=events,verbs=create;patch

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
//
// The Reconcile function manages the lifecycle of ConfigMaps for Greeting resources:
// 1. Fetches the Greeting CR
// 2. Creates or updates the ConfigMap with the formatted greeting message
// 3. Sets owner references for automatic cleanup
// 4. Updates the Greeting status with ConfigMap name, timestamp, and ready state
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.21.0/pkg/reconcile
func (r *GreetingReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
	logger.Info("Reconciling Greeting", "greetingName", req.Name, "namespace", req.Namespace)

	// 1. Fetch the Greeting CR
	var greeting greetingv1alpha1.Greeting
	if err := r.Get(ctx, req.NamespacedName, &greeting); err != nil {
		if errors.IsNotFound(err) {
			// Greeting was deleted, nothing to do (ConfigMap will be cleaned up via owner reference)
			logger.Info("Greeting not found, likely deleted", "name", req.Name)
			return ctrl.Result{}, nil
		}
		logger.Error(err, "Failed to get Greeting", "name", req.Name, "namespace", req.Namespace)
		return ctrl.Result{}, err
	}

	// 2. Determine the ConfigMap name
	configMapName := generateConfigMapName(greeting.Name)

	// Track whether ConfigMap was created or updated (for status update decision)
	configMapChanged := false

	// 3. Get or create the ConfigMap
	configMap := &corev1.ConfigMap{}
	err := r.Get(ctx, client.ObjectKey{Name: configMapName, Namespace: greeting.Namespace}, configMap)
	if err != nil {
		if errors.IsNotFound(err) {
			// ConfigMap doesn't exist, create it
			logger.Info("ConfigMap not found, creating", "configMapName", configMapName, "namespace", greeting.Namespace)
			if err := r.createConfigMap(ctx, &greeting, configMapName); err != nil {
				logger.Error(err, "Failed to create ConfigMap", "configMapName", configMapName, "namespace", greeting.Namespace)
				return r.updateStatusWithError(ctx, &greeting, err)
			}
			configMapChanged = true
		} else {
			logger.Error(err, "Failed to get ConfigMap", "configMapName", configMapName, "namespace", greeting.Namespace)
			return r.updateStatusWithError(ctx, &greeting, err)
		}
	} else {
		// ConfigMap exists, check if it needs updating
		logger.V(1).Info("ConfigMap exists, checking if update needed", "configMapName", configMapName)
		updated, err := r.updateConfigMapIfNeeded(ctx, &greeting, configMap)
		if err != nil {
			logger.Error(err, "Failed to update ConfigMap", "configMapName", configMapName, "namespace", greeting.Namespace)
			return r.updateStatusWithError(ctx, &greeting, err)
		}
		configMapChanged = updated
	}

	// 4. Update status only if ConfigMap was created or updated
	if configMapChanged {
		return r.updateStatus(ctx, &greeting, configMapName)
	}

	// ConfigMap unchanged, skip status update (idempotency)
	logger.V(1).Info("ConfigMap unchanged, skipping status update", "greetingName", greeting.Name)
	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
// It configures the controller to watch Greeting CRs and owned ConfigMaps for self-healing.
func (r *GreetingReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&greetingv1alpha1.Greeting{}).
		Owns(&corev1.ConfigMap{}).
		Named("greeting").
		Complete(r)
}

// generateConfigMapName returns the name of the ConfigMap for a given Greeting name.
// Format: "{greeting-name}-configmap"
func generateConfigMapName(greetingName string) string {
	return fmt.Sprintf("%s-configmap", greetingName)
}

// formatGreeting creates the greeting message from spec fields.
// Format: "{message}, {recipientName}!"
func formatGreeting(greeting *greetingv1alpha1.Greeting) string {
	message := greeting.Spec.Message
	if message == "" {
		message = "Hello" // Default value
	}
	return fmt.Sprintf("%s, %s!", message, greeting.Spec.RecipientName)
}

// formatGreeting is the method version that calls the package-level function.
// Kept for backwards compatibility with existing code.
func (r *GreetingReconciler) formatGreeting(greeting *greetingv1alpha1.Greeting) string {
	return formatGreeting(greeting)
}

// createConfigMap creates a new ConfigMap for the Greeting CR.
// It sets the owner reference to enable automatic cleanup when the Greeting is deleted.
func (r *GreetingReconciler) createConfigMap(ctx context.Context, greeting *greetingv1alpha1.Greeting, configMapName string) error {
	logger := log.FromContext(ctx)

	greetingMessage := r.formatGreeting(greeting)
	logger.V(1).Info("Formatted greeting", "greetingText", greetingMessage)
	configMap := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      configMapName,
			Namespace: greeting.Namespace,
			Labels: map[string]string{
				"app.kubernetes.io/managed-by":       "greeting-operator",
				"greeting.example.com/greeting-name": greeting.Name,
			},
		},
		Data: map[string]string{
			"greeting": greetingMessage,
		},
	}

	// Set owner reference for automatic cleanup
	if err := controllerutil.SetControllerReference(greeting, configMap, r.Scheme); err != nil {
		logger.Error(err, "Failed to set owner reference on ConfigMap")
		return err
	}

	if err := r.Create(ctx, configMap); err != nil {
		if errors.IsAlreadyExists(err) {
			// Race condition: ConfigMap was created between check and create
			logger.V(1).Info("ConfigMap already exists (race condition)", "configMapName", configMapName)
			return nil // Will be reconciled on next trigger
		}
		logger.Error(err, "Failed to create ConfigMap", "configMapName", configMapName)
		return err
	}

	logger.Info("Created ConfigMap", "configMapName", configMapName, "namespace", greeting.Namespace, "greeting", greetingMessage)

	// Emit Kubernetes event
	if r.Recorder != nil {
		r.Recorder.Event(greeting, corev1.EventTypeNormal, "ConfigMapCreated",
			fmt.Sprintf("Created ConfigMap %s", configMapName))
	}

	return nil
}

// updateConfigMapIfNeeded updates the ConfigMap if the greeting message has changed.
// This ensures the ConfigMap stays in sync with the Greeting spec.
// Returns true if the ConfigMap was updated, false if it was already in desired state.
func (r *GreetingReconciler) updateConfigMapIfNeeded(ctx context.Context, greeting *greetingv1alpha1.Greeting, configMap *corev1.ConfigMap) (bool, error) {
	logger := log.FromContext(ctx)

	expectedGreeting := r.formatGreeting(greeting)
	currentGreeting, exists := configMap.Data["greeting"]

	// Debug logging for comparison
	logger.V(1).Info("Comparing ConfigMap content", "current", currentGreeting, "desired", expectedGreeting)

	if !exists || currentGreeting != expectedGreeting {
		logger.Info("ConfigMap needs update", "configMapName", configMap.Name, "current", currentGreeting, "expected", expectedGreeting)
		configMap.Data = map[string]string{
			"greeting": expectedGreeting,
		}

		if err := r.Update(ctx, configMap); err != nil {
			logger.Error(err, "Failed to update ConfigMap", "configMapName", configMap.Name)
			return false, err
		}
		logger.Info("Updated ConfigMap", "configMapName", configMap.Name, "namespace", configMap.Namespace, "greeting", expectedGreeting)

		// Emit Kubernetes event
		if r.Recorder != nil {
			r.Recorder.Event(greeting, corev1.EventTypeNormal, "ConfigMapUpdated",
				fmt.Sprintf("Updated ConfigMap %s", configMap.Name))
		}
		return true, nil
	}

	logger.V(1).Info("ConfigMap already matches desired state", "configMapName", configMap.Name)
	return false, nil
}

// updateStatus updates the Greeting status after successful reconciliation.
func (r *GreetingReconciler) updateStatus(ctx context.Context, greeting *greetingv1alpha1.Greeting, configMapName string) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	greeting.Status.ConfigMapName = configMapName
	greeting.Status.LastUpdated = metav1.Now()
	greeting.Status.Ready = true

	if err := r.Status().Update(ctx, greeting); err != nil {
		if errors.IsConflict(err) {
			logger.V(1).Info("Status update conflict, will retry", "greetingName", greeting.Name)
		} else {
			logger.Error(err, "Failed to update Greeting status", "greetingName", greeting.Name)
		}
		return ctrl.Result{}, err
	}

	logger.Info("Updated Greeting status", "greetingName", greeting.Name, "configMapName", configMapName, "ready", true)
	return ctrl.Result{}, nil
}

// updateStatusWithError updates the Greeting status to reflect an error state.
func (r *GreetingReconciler) updateStatusWithError(ctx context.Context, greeting *greetingv1alpha1.Greeting, reconcileErr error) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	greeting.Status.Ready = false
	greeting.Status.LastUpdated = metav1.Now()

	if err := r.Status().Update(ctx, greeting); err != nil {
		logger.Error(err, "Failed to update Greeting status with error")
		// Return both errors
		return ctrl.Result{}, fmt.Errorf("reconcile error: %v, status update error: %v", reconcileErr, err)
	}

	logger.Info("Updated Greeting status with error state", "ready", false)
	return ctrl.Result{}, reconcileErr
}
