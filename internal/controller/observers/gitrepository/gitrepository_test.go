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

package gitrepository

import (
	"context"
	"encoding/json"
	"testing"

	sourcesv1alpha1 "github.com/blanketops/environments-api/api/sources/v1alpha1"
	"github.com/blanketops/environments/pkg/apis/gitrepository/application"
	"github.com/blanketops/environments/pkg/apis/gitrepository/domain"
	repov1alpha1 "github.com/crossplane-contrib/provider-upjet-github/apis/cluster/repo/v1alpha1"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/blanketops/environments-controller/internal/testsupport"
)

// --- helpers ---

func newScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	s := testsupport.NewScheme()
	if err := repov1alpha1.SchemeBuilder.AddToScheme(s); err != nil {
		t.Fatalf("add repov1alpha1 to scheme: %v", err)
	}
	return s
}

func gitRepositoryCR(name, ns string, contract *domain.GitRepositoryStatus) *sourcesv1alpha1.GitRepository {
	cr := &sourcesv1alpha1.GitRepository{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns},
	}
	if contract != nil {
		raw, _ := json.Marshal(contract)
		cr.Status.Contract = runtime.RawExtension{Raw: raw}
	}
	return cr
}

func xpCondition(ready bool, message string) xpv2.Condition {
	status := corev1.ConditionTrue
	if !ready {
		status = corev1.ConditionFalse
	}
	return xpv2.Condition{
		Type:    xpv2.TypeReady,
		Status:  status,
		Reason:  xpv2.ReasonAvailable,
		Message: message,
	}
}

func crossplaneRepo(name string, ready bool, message string, gitrepoName, gitrepoNS string) *repov1alpha1.Repository {
	r := &repov1alpha1.Repository{
		ObjectMeta: metav1.ObjectMeta{
			Name: name,
			Labels: map[string]string{
				"sources.blanketops.dev/gitrepository-name":      gitrepoName,
				"sources.blanketops.dev/gitrepository-namespace": gitrepoNS,
			},
		},
	}
	r.SetConditions(xpCondition(ready, message))
	return r
}

func crossplaneWebhook(name string, ready bool, message string, gitrepoName, gitrepoNS string) *repov1alpha1.RepositoryWebhook {
	w := &repov1alpha1.RepositoryWebhook{
		ObjectMeta: metav1.ObjectMeta{
			Name: name,
			Labels: map[string]string{
				"sources.blanketops.dev/gitrepository-name":      gitrepoName,
				"sources.blanketops.dev/gitrepository-namespace": gitrepoNS,
			},
		},
	}
	w.SetConditions(xpCondition(ready, message))
	return w
}

func newReconciler(t *testing.T, objs ...client.Object) (*Reconciler, client.Client) {
	t.Helper()
	s := newScheme(t)
	c := fake.NewClientBuilder().
		WithScheme(s).
		WithObjects(objs...).
		WithStatusSubresource(&sourcesv1alpha1.GitRepository{}).
		Build()
	sw := application.NewStatusWriter(c, logr.Discard())
	return &Reconciler{Client: c, Status: sw}, c
}

func readContract(t *testing.T, c client.Client, name, ns string) domain.GitRepositoryStatus {
	t.Helper()
	var cr sourcesv1alpha1.GitRepository
	if err := c.Get(context.Background(), client.ObjectKey{Name: name, Namespace: ns}, &cr); err != nil {
		t.Fatalf("get gitrepository: %v", err)
	}
	var s domain.GitRepositoryStatus
	if len(cr.Status.Contract.Raw) > 0 {
		if err := json.Unmarshal(cr.Status.Contract.Raw, &s); err != nil {
			t.Fatalf("unmarshal contract: %v", err)
		}
	}
	return s
}

func readConditions(t *testing.T, c client.Client, name, ns string) []metav1.Condition {
	t.Helper()
	var cr sourcesv1alpha1.GitRepository
	if err := c.Get(context.Background(), client.ObjectKey{Name: name, Namespace: ns}, &cr); err != nil {
		t.Fatalf("get gitrepository: %v", err)
	}
	return cr.Status.Conditions
}

// --- unit tests: buildContractAndConditions ---

func TestBuildContractAndConditions_RepositoryReady(t *testing.T) {
	// Domain already wrote RepositoryReconciled=true — must survive.
	domainContract := &domain.GitRepositoryStatus{RepositoryReconciled: true, Message: "dispatched"}
	repo := gitRepositoryCR("for-kaniko-app", "blanketops-environments", domainContract)
	r := &Reconciler{}

	superseded := r.buildContractAndConditions(repo, "Repository", true, "repository ready", logr.Discard())

	var got domain.GitRepositoryStatus
	_ = json.Unmarshal(repo.Status.Contract.Raw, &got)

	if !got.Ready {
		t.Error("contract.Ready = false, want true")
	}
	if !got.Success {
		t.Error("contract.Success = false, want true")
	}
	if !got.RepositoryReconciled {
		t.Error("contract.RepositoryReconciled lost — domain field must be preserved")
	}
	if got.LastFailureAt != nil {
		t.Error("contract.LastFailureAt must be nil on success")
	}

	cond := apimeta.FindStatusCondition(repo.Status.Conditions, conditionRepositoryReady)
	if cond == nil || cond.Status != metav1.ConditionTrue {
		t.Errorf("RepositoryReady = %+v, want True", cond)
	}
	if bad := apimeta.FindStatusCondition(repo.Status.Conditions, "GitRepositoryReady"); bad != nil {
		t.Errorf("observer must NOT set GitRepositoryReady, got %+v", bad)
	}
	if len(superseded) != 1 || superseded[0] != conditionRepositoryFailed {
		t.Errorf("superseded = %v, want [%s]", superseded, conditionRepositoryFailed)
	}
}

func TestBuildContractAndConditions_RepositoryNotReady(t *testing.T) {
	domainContract := &domain.GitRepositoryStatus{RepositoryReconciled: true}
	repo := gitRepositoryCR("for-kaniko-app", "blanketops-environments", domainContract)
	r := &Reconciler{}

	superseded := r.buildContractAndConditions(repo, "Repository", false, "reconcile error", logr.Discard())

	var got domain.GitRepositoryStatus
	_ = json.Unmarshal(repo.Status.Contract.Raw, &got)

	if got.Ready {
		t.Error("contract.Ready = true, want false")
	}
	if got.Success {
		t.Error("contract.Success = true, want false")
	}
	if got.LastFailureAt == nil {
		t.Error("contract.LastFailureAt nil, want populated")
	}

	cond := apimeta.FindStatusCondition(repo.Status.Conditions, conditionRepositoryFailed)
	if cond == nil || cond.Status != metav1.ConditionFalse {
		t.Errorf("RepositoryFailed = %+v, want False", cond)
	}
	if len(superseded) != 1 || superseded[0] != conditionRepositoryReady {
		t.Errorf("superseded = %v, want [%s]", superseded, conditionRepositoryReady)
	}
}

func TestBuildContractAndConditions_WebhookReady_PreservesRepositoryReady(t *testing.T) {
	// Repository observer already set Ready=true — WebhookReady must not regress it.
	domainContract := &domain.GitRepositoryStatus{Ready: true, Success: true, RepositoryReconciled: true}
	repo := gitRepositoryCR("for-kaniko-app", "blanketops-environments", domainContract)
	r := &Reconciler{}

	superseded := r.buildContractAndConditions(repo, "RepositoryWebhook", true, "webhook ready", logr.Discard())

	var got domain.GitRepositoryStatus
	_ = json.Unmarshal(repo.Status.Contract.Raw, &got)

	if !got.Ready {
		t.Error("contract.Ready = false after WebhookReady — Repository-set value must be preserved")
	}
	if !got.Success {
		t.Error("contract.Success = false after WebhookReady — must be preserved")
	}

	cond := apimeta.FindStatusCondition(repo.Status.Conditions, conditionWebhookReady)
	if cond == nil || cond.Status != metav1.ConditionTrue {
		t.Errorf("WebhookReady = %+v, want True", cond)
	}
	if len(superseded) != 1 || superseded[0] != conditionWebhookFailed {
		t.Errorf("superseded = %v, want [%s]", superseded, conditionWebhookFailed)
	}
}

func TestBuildContractAndConditions_WebhookNotReady(t *testing.T) {
	domainContract := &domain.GitRepositoryStatus{Ready: true, Success: true}
	repo := gitRepositoryCR("for-kaniko-app", "blanketops-environments", domainContract)
	r := &Reconciler{}

	superseded := r.buildContractAndConditions(repo, "RepositoryWebhook", false, "webhook error", logr.Discard())

	var got domain.GitRepositoryStatus
	_ = json.Unmarshal(repo.Status.Contract.Raw, &got)

	if got.Ready {
		t.Error("contract.Ready = true, want false when webhook not ready")
	}
	if got.LastFailureAt == nil {
		t.Error("contract.LastFailureAt nil, want populated")
	}

	cond := apimeta.FindStatusCondition(repo.Status.Conditions, conditionWebhookFailed)
	if cond == nil || cond.Status != metav1.ConditionFalse {
		t.Errorf("WebhookFailed = %+v, want False", cond)
	}
	if len(superseded) != 1 || superseded[0] != conditionWebhookReady {
		t.Errorf("superseded = %v, want [%s]", superseded, conditionWebhookReady)
	}
}

// --- integration tests: Reconcile writes to cluster ---

func TestReconcile_RepositoryReady_WritesToCluster(t *testing.T) {
	const (
		repoName = "for-kaniko-app"
		repoNS   = "blanketops-environments"
		xName    = "for-kaniko-app-repo"
	)
	gitrepo := gitRepositoryCR(repoName, repoNS, &domain.GitRepositoryStatus{RepositoryReconciled: true})
	xrepo := crossplaneRepo(xName, true, "", repoName, repoNS)

	rec, c := newReconciler(t, gitrepo, xrepo)

	if _, err := rec.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKey{Name: xName}}); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}

	contract := readContract(t, c, repoName, repoNS)
	if !contract.Ready {
		t.Error("stored contract.Ready = false, want true")
	}
	if !contract.RepositoryReconciled {
		t.Error("stored contract.RepositoryReconciled lost — domain field must survive observer write")
	}

	conds := readConditions(t, c, repoName, repoNS)
	if cond := apimeta.FindStatusCondition(conds, conditionRepositoryReady); cond == nil || cond.Status != metav1.ConditionTrue {
		t.Errorf("stored RepositoryReady = %+v, want True", cond)
	}
	if bad := apimeta.FindStatusCondition(conds, conditionRepositoryFailed); bad != nil {
		t.Errorf("RepositoryFailed must be superseded, found %+v", bad)
	}
}

func TestReconcile_RepositoryNotReady_WritesToCluster(t *testing.T) {
	const (
		repoName = "for-kaniko-app"
		repoNS   = "blanketops-environments"
		xName    = "for-kaniko-app-repo"
	)
	gitrepo := gitRepositoryCR(repoName, repoNS, nil)
	xrepo := crossplaneRepo(xName, false, "creating repository", repoName, repoNS)

	rec, c := newReconciler(t, gitrepo, xrepo)

	if _, err := rec.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKey{Name: xName}}); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}

	contract := readContract(t, c, repoName, repoNS)
	if contract.Ready {
		t.Error("stored contract.Ready = true, want false")
	}

	conds := readConditions(t, c, repoName, repoNS)
	if cond := apimeta.FindStatusCondition(conds, conditionRepositoryFailed); cond == nil || cond.Status != metav1.ConditionFalse {
		t.Errorf("stored RepositoryFailed = %+v, want False", cond)
	}
}

func TestReconcile_WebhookReady_PreservesRepositoryContract(t *testing.T) {
	const (
		repoName = "for-kaniko-app"
		repoNS   = "blanketops-environments"
		xName    = "for-kaniko-app-webhook"
	)
	// Repository observer already ran — Ready=true in contract.
	gitrepo := gitRepositoryCR(repoName, repoNS, &domain.GitRepositoryStatus{
		Ready: true, Success: true, RepositoryReconciled: true,
	})
	xwebhook := crossplaneWebhook(xName, true, "", repoName, repoNS)

	rec, c := newReconciler(t, gitrepo, xwebhook)

	if _, err := rec.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKey{Name: xName}}); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}

	contract := readContract(t, c, repoName, repoNS)
	if !contract.Ready {
		t.Error("stored contract.Ready = false — Repository-set value must survive WebhookReady")
	}

	conds := readConditions(t, c, repoName, repoNS)
	if cond := apimeta.FindStatusCondition(conds, conditionWebhookReady); cond == nil || cond.Status != metav1.ConditionTrue {
		t.Errorf("stored WebhookReady = %+v, want True", cond)
	}
	if bad := apimeta.FindStatusCondition(conds, conditionWebhookFailed); bad != nil {
		t.Errorf("WebhookFailed must be superseded, found %+v", bad)
	}
}
