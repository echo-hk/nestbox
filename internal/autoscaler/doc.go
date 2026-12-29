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

// Package autoscaler decides how many idle sandboxes a SandboxPool should keep.
//
// It only changes spec.replicas of the pool. Creating and deleting sandboxes stays the job
// of the SandboxPool controller. The policies should be pure functions, so that an offline
// simulator can replay traffic against them. See section 9 of docs/modules.md.
package autoscaler
