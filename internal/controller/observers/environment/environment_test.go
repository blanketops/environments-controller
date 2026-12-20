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

// package.go reconciles the Package CR: routes create/update through the
// core CQRS engine and, on setup, wires the Package domain's mediator,

package environment

import (
	"context"
	"encoding/json"
	"regexp"
	"testing"
	"time"

	environmentsv1alpha1 "github.com/blanketops/environments-api/api/environments/v1alpha1"
	environmentapi "github.com/blanketops/environments/pkg/apis/environment/api"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/blanketops/environments-controller/internal/testsupport"
)

func TestCheckCondition(t *testing.T) {
	tests := []struct {
		name      string
		conds     []metav1.Condition
		condType  string
		wantReady bool
		wantMsg   string
	}{
		{
			name:      "true",
			conds:     []metav1.Condition{{Type: condServiceUnitReady, Status: metav1.ConditionTrue, Message: "running image x"}},
			condType:  condServiceUnitReady,
			wantReady: true, wantMsg: "running image x",
		},
		{
			name:     "false, with the reason it gives",
			conds:    []metav1.Condition{{Type: condServiceUnitReady, Status: metav1.ConditionFalse, Message: "waiting for build app to push an image"}},
			condType: condServiceUnitReady,
			wantMsg:  "waiting for build app to push an image",
		},
		{
			name:     "not true, with nothing said",
			conds:    []metav1.Condition{{Type: condPackageSucceeded, Status: metav1.ConditionUnknown}},
			condType: condPackageSucceeded,
			wantMsg:  "PackageApplied is not True",
		},
		{
			name:     "another Kind's condition is not this one",
			conds:    []metav1.Condition{{Type: "Ready", Status: metav1.ConditionTrue}},
			condType: condServiceUnitReady,
			wantMsg:  "no ServiceUnitReady condition",
		},
		{name: "no conditions", condType: condPackageSucceeded, wantMsg: "no PackageApplied condition"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ready, msg := checkCondition(tt.conds, tt.condType)
			if ready != tt.wantReady || msg != tt.wantMsg {
				t.Errorf("checkCondition = %v, %q; want %v, %q", ready, msg, tt.wantReady, tt.wantMsg)
			}
		})
	}
}

func TestCheckReady(t *testing.T) {
	if ready, _ := checkReady([]metav1.Condition{{Type: "Ready", Status: metav1.ConditionTrue}}); !ready {
		t.Error("checkReady = false for Ready=True")
	}
	if ready, msg := checkReady(nil); ready || msg != "no Ready condition" {
		t.Errorf("checkReady(nil) = %v, %q", ready, msg)
	}
}

// The API server rejects a status whose condition reason is not CamelCase:
// one bad reason fails the whole write, and the Environment then reports
// nothing. The reason is the Kind, never an object's name.
func TestMakeCondition_ReasonIsAcceptedByTheAPIServer(t *testing.T) {
	valid := regexp.MustCompile(`^[A-Za-z]([A-Za-z0-9_,:]*[A-Za-z0-9_])?$`)
	now := metav1.Now()

	for _, kind := range []string{"Build", "GitRepository", "Deployment", "Route", "Package", "ServiceUnit"} {
		c := makeCondition(kind+".for-kaniko-app-web.Ready", true, kind, "", now)
		if !valid.MatchString(c.Reason) {
			t.Errorf("reason %q for %s would be rejected", c.Reason, kind)
		}
		if c.Status != metav1.ConditionTrue || c.Type != kind+".for-kaniko-app-web.Ready" {
			t.Errorf("condition = %+v", c)
		}
	}
	if c := makeCondition("Build.x.Ready", false, "Build", "no image", now); c.Status != metav1.ConditionFalse || c.Message != "no image" {
		t.Errorf("condition = %+v, want False with the message", c)
	}
}

// --- Hot-loop regression tests (fix/environment-observer-hotloop) ---
//
// The observer is the sole Environment status writer and watches Environment
// CRs directly. Before the fix it rewrote status (new LastUpdated, unsorted
// components) on EVERY reconcile, and each write re-enqueued it — a
// write → event → reconcile → write loop. These tests pin the guards:
// deterministic ordering, LastUpdated preservation, and skipping the status
// patch entirely when nothing changed.

func TestStatusContractsEqual_IgnoresLastUpdated(t *testing.T) {
	t1 := metav1.NewTime(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	t2 := metav1.NewTime(time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC))

	base := environmentapi.EnvironmentStatusContract{
		Phase:      environmentapi.EnvironmentPhasePending,
		ReadyCount: 1,
		TotalCount: 2,
		Components: []environmentapi.ComponentStatus{
			{Name: "Build.a.Ready", Kind: "Build", Ready: true},
		},
	}
	withT1 := base
	withT1.LastUpdated = &t1.Time
	withT2 := base
	withT2.LastUpdated = &t2.Time

	if !statusContractsEqual(withT1, withT2) {
		t.Error("contracts differing only in LastUpdated must compare equal")
	}
	changed := withT2
	changed.ReadyCount = 2
	if statusContractsEqual(withT1, changed) {
		t.Error("contracts differing in content must not compare equal")
	}
	nilTS := base
	if !statusContractsEqual(withT1, nilTS) {
		t.Error("set vs nil LastUpdated must still compare equal")
	}
}

// newObserverReconciler builds a Reconciler backed by a fake client seeded
// with objs, mirroring the gitrepository observer test pattern.
func newObserverReconciler(t *testing.T, objs ...client.Object) (*Reconciler, client.Client) {
	t.Helper()
	c := fake.NewClientBuilder().
		WithScheme(testsupport.NewScheme()).
		WithObjects(objs...).
		WithStatusSubresource(&environmentsv1alpha1.Environment{}).
		WithStatusSubresource(&environmentsv1alpha1.Build{}).
		Build()
	return &Reconciler{Client: c}, c
}

func labeledBuild(name, ns, envName string) *environmentsv1alpha1.Build {
	return &environmentsv1alpha1.Build{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: ns,
			Labels:    map[string]string{"environments.blanketops.dev/name": envName},
		},
	}
}

func environmentCR(name, ns string) *environmentsv1alpha1.Environment {
	return &environmentsv1alpha1.Environment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: ns,
			Labels:    map[string]string{"environments.blanketops.dev/name": name},
		},
	}
}

func reconcileOnce(t *testing.T, r *Reconciler, name, ns string) {
	t.Helper()
	req := ctrl.Request{NamespacedName: client.ObjectKey{Name: name, Namespace: ns}}
	if _, err := r.Reconcile(context.Background(), req); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
}

func readStatusContractRaw(t *testing.T, c client.Client, name, ns string) []byte {
	t.Helper()
	var env environmentsv1alpha1.Environment
	if err := c.Get(context.Background(), client.ObjectKey{Name: name, Namespace: ns}, &env); err != nil {
		t.Fatalf("get environment: %v", err)
	}
	return env.Status.Contract.Raw
}

func TestReconcile_SkipsStatusPatchWhenUnchanged(t *testing.T) {
	r, c := newObserverReconciler(t,
		environmentCR("app", "test"),
		labeledBuild("b1", "test", "app"),
	)

	reconcileOnce(t, r, "app", "test")
	first := readStatusContractRaw(t, c, "app", "test")
	if len(first) == 0 {
		t.Fatal("first reconcile must write status.contract")
	}

	// The guard: a second reconcile over unchanged cluster state must leave
	// status.contract byte-identical — LastUpdated preserved, no rewrite.
	reconcileOnce(t, r, "app", "test")
	second := readStatusContractRaw(t, c, "app", "test")

	if string(first) != string(second) {
		t.Errorf("status.contract changed between identical reconciles\nfirst:  %s\nsecond: %s", first, second)
	}

	var contract environmentapi.EnvironmentStatusContract
	if err := json.Unmarshal(second, &contract); err != nil {
		t.Fatalf("unmarshal status contract: %v", err)
	}
	if contract.LastUpdated == nil {
		t.Error("LastUpdated must be set after the first write")
	}
	if contract.TotalCount != 1 || contract.ReadyCount != 0 {
		t.Errorf("counts = %d/%d, want 0/1 (build has no BuildSuccess)", contract.ReadyCount, contract.TotalCount)
	}
}

func TestReconcile_UpdatesWhenChildReadinessChanges(t *testing.T) {
	r, c := newObserverReconciler(t,
		environmentCR("app", "test"),
		labeledBuild("b1", "test", "app"),
	)

	reconcileOnce(t, r, "app", "test")
	first := readStatusContractRaw(t, c, "app", "test")

	// Flip the child to ready (BuildSuccess=True, the buildrun observer's
	// terminal signal) and reconcile again — the status MUST change.
	var build environmentsv1alpha1.Build
	if err := c.Get(context.Background(), client.ObjectKey{Name: "b1", Namespace: "test"}, &build); err != nil {
		t.Fatalf("get build: %v", err)
	}
	build.Status.Conditions = append(build.Status.Conditions, metav1.Condition{
		Type:               "BuildSuccess",
		Status:             metav1.ConditionTrue,
		Reason:             "Succeeded",
		LastTransitionTime: metav1.Now(),
	})
	if err := c.Status().Update(context.Background(), &build); err != nil {
		t.Fatalf("update build status: %v", err)
	}

	reconcileOnce(t, r, "app", "test")
	second := readStatusContractRaw(t, c, "app", "test")

	if string(first) == string(second) {
		t.Error("status.contract must change when a child becomes ready")
	}
	var contract environmentapi.EnvironmentStatusContract
	if err := json.Unmarshal(second, &contract); err != nil {
		t.Fatalf("unmarshal status contract: %v", err)
	}
	if contract.ReadyCount != 1 || contract.Phase != environmentapi.EnvironmentPhaseReady {
		t.Errorf("phase = %s ready %d/%d, want READY 1/1", contract.Phase, contract.ReadyCount, contract.TotalCount)
	}
}

func TestReconcile_ComponentsAreSortedByName(t *testing.T) {
	r, c := newObserverReconciler(t,
		environmentCR("app", "test"),
		labeledBuild("zeta", "test", "app"),
		labeledBuild("alpha", "test", "app"),
	)

	reconcileOnce(t, r, "app", "test")
	raw := readStatusContractRaw(t, c, "app", "test")

	var contract environmentapi.EnvironmentStatusContract
	if err := json.Unmarshal(raw, &contract); err != nil {
		t.Fatalf("unmarshal status contract: %v", err)
	}
	if len(contract.Components) != 2 {
		t.Fatalf("components = %d, want 2", len(contract.Components))
	}
	if contract.Components[0].Name != "Build.alpha.Ready" || contract.Components[1].Name != "Build.zeta.Ready" {
		t.Errorf("components not sorted by name: %v", []string{contract.Components[0].Name, contract.Components[1].Name})
	}

	// Ordering must be stable across reconciles (cache order is not).
	reconcileOnce(t, r, "app", "test")
	if again := readStatusContractRaw(t, c, "app", "test"); string(again) != string(raw) {
		t.Errorf("component order changed between reconciles\nfirst:  %s\nsecond: %s", raw, again)
	}
}
