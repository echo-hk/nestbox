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

// SandboxPoolReconciler reconciles a SandboxPool object
type SandboxPoolReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=nestbox.echo-hk.github.io,resources=sandboxpools,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=nestbox.echo-hk.github.io,resources=sandboxpools/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=nestbox.echo-hk.github.io,resources=sandboxpools/finalizers,verbs=update

// Reconcile keeps the number of unclaimed sandboxes equal to spec.replicas.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.25.3/pkg/reconcile
func (r *SandboxPoolReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	_ = logf.FromContext(ctx)

	// TODO: implement the steps below, see section 4 of docs/modules.md.
	//   1. List the unclaimed sandboxes of this pool that are not being deleted.
	//   2. Delete the failed ones.
	//   3. Create or delete sandboxes to close the gap to spec.replicas.
	//      Creating: the cache lags behind, so remember what was just created.
	//      Deleting: use preconditions, a sandbox may have been claimed a moment ago.
	//   4. Update status.

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
// TODO: also watch the Sandboxes owned by a SandboxPool.
func (r *SandboxPoolReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&nestboxv1alpha1.SandboxPool{}).
		Named("sandboxpool").
		Complete(r)
}
