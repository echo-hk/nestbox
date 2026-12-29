/*
Copyright 2026 The Nestbox Authors.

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
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	nestboxv1alpha1 "github.com/echo-hk/nestbox/api/v1alpha1"
)

// SandboxReconciler reconciles a Sandbox object
type SandboxReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=nestbox.echo-hk.github.io,resources=sandboxes,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=nestbox.echo-hk.github.io,resources=sandboxes/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=nestbox.echo-hk.github.io,resources=sandboxes/finalizers,verbs=update

// Reconcile keeps one Pod per Sandbox, reports its state and deletes the Sandbox when its lease
// ends. It can run at any time and any number of times, so it must be idempotent.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.25.3/pkg/reconcile
func (r *SandboxReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	_ = logf.FromContext(ctx)

	// TODO: implement the steps below, see section 3 of docs/modules.md.
	//   1. Get the Sandbox. Stop if it is gone or being deleted.
	//   2. Delete it if the lease is over. Use preconditions: the cache may miss a renewal.
	//   3. Find the Pod with the same name. Create it only if there has never been one.
	//   4. Compute the phase from facts, not from the previous phase. Update status if it changed.
	//   5. Requeue at the next deadline: end of the lease or startup timeout.

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
// TODO: also watch the Pods owned by a Sandbox, and add the RBAC marker for pods above.
func (r *SandboxReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&nestboxv1alpha1.Sandbox{}).
		Named("sandbox").
		Complete(r)
}
