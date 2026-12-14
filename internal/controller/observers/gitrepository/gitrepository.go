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

/*
Package gitrepository observes Crossplane Repository and RepositoryWebhook
objects created by the GitRepository domain's provider and reflects their
terminal readiness back onto the owning GitRepository CR.

Ownership split (mirrors buildrun-observer):

  - Domain + service own the reconciliation story: Resolved, Cached,
    PrerequisitesReady, GitRepositoryStarted conditions and the initial
    status.contract write.

  - This observer owns the real-world outcome story: Ready/Success and the
    external IDs that only Crossplane knows. It merges those fields into the
    existing contract written by the domain — preserving domain-written flags.

  - buildContractAndConditions is the single method that derives both the
    merged contract update and the observer-owned conditions from the
    Crossplane resource state — same role as buildContractAndConditions in
    buildrun-observer.

Teardown terminal signal:

	When a Crossplane Repository or RepositoryWebhook is fully deleted by
	Crossplane, the watch event fires with the last known object (labels still
	present). The mapper captures the owning GitRepository name + namespace
	from those labels and enqueues it. Reconcile sees IsNotFound, looks up the
	GitRepository, and if it has a deletionTimestamp annotates it with
	"observer.blanketops.dev/crossplane-deleted" to wake the finalizer path.
	The finalizer path runs Teardown() — both resources are now gone — pending
	is empty — finalizer removed. No polling loop, no TeardownFailed flood.

Condition ownership:

	Observer owns:  RepositoryReady / RepositoryFailed / WebhookReady / WebhookFailed
	Domain owns:    GitRepositoryStarted / GitRepositoryPrerequisitesReady / Resolved / Cached

REQUIRES: The GitHub provider must label Crossplane Repository and
RepositoryWebhook resources with:
  - sources.blanketops.dev/gitrepository-name:      <GitRepository CR name>
  - sources.blanketops.dev/gitrepository-namespace: <GitRepository CR namespace>
*/
package gitrepository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	sourcesv1alpha1 "github.com/blanketops/environments-api/api/sources/v1alpha1"
	"github.com/blanketops/environments/pkg/apis/gitrepository/application"
	"github.com/blanketops/environments/pkg/apis/gitrepository/domain"
	repov1alpha1 "github.com/crossplane-contrib/provider-upjet-github/apis/cluster/repo/v1alpha1"
	"github.com/go-logr/logr"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// crossplaneDeletedAnnotation is set by the observer on the owning GitRepository
// when it detects that a Crossplane resource has been fully deleted. This wakes
// the finalizer path so teardown can complete without polling.
const crossplaneDeletedAnnotation = "observer.blanketops.dev/crossplane-deleted"

// Conditions this observer owns — ready/failed pairs for each Crossplane resource.
// GitRepositoryReady/GitRepositoryStarted are intentionally absent: domain owns those.
const (
	conditionRepositoryReady  = "RepositoryReady"
	conditionRepositoryFailed = "RepositoryFailed"
	conditionWebhookReady     = "WebhookReady"
	conditionWebhookFailed    = "WebhookFailed"
)

// Reconciler observes Crossplane Repository and RepositoryWebhook resources
// and feeds their terminal readiness back to the owning GitRepository CR via
// buildContractAndConditions. Also delivers the teardown terminal signal when
// Crossplane resources are fully deleted.
type Reconciler struct {
	client.Client
	Status *application.StatusWriter
}

// Reconcile handles three cases per resource:
//  1. Resource exists and is ready/not-ready → buildContractAndConditions
//  2. Resource deleted (IsNotFound) → if owning GitRepository is deleting,
//     annotate it to wake the finalizer path (teardown terminal signal)
//  3. Neither resource found → skip
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := ctrl.LoggerFrom(ctx).WithValues("controller", "observer-sources-gitrepository", "resource", req.String())
	log.Info("reconcile start")

	// Repository (triggered via mapRepositoryToGitRepository).
	// req.Name = GitRepository name (= Repository name by convention).
	// req.Namespace = owning GitRepository namespace (encoded by mapper).
	var xrepo repov1alpha1.Repository
	if err := r.Get(ctx, client.ObjectKey{Name: req.Name}, &xrepo); err == nil {
		return r.reconcileResource(ctx, "Repository", xrepo.Labels, func() (bool, string) {
			return extractReady(xrepo)
		}, func(repo *sourcesv1alpha1.GitRepository, ready bool, message string, log logr.Logger) []string {
			return r.buildContractAndConditions(repo, "Repository", ready, message, log)
		}, log)
	} else if !apierrors.IsNotFound(err) {
		return ctrl.Result{}, err
	}

	// Repository deleted — deliver teardown terminal signal if owner is deleting.
	// req.Namespace carries the owning GitRepository namespace (set by mapper).
	if req.Namespace != "" {
		if done, err := r.signalTeardownIfDeleting(ctx, req.Namespace, req.Name, log); done || err != nil {
			return ctrl.Result{}, err
		}
	}

	// RepositoryWebhook (triggered via mapWebhookToGitRepository).
	var xwebhook repov1alpha1.RepositoryWebhook
	if err := r.Get(ctx, client.ObjectKey{Name: req.Name}, &xwebhook); err == nil {
		return r.reconcileResource(ctx, "RepositoryWebhook", xwebhook.Labels, func() (bool, string) {
			return extractWebhookReady(xwebhook)
		}, func(repo *sourcesv1alpha1.GitRepository, ready bool, message string, log logr.Logger) []string {
			return r.buildContractAndConditions(repo, "RepositoryWebhook", ready, message, log)
		}, log)
	} else if !apierrors.IsNotFound(err) {
		return ctrl.Result{}, err
	}

	// RepositoryWebhook deleted — deliver teardown terminal signal.
	if req.Namespace != "" {
		if done, err := r.signalTeardownIfDeleting(ctx, req.Namespace, req.Name, log); done || err != nil {
			return ctrl.Result{}, err
		}
	}

	log.Info("neither Repository nor RepositoryWebhook found for request, skipping")
	return ctrl.Result{}, nil
}

// signalTeardownIfDeleting annotates the owning GitRepository with
// crossplaneDeletedAnnotation when it has a deletionTimestamp, waking the
// finalizer path for a clean single-shot teardown completion.
// Returns (true, nil) if the annotation was written, (false, nil) if the
// GitRepository is not deleting or not found.
func (r *Reconciler) signalTeardownIfDeleting(ctx context.Context, namespace, name string, log logr.Logger) (bool, error) {
	var repo sourcesv1alpha1.GitRepository
	if err := r.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, &repo); err != nil {
		return false, client.IgnoreNotFound(err)
	}
	if repo.DeletionTimestamp.IsZero() {
		return false, nil
	}

	// Already annotated — nothing to do.
	if repo.Annotations[crossplaneDeletedAnnotation] != "" {
		return true, nil
	}

	log.Info("crossplane resource deleted; signalling teardown", "gitrepository", name, "namespace", namespace)

	original := repo.DeepCopy()
	if repo.Annotations == nil {
		repo.Annotations = map[string]string{}
	}
	repo.Annotations[crossplaneDeletedAnnotation] = fmt.Sprintf("%d", time.Now().UnixNano())
	return true, r.Patch(ctx, &repo, client.MergeFrom(original))
}

// reconcileResource is the shared path: resolves the owning GitRepository from
// labels, extracts readiness, calls buildContractAndConditions, persists.
func (r *Reconciler) reconcileResource(
	ctx context.Context,
	kind string,
	labels map[string]string,
	readiness func() (bool, string),
	build func(*sourcesv1alpha1.GitRepository, bool, string, logr.Logger) []string,
	log logr.Logger,
) (ctrl.Result, error) {
	repoName := labels["sources.blanketops.dev/gitrepository-name"]
	repoNamespace := labels["sources.blanketops.dev/gitrepository-namespace"]
	if repoName == "" || repoNamespace == "" {
		log.Info("resource missing gitrepository labels, skipping", "kind", kind)
		return ctrl.Result{}, nil
	}

	var repo sourcesv1alpha1.GitRepository
	if err := r.Get(ctx, client.ObjectKey{Namespace: repoNamespace, Name: repoName}, &repo); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	log = log.WithValues("gitrepository", repo.Name, "namespace", repo.Namespace, "resourceKind", kind)

	ready, message := readiness()
	log.Info("crossplane resource readiness", "ready", ready, "message", message)

	superseded := build(&repo, ready, message, log)
	return ctrl.Result{}, r.Status.Write(ctx, &repo, superseded...)
}

// buildContractAndConditions is the observer's single derivation method —
// same role as buildContractAndConditions in buildrun-observer.
//
// Merges the observer's half of GitRepositoryStatus into the existing contract
// (preserving domain-written fields like RepositoryReconciled) and sets exactly
// the conditions this observer owns for the given resourceKind.
// Returns the superseded condition types to pass to StatusWriter.Write.
func (r *Reconciler) buildContractAndConditions(
	repo *sourcesv1alpha1.GitRepository,
	resourceKind string,
	ready bool,
	message string,
	log logr.Logger,
) []string {
	now := metav1.NewTime(time.Now())

	// Read existing contract written by the domain — preserve its fields.
	var current domain.GitRepositoryStatus
	if len(repo.Status.Contract.Raw) > 0 {
		_ = json.Unmarshal(repo.Status.Contract.Raw, &current)
	}

	switch resourceKind {
	case "Repository":
		if ready {
			log.Info("crossplane repository is ready")
			current.Ready = true
			current.Success = true
			current.Message = "repository ready"
			current.Reason = "RepositoryReady"
			current.LastUpdated = &now
			current.LastFailureAt = nil
			meta.SetStatusCondition(&repo.Status.Conditions, metav1.Condition{
				Type:               conditionRepositoryReady,
				Status:             metav1.ConditionTrue,
				Reason:             "RepositoryReady",
				Message:            "Crossplane Repository is ready",
				LastTransitionTime: now,
			})
			persistContract(repo, current, log)
			return []string{conditionRepositoryFailed}
		}
		log.Info("crossplane repository not ready", "message", message)
		current.Ready = false
		current.Success = false
		current.Message = message
		current.Reason = "RepositoryNotReady"
		current.LastUpdated = &now
		current.LastFailureAt = &now
		meta.SetStatusCondition(&repo.Status.Conditions, metav1.Condition{
			Type:               conditionRepositoryFailed,
			Status:             metav1.ConditionFalse,
			Reason:             "RepositoryNotReady",
			Message:            message,
			LastTransitionTime: now,
		})
		persistContract(repo, current, log)
		return []string{conditionRepositoryReady}

	case "RepositoryWebhook":
		if ready {
			log.Info("crossplane repository webhook is ready")
			current.Message = "webhook ready"
			current.Reason = "WebhookReady"
			current.LastUpdated = &now
			current.LastFailureAt = nil
			meta.SetStatusCondition(&repo.Status.Conditions, metav1.Condition{
				Type:               conditionWebhookReady,
				Status:             metav1.ConditionTrue,
				Reason:             "WebhookReady",
				Message:            "Crossplane RepositoryWebhook is ready",
				LastTransitionTime: now,
			})
			persistContract(repo, current, log)
			return []string{conditionWebhookFailed}
		}
		log.Info("crossplane repository webhook not ready", "message", message)
		current.Ready = false
		current.Success = false
		current.Message = message
		current.Reason = "WebhookNotReady"
		current.LastUpdated = &now
		current.LastFailureAt = &now
		meta.SetStatusCondition(&repo.Status.Conditions, metav1.Condition{
			Type:               conditionWebhookFailed,
			Status:             metav1.ConditionFalse,
			Reason:             "WebhookNotReady",
			Message:            message,
			LastTransitionTime: now,
		})
		persistContract(repo, current, log)
		return []string{conditionWebhookReady}
	}

	return nil
}

// persistContract marshals the merged GitRepositoryStatus back onto the CR.
func persistContract(repo *sourcesv1alpha1.GitRepository, status domain.GitRepositoryStatus, log logr.Logger) {
	raw, err := json.Marshal(status)
	if err != nil {
		log.Error(err, "failed to marshal contract status")
		return
	}
	repo.Status.Contract = runtime.RawExtension{Raw: raw}
}

func extractReady(obj repov1alpha1.Repository) (bool, string) {
	for _, cond := range obj.Status.Conditions {
		if cond.Type == "Ready" {
			if cond.Status == "True" {
				return true, "repository ready"
			}
			if cond.Message != "" {
				return false, cond.Message
			}
			return false, string(cond.Reason)
		}
	}
	return false, "waiting for Ready condition"
}

func extractWebhookReady(obj repov1alpha1.RepositoryWebhook) (bool, string) {
	for _, cond := range obj.Status.Conditions {
		if cond.Type == "Ready" {
			if cond.Status == "True" {
				return true, "webhook ready"
			}
			if cond.Message != "" {
				return false, cond.Message
			}
			return false, string(cond.Reason)
		}
	}
	return false, "waiting for Ready condition"
}

// SetupWithManager registers the GitRepository observer.
// Both Repository and RepositoryWebhook go through label-based mappers so the
// owning GitRepository namespace is available even on delete events (the last
// known object state carries the labels before the cache is purged).
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	r.Status = application.NewStatusWriter(mgr.GetClient(), ctrl.Log.WithName("gitrepository-observer-status-writer"))
	return ctrl.NewControllerManagedBy(mgr).
		Watches(
			&repov1alpha1.Repository{},
			handler.EnqueueRequestsFromMapFunc(r.mapRepositoryToGitRepository),
		).
		Watches(
			&repov1alpha1.RepositoryWebhook{},
			handler.EnqueueRequestsFromMapFunc(r.mapWebhookToGitRepository),
		).
		Named("observer-sources-gitrepository").
		Complete(r)
}

// mapRepositoryToGitRepository maps a Repository event to a reconcile request
// that carries the owning GitRepository name AND namespace in NamespacedName.
// The namespace comes from the label on the Repository object — available even
// on delete events since controller-runtime passes the last known state.
func (r *Reconciler) mapRepositoryToGitRepository(_ context.Context, obj client.Object) []reconcile.Request {
	name := obj.GetLabels()["sources.blanketops.dev/gitrepository-name"]
	namespace := obj.GetLabels()["sources.blanketops.dev/gitrepository-namespace"]
	if name == "" || namespace == "" {
		return nil
	}
	// Encode GitRepository namespace in the request namespace field.
	// Repository is cluster-scoped so its own namespace is always "".
	// We repurpose request.Namespace to carry the GitRepository namespace
	// so signalTeardownIfDeleting can look it up on IsNotFound.
	return []reconcile.Request{
		{NamespacedName: client.ObjectKey{Namespace: namespace, Name: name}},
	}
}

// mapWebhookToGitRepository maps a RepositoryWebhook event to the owning
// GitRepository, encoding namespace the same way as mapRepositoryToGitRepository.
func (r *Reconciler) mapWebhookToGitRepository(_ context.Context, obj client.Object) []reconcile.Request {
	name := obj.GetLabels()["sources.blanketops.dev/gitrepository-name"]
	namespace := obj.GetLabels()["sources.blanketops.dev/gitrepository-namespace"]
	if name == "" || namespace == "" {
		return nil
	}
	return []reconcile.Request{
		{NamespacedName: client.ObjectKey{Namespace: namespace, Name: name}},
	}
}
