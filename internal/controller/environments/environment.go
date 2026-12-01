/*
Copyright 2026 The BlanketOps Authors.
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

// environment.go reconciles the Environment CR — the root of the
// delivery chain — routing every change through the core CQRS engine
// and, on setup, registering the Environment domain.
//
// The domain is intentionally minimal at this stage (see the comment in
// SetupWithManager): no finalizer yet, since there's nothing external to
// tear down until secret-store connection testing and the ref-patcher
// observer land.
package environments

import (
	"context"
	"time"

	environmentv1alpha1 "github.com/blanketops/environments-api/api/environments/v1alpha1"
	coreCommand "github.com/blanketops/environments/core/command"
	"github.com/blanketops/environments/core/predicates"
	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	"k8s.io/client-go/util/retry"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	environmentdomain "github.com/blanketops/environments-controller/internal/domains/environment"
	runtimeinfra "github.com/blanketops/environments-controller/internal/runtime"
)

// EnvironmentFinalizer gates Environment deletion on top-down teardown: the
// domain's CmdDelete cascades deletion to every composed child CR (Build,
// ServiceUnit, GitRepository, Deployment, Package, GitHubEvent) and only
// completes once they are gone, then tears down the secret store. The
// finalizer is removed only after that teardown returns nil.
const EnvironmentFinalizer = "environments.blanketops.dev/environment-finalizer"

// EnvironmentReconciler reconciles an Environment object.
type EnvironmentReconciler struct {
	client.Client
	Scheme   *runtime.Scheme
	Log      logr.Logger
	Runtime  *runtimeinfra.Runtime
	Recorder events.EventRecorder
}

// +kubebuilder:rbac:groups=environments.blanketops.dev,resources=environments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=environments.blanketops.dev,resources=environments/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=environments.blanketops.dev,resources=environments/finalizers,verbs=update
// +kubebuilder:rbac:groups=external-secrets.io,resources=clustersecretstores,verbs=get;list;watch
// +kubebuilder:rbac:groups=external-secrets.io,resources=externalsecrets,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=events,verbs=create;patch

// Reconcile fetches the Environment, routes it through the core CQRS
// engine, and persists the resulting status with conflict retry.
func (r *EnvironmentReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := ctrl.LoggerFrom(ctx).WithValues(
		"controller", "environment",
		"namespace", req.Namespace,
		"name", req.Name,
	)
	ctx = logr.NewContext(ctx, log)
	log.Info("reconcile start")

	// ── Fetch ─────────────────────────────────────────────────────────────────
	var environment environmentv1alpha1.Environment
	if err := r.Get(ctx, req.NamespacedName, &environment); err != nil {
		if client.IgnoreNotFound(err) == nil {
			log.Info("reconcile exit: environment not found (deleted)")
			return ctrl.Result{}, nil
		}
		log.Error(err, "failed to fetch environment")
		return ctrl.Result{}, err
	}

	log.Info("environment fetched",
		"generation", environment.Generation,
		"resourceVersion", environment.ResourceVersion,
	)

	// ── Deletion: route CmdDelete, then release finalizer ─────────────────────
	// The domain's CmdDelete cascades deletion to the composed child CRs and
	// tears down the secret store; it returns an error (finalizer retained,
	// retry) until every child is gone, so this reconcile may run several
	// times before the finalizer is removed.
	if !environment.DeletionTimestamp.IsZero() {
		if !controllerutil.ContainsFinalizer(&environment, EnvironmentFinalizer) {
			log.Info("reconcile exit: deleting without finalizer")
			return ctrl.Result{}, nil
		}
		log.Info("environment deletion requested; routing cascade teardown")
		delCmd := coreCommand.Command{
			GVK:  environmentv1alpha1.GroupVersion.WithKind("Environment"),
			Type: coreCommand.CmdDelete,
			Obj:  &environment,
		}
		if err := r.Runtime.Engine.Execute(ctx, delCmd); err != nil {
			// Teardown incomplete (children still terminating, or a failure) —
			// keep the finalizer and retry on the next reconcile.
			log.Info("environment teardown incomplete; finalizer retained", "reason", err.Error())
			r.Recorder.Eventf(&environment, nil, corev1.EventTypeWarning, "TeardownInProgress", "Execute", "%v", err)
			return ctrl.Result{}, err
		}
		log.Info("environment teardown complete; removing finalizer")
		if err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
			var latest environmentv1alpha1.Environment
			if err := r.Get(ctx, req.NamespacedName, &latest); err != nil {
				return client.IgnoreNotFound(err)
			}
			if !controllerutil.ContainsFinalizer(&latest, EnvironmentFinalizer) {
				return nil
			}
			controllerutil.RemoveFinalizer(&latest, EnvironmentFinalizer)
			return r.Update(ctx, &latest)
		}); err != nil {
			log.Error(err, "failed to remove finalizer")
			return ctrl.Result{}, err
		}
		log.Info("reconcile done: environment released for deletion")
		return ctrl.Result{}, nil
	}

	// ── Live object: ensure finalizer before any domain work ──────────────────
	// Adding the finalizer is a metadata-only change the spec-diff predicate
	// suppresses, so requeue explicitly rather than rely on the watch.
	if !controllerutil.ContainsFinalizer(&environment, EnvironmentFinalizer) {
		log.Info("adding finalizer")
		if err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
			var latest environmentv1alpha1.Environment
			if err := r.Get(ctx, req.NamespacedName, &latest); err != nil {
				return err
			}
			if controllerutil.ContainsFinalizer(&latest, EnvironmentFinalizer) {
				return nil
			}
			controllerutil.AddFinalizer(&latest, EnvironmentFinalizer)
			return r.Update(ctx, &latest)
		}); err != nil {
			log.Error(err, "failed to add finalizer")
			return ctrl.Result{}, err
		}
		return ctrl.Result{RequeueAfter: time.Second}, nil
	}

	// ── Route to engine ───────────────────────────────────────────────────────
	cmd := coreCommand.Command{
		GVK:  environmentv1alpha1.GroupVersion.WithKind("Environment"),
		Type: coreCommand.CmdUpdate,
		Obj:  &environment,
	}

	log.Info("routing environment to core engine",
		"gvk", cmd.GVK.String(),
		"command", cmd.Type,
	)

	if err := r.Runtime.Engine.Execute(ctx, cmd); err != nil {
		log.Error(err, "engine execution failed")
		r.Recorder.Eventf(&environment, nil, corev1.EventTypeWarning, "EngineFailure", "Execute", "%v", err)
		return ctrl.Result{}, err
	}

	log.Info("engine execution completed")

	// ── Persist status ────────────────────────────────────────────────────────
	if err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
		var latest environmentv1alpha1.Environment
		if err := r.Get(ctx, req.NamespacedName, &latest); err != nil {
			return err
		}
		latest.Status = environment.Status
		return r.Status().Update(ctx, &latest)
	}); err != nil {
		log.Error(err, "failed to update environment status")
		return ctrl.Result{}, err
	}

	log.Info("reconcile done")
	return ctrl.Result{}, nil
}

// SetupWithManager registers the Environment domain with the core engine
// and wires the reconciler into the controller manager, watching
// Environment CRs.
func (r *EnvironmentReconciler) SetupWithManager(mgr ctrl.Manager) error {
	// ── Logging & events ──────────────────────────────────────────────────────
	r.Log = ctrl.Log.WithName("controllers").WithName("Environment")
	r.Recorder = mgr.GetEventRecorder("environment-controller")

	// ── Runtime infrastructure ────────────────────────────────────────────────
	cache := r.Runtime.Cache
	evts := r.Runtime.Events
	registry := r.Runtime.Registry

	// ── Domain ────────────────────────────────────────────────────────────────
	// Environment domain is intentionally minimal at this stage:
	// - Resolves the environment contract
	// - Validates secretStore provider is declared
	// - Secret store connection testing deferred (next phase)
	// - Observer (ref patcher) deferred (next phase)
	environmentDomain := environmentdomain.New(
		mgr.GetClient(),
		mgr.GetScheme(),
		cache,
		evts,
		r.Log.WithName("domain.environment"),
	)
	registry.RegisterDomain(
		environmentv1alpha1.GroupVersion.WithKind("Environment"),
		environmentDomain,
	)

	// ── Controller registration ───────────────────────────────────────────────
	return ctrl.NewControllerManagedBy(mgr).
		For(&environmentv1alpha1.Environment{}).
		Named("environments").
		WithEventFilter(predicates.MeaningfulChangePredicate()).
		Complete(r)
}
