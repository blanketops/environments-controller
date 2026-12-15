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

package environments

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// changedConditions returns the conditions in after that are new or differ
// from the same type in before — the ones set during this reconcile pass.
func changedConditions(before, after []metav1.Condition) []metav1.Condition {
	seen := make(map[string]metav1.Condition, len(before))
	for _, c := range before {
		seen[c.Type] = c
	}
	var changed []metav1.Condition
	for _, c := range after {
		if prev, ok := seen[c.Type]; ok && prev == c {
			continue
		}
		changed = append(changed, c)
	}
	return changed
}
