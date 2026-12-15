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
Package gitrepository implements the GitRepository resource domain.

The GitRepository domain is responsible for managing the lifecycle of
GitRepository resources. It receives commands from the Engine, resolves
resource specifications into validated contracts, delegates
processing to the application layer, and records reconciliation
outcomes through conditions and events.
*/
package gitrepository

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"

	sourcesv1alpha1 "github.com/blanketops/environments-api/api/sources/v1alpha1"
	libgitrepository "github.com/blanketops/environments/cache/gitrepository"
	"github.com/blanketops/environments/core/cache"
	"github.com/blanketops/environments/core/command"
	"github.com/blanketops/environments/core/conditions"
	"github.com/blanketops/environments/core/events"
	"github.com/blanketops/environments/pkg/apis/gitrepository/application"
	"github.com/blanketops/environments/pkg/apis/gitrepository/domain"
	gitrepoResolution "github.com/blanketops/environments/resolution/gitrepository/resolve"
	"github.com/go-logr/logr"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/blanketops/environments-controller/internal/mediators/gitrepository"
)

// GitRepositoryDomain implements the GitRepository resource domain logic.
type GitRepositoryDomain struct {
	// gitRepositoryMediator manages prerequisite interactions.
	gitRepositoryMediator *gitrepository.Mediator

	// gitRepositoryService handles business logic for gitrepository operations.
	gitRepositoryService *application.GitRepositoryService

	// status persists GitRepository conditions and contract to the CR.
	status *application.StatusWriter

	// gitRepositoryCache provides generation-scoped, field-level caching for
	// GitRepository resources. Advisory only: misses and errors fall through
	// to full computation; correctness never depends on a hit.
	gitRepositoryCache *libgitrepository.GitRepositoryCache

	// events handles logging of Kubernetes events.
	events *events.EventRecorder

	// log is the logger instance for this domain.
	log logr.Logger
}

// New returns a new GitRepositoryDomain instance configured with the necessary dependencies.
func New(gitRepositoryMediator *gitrepository.Mediator, gitRepositoryService *application.GitRepositoryService, statusWriter *application.StatusWriter, domainCache *cache.Cache, eventRecorder *events.EventRecorder, log logr.Logger) *GitRepositoryDomain {
	return &GitRepositoryDomain{
		gitRepositoryMediator: gitRepositoryMediator,
		gitRepositoryService:  gitRepositoryService,
		status:                statusWriter,
		gitRepositoryCache:    libgitrepository.NewGitRepositoryCache(domainCache),
		events:                eventRecorder,
		log:                   log,
	}
}

// GVK tells the engine which CRD this domain handles.
func (d *GitRepositoryDomain) GVK() schema.GroupVersionKind {
	return sourcesv1alpha1.GroupVersion.WithKind("GitRepository")
}

// Handle executes command.Command operations routed by the Engine.
func (d *GitRepositoryDomain) Handle(ctx context.Context, cmd command.Command) error {

	gitrepositoryCR, ok := cmd.Obj.(*sourcesv1alpha1.GitRepository)
	if !ok || gitrepositoryCR == nil {
		return fmt.Errorf("invalid object passed to GitRepositoryDomain: %T", cmd.Obj)
	}

	log := d.log.WithValues("domain", "gitrepository", "name", gitrepositoryCR.Name, "namespace", gitrepositoryCR.Namespace)
	log.Info("handling gitrepository command", "type", cmd.Type)

	nn := client.ObjectKeyFromObject(gitrepositoryCR)
	gen := gitrepositoryCR.GetGeneration()

	switch cmd.Type {
	case command.CmdCreate, command.CmdUpdate:

		// Stage 0: Resolve GitRepository contract
		log.Info("resolving gitrepository contract")
		resolved, err := gitrepoResolution.ResolveGitRepository(gitrepositoryCR)
		if err != nil {
			log.Error(err, "gitrepository resolution failed")
			d.events.FromError(gitrepositoryCR, "GitRepositoryResolveFailed", err)
			conditions.SetCondition(&gitrepositoryCR.Status.Conditions, "GitRepositoryResolved", conditions.ConditionFalse, "GitRepositoryResolveFailed", err.Error())
			return err
		}

		log.Info("gitrepository resolved successfully")
		if prev := conditions.GetCondition(gitrepositoryCR.Status.Conditions, "GitRepositoryResolved"); prev == nil || prev.Status != conditions.ConditionTrue {
			d.events.Normal(gitrepositoryCR, "GitRepositoryResolved", "GitRepository specification resolved successfully")
		}
		conditions.SetCondition(&gitrepositoryCR.Status.Conditions, "GitRepositoryResolved", conditions.ConditionTrue, "GitRepositorySpecResolved", "GitRepository specification resolved successfully")

		// Stage 1: Publish resolved contract to cache for observability and potential reuse within the same generation.
		// Cache is advisory only; failures are logged without blocking reconciliation or emitting warning events.
		if cerr := d.gitRepositoryCache.PublishResolved(ctx, nn, gen, resolved); cerr != nil {
			log.V(1).Info("resolved projection publish incomplete", "error", cerr.Error())
			conditions.SetCondition(&gitrepositoryCR.Status.Conditions, "GitRepositoryCached", conditions.ConditionFalse, "GitRepositoryCachePublishFailed", cerr.Error())
		} else {
			log.Info("gitrepository cached successfully")
			conditions.SetCondition(&gitrepositoryCR.Status.Conditions, "GitRepositoryCached", conditions.ConditionTrue, "GitRepositorySpecCached", "GitRepository specification cached successfully")
		}

		// Stage 2: Ensure prerequisites (secrets, SAs, RBAC)
		log.Info("ensuring gitrepository prerequisites")
		if err := d.gitRepositoryMediator.EnsurePrerequisites(ctx, resolved); err != nil {
			log.Error(err, "gitrepository prerequisites failed")
			d.events.FromError(gitrepositoryCR, "GitRepositoryPrerequisitesCreateFailed", err)
			conditions.SetCondition(&gitrepositoryCR.Status.Conditions, "GitRepositoryPrerequisitesReady", conditions.ConditionFalse, "GitRepositoryPrerequisitesCreateFailed", err.Error())
			return err
		}

		log.Info("gitrepository prerequisites ensured")
		if prev := conditions.GetCondition(gitrepositoryCR.Status.Conditions, "GitRepositoryPrerequisitesReady"); prev == nil || prev.Status != conditions.ConditionTrue {
			d.events.Normal(gitrepositoryCR, "GitRepositoryPrerequisitesReady", "All GitRepository prerequisites satisfied")
		}
		conditions.SetCondition(&gitrepositoryCR.Status.Conditions, "GitRepositoryPrerequisitesReady", conditions.ConditionTrue, "GitRepositoryPrerequisitesReady", "All GitRepository prerequisites satisfied")

		// Stage 3: Reconcile Crossplane Repository and RepositoryWebhook
		log.Info("reconciling gitrepository resources")
		result, err := d.gitRepositoryService.Reconcile(ctx, resolved)
		if err != nil {
			log.Error(err, "gitrepository reconciliation failed")
			d.events.FromError(gitrepositoryCR, "GitRepositoryReconcileFailed", err)
			conditions.SetCondition(&gitrepositoryCR.Status.Conditions, "GitRepositoryStarted", conditions.ConditionFalse, "GitRepositoryReconcileFailed", err.Error())
			conditions.SetCondition(&gitrepositoryCR.Status.Conditions, "Ready", conditions.ConditionFalse, "Error", err.Error())
			_ = d.status.Write(ctx, gitrepositoryCR)
			return err
		}

		log.Info("gitrepository reconciliation complete")
		if prev := conditions.GetCondition(gitrepositoryCR.Status.Conditions, "GitRepositoryStarted"); prev == nil || prev.Status != conditions.ConditionTrue {
			d.events.Normal(gitrepositoryCR, "GitRepositoryStarted", "Repository and webhook resources reconciled")
		}
		conditions.SetCondition(&gitrepositoryCR.Status.Conditions, "GitRepositoryStarted", conditions.ConditionTrue, "GitRepositoryStarted", "Repository and webhook resources reconciled")

		// Derive Ready condition from provider result.
		switch result.State {
		case domain.StateReady:
			conditions.SetCondition(&gitrepositoryCR.Status.Conditions, "Ready", conditions.ConditionTrue, "Ready", result.Reason)
		case domain.StatePending:
			conditions.SetCondition(&gitrepositoryCR.Status.Conditions, "Ready", conditions.ConditionFalse, "Pending", result.Reason)
		default:
			conditions.SetCondition(&gitrepositoryCR.Status.Conditions, "Ready", conditions.ConditionFalse, "Error", result.Reason)
		}
		// Set RepositoryReconciled on the contract — preserved by the observer.
		var contract domain.GitRepositoryStatus
		if len(gitrepositoryCR.Status.Contract.Raw) > 0 {
			_ = json.Unmarshal(gitrepositoryCR.Status.Contract.Raw, &contract)
		}
		contract.RepositoryReconciled = true
		if raw, merr := json.Marshal(contract); merr == nil {
			gitrepositoryCR.Status.Contract = runtime.RawExtension{Raw: raw}
		}

		// Single status write — all conditions set above are persisted here.
		if err := d.status.Write(ctx, gitrepositoryCR); err != nil {
			log.Error(err, "failed to persist gitrepository status")
			return err
		}
		log.Info("gitrepository domain handling complete")

	case command.CmdDelete:
		// Real teardown, gated by finalizer at the controller level.
		// Handle() must return nil ONLY if it is safe for the
		// controller to remove the finalizer and let K8s finish
		// deleting the object. Any error here keeps the finalizer
		// in place and the controller will retry on next reconcile.
		log.Info("gitrepository teardown requested")

		resolved, err := gitrepoResolution.ResolveGitRepository(gitrepositoryCR)
		if err != nil {
			log.Error(err, "resolution failed during teardown")
			conditions.SetCondition(&gitrepositoryCR.Status.Conditions, "GitRepositoryDeleted", conditions.ConditionFalse, "GitRepositoryTeardownResolveFailed", err.Error())
			return err
		}

		// Tear down the provider-managed external resources (Crossplane
		// Repository + RepositoryWebhook). These are linked to the CR by
		// label only, never ownerReference, so Kubernetes GC cannot reclaim
		// them — the provider MUST be told to delete them explicitly.
		if err := d.gitRepositoryService.Teardown(ctx, resolved); err != nil {
			log.Error(err, "provider teardown failed")
			conditions.SetCondition(&gitrepositoryCR.Status.Conditions, "GitRepositoryDeleted", conditions.ConditionFalse, "GitRepositoryTeardownFailed", err.Error())
			return err
		}

		// Tear down prerequisites the mediator created (secrets, SAs, RBAC).
		if err := d.gitRepositoryMediator.CleanupPrerequisites(ctx, resolved); err != nil {
			log.Error(err, "prerequisites cleanup failed")
			conditions.SetCondition(&gitrepositoryCR.Status.Conditions, "GitRepositoryDeleted", conditions.ConditionFalse, "GitRepositoryPrerequisitesCleanupFailed", err.Error())
			return err
		}

		// Drop the projection for this object (all generations). No-op on
		// backends without key enumeration; generation scoping + TTL
		// covers correctness there.
		if cerr := d.gitRepositoryCache.Invalidate(ctx, nn); cerr != nil {
			log.V(1).Info("projection invalidation failed", "error", cerr.Error())
		}

		log.Info("gitrepository teardown complete")
		conditions.SetCondition(&gitrepositoryCR.Status.Conditions, "GitRepositoryDeleted", conditions.ConditionTrue, "GitRepositoryCleanupComplete", "GitRepository and owned resources cleaned up successfully")
	}

	return nil
}

// Predicate hooks

// CanCreate reports whether the supplied object can be processed as a GitRepository create operation.
func (d *GitRepositoryDomain) CanCreate(obj client.Object) bool {
	_, ok := obj.(*sourcesv1alpha1.GitRepository)
	return ok
}

// CanUpdate reports whether the supplied update should trigger GitRepository reconciliation
// by comparing the specifications of the old and new objects.
func (d *GitRepositoryDomain) CanUpdate(oldObj, newObj client.Object) bool {

	oldRepo, okOld := oldObj.(*sourcesv1alpha1.GitRepository)
	newRepo, okNew := newObj.(*sourcesv1alpha1.GitRepository)

	// If either object is not a GitRepository, we cannot process the update
	if !okOld || !okNew {
		return false
	}

	// Reconcile only if spec changes
	return !reflect.DeepEqual(oldRepo.Spec, newRepo.Spec)
}

// CanDelete reports whether the supplied object can be processed as a GitRepository delete operation.
func (d *GitRepositoryDomain) CanDelete(obj client.Object) bool {
	_, ok := obj.(*sourcesv1alpha1.GitRepository)
	return ok
}
