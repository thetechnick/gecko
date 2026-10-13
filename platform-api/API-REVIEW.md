# Platform API Review

Three independent analyses:

1. [HyperShift field-name divergence](#1-hypershift-field-name-divergence)
2. [Simplification opportunities](#2-simplification-opportunities)
3. [Convention and linter findings](#3-convention-and-linter-findings)

HyperShift reference: `github.com/openshift/hypershift/api@v0.0.0-20260722120136-09265ac76e59/hypershift/v1beta1`
Gecko source: `platform-api/api/private/v1/`

---

## 1. HyperShift field-name divergence

Fields that exist in both APIs but carry different names, types, or structure.

### 1.1 `Cluster.spec.platform` — project ID field

| | Gecko | HyperShift |
|---|---|---|
| Field name | `spec.platform.gcp.projectID` | `spec.platform.gcp.project` |
| JSON key | `projectID` | `project` |

Gecko uses `projectID` (camelCase with suffix); HyperShift uses `project` (bare noun). The HyperShift name is shorter and matches GCP's own terminology ("project ID" is the full phrase, `project` is the idiomatic field name).

**Recommendation:** Rename to `project` to align with HyperShift. This is a breaking change for the public API so it requires a new API version or a migration.

---

### 1.2 `Cluster.spec.platform.gcp` — network config structure

| | Gecko | HyperShift |
|---|---|---|
| VPC network field | `spec.platform.gcp.network` (`string`) | `spec.platform.gcp.networkConfig.network.name` (`GCPResourceReference`) |
| PSC subnet field | `spec.platform.gcp.subnet` (`string`) | `spec.platform.gcp.networkConfig.privateServiceConnectSubnet.name` (`GCPResourceReference`) |

Gecko inlines both values as plain strings directly under `gcp`. HyperShift groups them under a `networkConfig` sub-struct and wraps each in a `GCPResourceReference` (itself a struct with a single `name` field). The `GCPResourceReference` wrapper adds nesting without meaningful extension points; GCP resources are referenced by name, not by ID or ARN, so a bare string field is equivalent.

Gecko's flat `subnet` name is also ambiguous — it conflates the PSC subnet (cluster-level) with the node subnet (`NodePool.spec.platform.gcp.subnet`). HyperShift's `privateServiceConnectSubnet` name is more precise.

**Recommendation:** Keep the flat string design (simpler, see §2.1 below), but rename `subnet` to `privateServiceConnectSubnet` for clarity and to align with HyperShift's intent.

---

### 1.3 `Cluster.spec.platform.gcp.workloadIdentity` — service account container

| | Gecko | HyperShift |
|---|---|---|
| Container type | `WorkloadIdentitySpec` with flat `*Email` fields | `GCPWorkloadIdentityConfig` with `serviceAccountsEmails GCPServiceAccountsEmails` sub-struct |
| SA fields location | `workloadIdentity.nodePoolEmail`, `workloadIdentity.controlPlaneEmail`, … | `workloadIdentity.serviceAccountsEmails.nodePool`, `workloadIdentity.serviceAccountsEmails.controlPlane`, … |
| SA field names | `nodePoolEmail`, `controlPlaneEmail`, `cloudControllerEmail`, `storageEmail`, `imageRegistryEmail`, `networkEmail` | `nodePool`, `controlPlane`, `cloudController`, `storage`, `imageRegistry`, `network` |
| SA field type | `string` | `GCPServiceAccountEmail` (typed string alias with format validation) |

Gecko embeds all six service account emails directly in `WorkloadIdentitySpec` with an `Email` suffix on each field name. HyperShift groups them under a `serviceAccountsEmails` sub-struct and uses a typed string alias (`GCPServiceAccountEmail`) that carries validation.

The `Email` suffix in Gecko's field names is redundant — the field's nature is already clear from its type or doc-string.

Gecko also lacks the GSA email format validation that HyperShift enforces via the `GCPServiceAccountEmail` type alias.

**Recommendations:**
- Remove the `Email` suffix from SA field names: `NodePoolEmail` → `NodePool`, etc., matching HyperShift.
- Introduce a `GCPServiceAccountEmail` string alias with format validation (or inline equivalent `XValidation`) to enforce the `name@project.iam.gserviceaccount.com` format, matching HyperShift.
- Consider grouping the six SA fields under a `serviceAccountEmails` sub-struct to match HyperShift's nesting, though this is secondary to the naming and validation fixes.

---

### 1.4 `Cluster.spec.release` — image vs. version

| | Gecko | HyperShift |
|---|---|---|
| Type name | `ReleaseSpec` | `Release` |
| Field | `version string` + `channelGroup string` | `image string` (pull spec) |

Gecko exposes an abstract `version + channelGroup` to the customer; the resolution to a release image pullspec is handled internally by the version-resolution controller. HyperShift takes a release image pullspec directly. This is an intentional design difference — Gecko's model is simpler for managed-service customers. No change needed; this divergence is by design.

---

### 1.5 `Cluster.spec.dns` — optionality

| | Gecko | HyperShift |
|---|---|---|
| Field optionality | `+optional`, `*DNSSpec` | `dns DNSSpec` (non-pointer, omitempty) |
| Sub-fields | `baseDomain string` only | `baseDomain`, `baseDomainPrefix`, `publicZoneID`, `privateZoneID` |

Gecko exposes only `baseDomain`. HyperShift additionally exposes `baseDomainPrefix` (auto-subdomain), `publicZoneID`, and `privateZoneID`. These may be needed by Gecko as GCP DNS features are exercised.

**Recommendation:** Track HyperShift's `baseDomainPrefix` field for future addition. No immediate change needed for the existing fields.

---

### 1.6 `Cluster.spec.networking` — service network type

| | Gecko | HyperShift |
|---|---|---|
| `serviceNetwork` element type | `[]string` (bare CIDR strings) | `[]ServiceNetworkEntry` (struct with `cidr` field) |
| `clusterNetwork` element | `ClusterNetworkEntry{CIDR, HostPrefix}` | `ClusterNetworkEntry{cidr, hostPrefix}` — identical |
| `machineNetwork` element | `MachineNetworkEntry{CIDR}` | `MachineNetworkEntry{cidr}` — identical |
| `networkType` enum values | `OVNKubernetes`, `Other` | `OpenShiftSDN`, `Calico`, `OVNKubernetes`, `Other` |

Gecko's `serviceNetwork` uses `[]string` where HyperShift uses `[]ServiceNetworkEntry`. Both convey a CIDR, but the struct form in HyperShift allows future extension (e.g. additional metadata). For consistency within Gecko's own API, both `machineNetwork` and `clusterNetwork` already use entry structs, while `serviceNetwork` does not.

**Recommendation:** Change `serviceNetwork` to `[]ServiceNetworkEntry` (a struct with a single `cidr` field) for consistency with the other two network slices within the same type. This is a breaking change.

---

### 1.7 `NodePool.spec.platform.gcp` — disk config structure

| | Gecko | HyperShift |
|---|---|---|
| Disk fields location | `gcp.diskSizeGB`, `gcp.diskType` (inline) | `gcp.bootDisk.diskSizeGB`, `gcp.bootDisk.diskType` (sub-struct `GCPBootDisk`) |
| CMEK support | Not present | `gcp.bootDisk.encryptionKey` |
| Subnet field type | `string` | `GCPResourceName` (typed string alias) |
| `networkTags` element type | `[]string` | `[]GCPResourceName` |

Gecko inlines `diskSizeGB` and `diskType` directly in `GCPNodePoolPlatform`. HyperShift groups them under a `bootDisk` sub-struct that also accommodates `encryptionKey` (CMEK). The sub-struct provides a natural extension point.

**Recommendation:** Group `diskSizeGB` and `diskType` under a `bootDisk` sub-struct when CMEK support is added. Until then, the flat design is acceptable. Flag as a pending structural change.

---

### 1.8 `NodePool.spec` — `clusterName` vs `clusterID`

| | Gecko | HyperShift |
|---|---|---|
| Parent cluster reference field | `clusterID` | `clusterName` |

Gecko uses `clusterID` to reference the parent `Cluster` by its `metadata.name`. HyperShift uses `clusterName`. Since `metadata.name` is a name (not a numeric/opaque ID), the HyperShift naming is more precise. This is a breaking public-API change.

**Recommendation:** Rename `clusterID` to `clusterName` in a future API version to be consistent with HyperShift and with Kubernetes naming conventions. Track as a planned breaking change.

---

### 1.9 `NodePool.spec.autoscaling` — field names

| | Gecko | HyperShift |
|---|---|---|
| Type name | `AutoscalingSpec` | `NodePoolAutoScaling` |
| `min` field type | `*int32` (`+required` with pointer) | `*int32` |
| `max` field type | `int32` (non-pointer, `+required`) | `int32` |

The types are functionally equivalent. Gecko's `AutoscalingSpec` name is consistent with the convention for sub-spec types in this codebase.

---

### Summary table

| Area | Gecko field | HyperShift field | Severity | Action |
|---|---|---|---|---|
| Cluster platform | `gcp.projectID` | `gcp.project` | Breaking | Rename in next API version |
| Cluster platform | `gcp.subnet` | `gcp.networkConfig.privateServiceConnectSubnet` | Breaking | Rename to `privateServiceConnectSubnet` |
| WIF service accounts | `workloadIdentity.nodePoolEmail` etc. | `workloadIdentity.serviceAccountsEmails.nodePool` etc. | Breaking | Remove `Email` suffix; add format validation |
| Networking | `serviceNetwork []string` | `serviceNetwork []ServiceNetworkEntry` | Breaking | Align type in next API version |
| NodePool parent ref | `clusterID` | `clusterName` | Breaking | Rename in next API version |
| NodePool disk config | `gcp.diskSizeGB` / `gcp.diskType` | `gcp.bootDisk.diskSizeGB` / `gcp.bootDisk.diskType` | Non-breaking addition | Group under `bootDisk` when adding CMEK |

---

## 2. Simplification opportunities

### 2.1 `ClusterPlatformSpec` wrapper is unnecessary

```go
// Current
type ClusterPlatformSpec struct {
    Type string         `json:"type"`   // always "GCP"
    GCP  *GCPClusterPlatform `json:"gcp,omitempty"`
}
```

`ClusterPlatformSpec.Type` is validated to only accept `"GCP"`. The union-discriminator pattern (type + per-platform pointer) exists in HyperShift to support multiple cloud providers. Gecko is a GCP-only service. The wrapping struct and mandatory `type` field add one level of nesting without enabling any multi-platform behaviour. A client setting `type: GCP` with no `gcp` block gets a confusing experience; a client setting `gcp: {...}` with `type: Azure` would pass the type enum but fail at the GCP validation.

**Option A — flatten GCP fields into spec (simplest):** Remove `ClusterPlatformSpec` and move `GCPClusterPlatform` fields directly into `ClusterSpec`. This is a breaking change but produces the flattest API (`spec.gcp.projectID`, `spec.gcp.region`, …).

**Option B — keep the wrapper, make type implicit:** Keep `ClusterPlatformSpec` but remove the `type` field (or default and lock it server-side so customers never set it). Publish only the `gcp` sub-object on the public API. This is non-breaking from a JSON perspective — adding a field default is backward compatible.

Option B is lower risk and still removes the customer-facing friction of a type discriminator with only one valid value.

---

### 2.2 `GCPResourceReference` in HyperShift is pointless abstraction

HyperShift wraps network names in `GCPResourceReference{name GCPResourceName}`. This is a struct with one field. Gecko correctly uses a plain string for `network` and `subnet`. Do not adopt the `GCPResourceReference` wrapper — there is no benefit.

---

### 2.3 `WorkloadIdentitySpec.serviceAccountsRef` pointer indirection

```go
// Current — pointer to a struct of required strings
ServiceAccountsRef *ServiceAccountsRef `json:"serviceAccountsRef,omitempty"`
```

`WorkloadIdentitySpec` is itself `+required` and immutable. All six fields inside `ServiceAccountsRef` are `+required`. The pointer adds no meaningful optionality — a nil pointer is an invalid state that cannot be persisted through validation. Replace with a value struct:

```go
ServiceAccounts ServiceAccountsRef `json:"serviceAccounts"`
```

This also removes the `Ref` suffix from the field name: the referenced thing is not a Kubernetes object reference, it is configuration data. `ServiceAccounts` as a bare noun is consistent with how HyperShift names `serviceAccountsEmails`.

---

### 2.4 `DNSSpec` has only one field

```go
type DNSSpec struct {
    BaseDomain string `json:"baseDomain,omitempty"`
}
```

This struct currently wraps a single string. The wrapper is justified if `baseDomainPrefix`, `publicZoneID`, or `privateZoneID` are planned (see §1.5). If those fields will never be added, consider inlining `baseDomain` directly into `ClusterSpec`. Given the HyperShift precedent and future extensibility, keeping `DNSSpec` is the safer choice.

---

### 2.5 `ControlPlaneMaintenanceRecurrence` has only one valid `frequency`

```go
type ControlPlaneMaintenanceRecurrence struct {
    Frequency  string   `json:"frequency"`  // only "weekly" is valid
    DaysOfWeek []string `json:"daysOfWeek"`
}
```

`Frequency` is validated with `+kubebuilder:validation:Enum=weekly`. It is therefore a fixed string that conveys no information. Two options:

- **Remove `Frequency` and inline `DaysOfWeek`** directly into `ControlPlaneMaintenanceWindow`. The window's recurrence is implicitly weekly.
- **Keep `Frequency`** as a forward-compatibility mechanism: when monthly or custom recurrence is added, the field already exists in the API without a breaking change. This is the correct tradeoff for a public API that cannot be changed without versioning.

Recommendation: keep `Frequency` for forward compatibility, but document the rationale explicitly in the field comment.

---

### 2.6 `GCPResourceLabel.Value` optionality inconsistency

```go
// Gecko
Value string `json:"value,omitempty"` // +optional, no MinLength

// HyperShift
Value *string `json:"value,omitempty"` // +required, MinLength=0
```

Gecko marks `Value` as `+optional` with a bare `string`. GCP allows empty label values, but a bare `string` with `omitempty` omits the field when empty, which is different from an explicit empty string. If an empty value is meaningful (clearing a label value), the field should be `*string` so callers can distinguish "not set" from "set to empty".

**Recommendation:** Change `GCPResourceLabel.Value` to `*string` with `+optional` and `+kubebuilder:validation:MaxLength=63`.

---

## 3. Convention and linter findings

Findings are grouped by convention source: `API-CONVENTIONS.md`, `geckoconventions` linter, and `kubeapilinter`.

### 3.1 `+required` fields with `omitempty` (geckoconventions: `requirednoomitempty`)

The linter fires on these fields but they are currently baselined in `.golangci.yml`. The baseline should be cleared by fixing each field.

| File | Field | Current tag | Fix |
|---|---|---|---|
| `cluster_types.go` | `ClusterSpec.Spec` (root field) | `json:"spec,omitempty"` | `json:"spec"` |
| `cluster_types.go` | `ClusterSpec.Platform` | `json:"platform"` | ✅ correct |
| `cluster_types.go` | `ClusterSpec.Release` | `json:"release"` | ✅ correct |
| `cluster_types.go` | `ClusterSpec.Networking` | `json:"networking"` | ✅ correct |
| `cluster_types.go` | `GCPClusterPlatform.ProjectID` | `json:"projectID,omitempty"` | `json:"projectID"` |
| `cluster_types.go` | `GCPClusterPlatform.Region` | `json:"region,omitempty"` | `json:"region"` |
| `cluster_types.go` | `GCPClusterPlatform.Network` | `json:"network,omitempty"` | `json:"network"` |
| `cluster_types.go` | `GCPClusterPlatform.Subnet` | `json:"subnet,omitempty"` | `json:"subnet"` |
| `cluster_types.go` | `WorkloadIdentitySpec.PoolID` | `json:"poolID,omitempty"` | `json:"poolID"` |
| `cluster_types.go` | `WorkloadIdentitySpec.ProjectNumber` | `json:"projectNumber,omitempty"` | `json:"projectNumber"` |
| `cluster_types.go` | `WorkloadIdentitySpec.ProviderID` | `json:"providerID,omitempty"` | `json:"providerID"` |
| `cluster_types.go` | `ServiceAccountsRef.*Email` (all 6) | `json:"*Email,omitempty"` | remove `omitempty` |
| `cluster_types.go` | `ReleaseSpec.Version` | `json:"version"` | ✅ correct |
| `cluster_types.go` | `ReleaseSpec.ChannelGroup` | `json:"channelGroup"` | ✅ correct |
| `nodepool_types.go` | `NodePoolSpec.Spec` (root field) | `json:"spec,omitempty"` | `json:"spec"` |
| `nodepool_types.go` | `NodePoolSpec.ClusterID` | `json:"clusterID"` | ✅ correct |
| `nodepool_types.go` | `NodePoolSpec.Platform` | `json:"platform"` | ✅ correct |
| `nodepool_types.go` | `NodePoolSpec.Release` | `json:"release"` | ✅ correct |
| `nodepool_types.go` | `GCPNodePoolPlatform.MachineType` | `json:"machineType,omitempty"` | `json:"machineType"` |
| `nodepool_types.go` | `GCPNodePoolPlatform.Zone` | `json:"zone,omitempty"` | `json:"zone"` |
| `nodepool_types.go` | `GCPNodePoolPlatform.Subnet` | `json:"subnet,omitempty"` | `json:"subnet"` |
| `nodepool_types.go` | `AutoscalingSpec.Min` | pointer `*int32` with `+required` and `omitempty` | `json:"min"` and non-pointer, or keep pointer and mark `+optional` |
| `nodepool_types.go` | `TaintSpec.Key` | `json:"key"` | ✅ correct |
| `nodepool_types.go` | `TaintSpec.Effect` | `json:"effect"` | ✅ correct |

**Convention (API-CONVENTIONS.md):** `+required` MUST NOT have `omitempty`.

---

### 3.2 `+optional` fields missing `omitempty` (geckoconventions: `optionalhasomitempty`)

Baselined in `.golangci.yml` for `Items` fields on list types. These should be fixed separately: the correct resolution is to remove `+optional` from `Items` on list types (not add `omitempty`), since list items are always present (even if empty).

| File | Field | Issue |
|---|---|---|
| `cluster_types.go` | `ClusterList.Items` | `+optional` without `omitempty` — remove `+optional` |
| `nodepool_types.go` | `NodePoolList.Items` | same |
| `role_types.go` | `RoleList.Items` | same |
| `rolebinding_types.go` | `RoleBindingList.Items` | same |
| `platformrole_types.go` | `PlatformRoleList.Items` | same |

---

### 3.3 Non-standard markers (geckoconventions: `preferstandardmarkers`)

API-CONVENTIONS.md requires standard markers over `+kubebuilder:` equivalents.

| File | Line | Current | Preferred |
|---|---|---|---|
| `cluster_types.go` | `NetworkingSpec.MachineNetwork` | `// +kubebuilder:validation:ListType=atomic` | `// +listType=atomic` |
| `cluster_types.go` | `NetworkingSpec.MachineNetwork` | duplicate `+listType=atomic` immediately after | remove duplicate |

`NetworkingSpec.MachineNetwork` currently has both `// +kubebuilder:validation:ListType=atomic` and `// +listType=atomic` — a duplicate. Remove the `+kubebuilder:` variant.

---

### 3.4 Missing scalar bounds (geckoconventions: `scalarbounds`)

Baselined broadly across all type files. Specific gaps that should be prioritised:

| Field | Missing bound | Suggested value |
|---|---|---|
| `ClusterSpec.IssuerURL` | — | ✅ has `MaxLength=255` |
| `WorkloadIdentitySpec.PoolID` | — | ✅ has Min/MaxLength |
| `ServiceAccountsRef.*Email` (all 6) | No format validation | Add `XValidation` for `name@project.iam.gserviceaccount.com` format or use a typed string alias |
| `ControlPlaneMaintenanceRecurrence.DaysOfWeek` items | `MaxLength=9` as a marker | ✅ has `kubebuilder:validation:items:MaxLength=9` |
| `GCPResourceLabel.Key` | — | ✅ has Min/MaxLength |
| `GCPResourceLabel.Value` | No `MinLength` | Add `+kubebuilder:validation:MinLength=0` |
| `ChannelSpec.MinimumSupportedVersion` | No MaxLength | Add `+kubebuilder:validation:MaxLength=63` |
| `ChannelSpec.InstallDefaultVersion` | No MaxLength | Add `+kubebuilder:validation:MaxLength=63` |
| `ChannelSpec.FleetMinorVersion` | No MaxLength | Add `+kubebuilder:validation:MaxLength=63` |
| `VersionSpec.ChannelGroups` items | No MaxLength per item | Add `+kubebuilder:validation:items:MaxLength=63` |

---

### 3.5 `kubeapilinter` findings (baselined, to be cleared)

#### 3.5.1 `optionalfields`: optional string fields without `MinLength` should be pointers

The linter flags optional bare-string fields because a zero-value empty string is indistinguishable from "not provided". Fields affected include `EndpointAccess`, `NetworkType`, `TargetSource`, `FailureReason`, `FailureMessage`, `ChannelGroup` (status). Fixing requires either adding `MinLength=1` (which makes the empty string invalid and distinguishable from absent) or converting to `*string`.

Recommended approach: add `+kubebuilder:validation:MinLength=1` to optional string fields where an empty value is semantically invalid. For fields where an empty string is valid (e.g. `GCPResourceLabel.Value`), use `*string`.

#### 3.5.2 `requiredfields` / `optionalfields`: struct fields missing `omitzero`

Fields whose zero value (empty struct) is a valid distinct state from "not set" should use `omitzero`. This applies to non-pointer required struct fields such as `Networking NetworkingSpec` and `Platform ClusterPlatformSpec`. Kubebuilder and the SSA machinery need this to distinguish an explicitly-provided empty struct from an absent field.

```go
// Should become:
Networking NetworkingSpec `json:"networking,omitzero"`
Platform   ClusterPlatformSpec `json:"platform,omitzero"`
```

This requires regenerating the public API after the change.

#### 3.5.3 `conditions`: missing `patchStrategy` / `patchMergeKey` struct tags

`ClusterStatus.Conditions` has the Go markers but HyperShift and Kubernetes conventions also expect the struct tags `patchStrategy:"merge"` and `patchMergeKey:"type"` on the field declaration for server-side apply and strategic-merge-patch clients. These are present in `ClusterStatus.Conditions` and `NodePoolStatus.Conditions` as Go markers (`+patchStrategy=merge`, `+patchMergeKey=type`) but not as struct tags.

```go
// Current
Conditions []metav1.Condition `json:"conditions,omitempty"`

// Should be (matches Kubernetes upstream convention)
Conditions []metav1.Condition `json:"conditions,omitempty" patchStrategy:"merge" patchMergeKey:"type"`
```

---

### 3.6 `+immutable` marker used (geckoconventions)

API-CONVENTIONS.md prohibits `+immutable`. It is not present in Gecko's types (correctly avoided), but `+immutable` does appear in copied HyperShift comment blocks pasted as doc-strings in a few fields — specifically in some internal comments on `WorkloadIdentitySpec`. Confirm none of these appear in marker position (preceding the field declaration with `//` and no blank line break).

---

### 3.7 `Cluster.Spec` and `NodePool.Spec` root fields declared `+required` with `omitempty`

```go
// cluster_types.go:21
Spec ClusterSpec `json:"spec,omitempty"` // +required
```

The JSON tag has `omitempty` but the field is `+required`. This is the same issue as §3.1 at the root level. These are probably the most visible violations since they affect the top-level spec field of the two main resources.

---

### 3.8 `AutoscalingSpec.Min` is a `+required` pointer

```go
// +required
// +kubebuilder:validation:Minimum=0
Min *int32 `json:"min,omitempty"`
```

A `+required` field should not be a pointer and should not have `omitempty` (API-CONVENTIONS.md). The pointer is used so that `0` (scale-to-zero) is distinct from "not set", but since the field is `+required`, the caller must always provide it. Convert to `int32` without `omitempty`, or if the pointer is intentional to allow scale-to-zero semantics, change to `+optional` and document that the default when omitted is `0`.

HyperShift uses `*int32` with `+optional` for the same field, acknowledging that scale-to-zero is a supported (optional) scenario.

**Recommendation:** Mirror HyperShift — make `Min *int32` with `+optional` (not `+required`), keeping `omitempty`. The mutual-exclusion XValidation on the parent struct already enforces that `min <= max`.

---

### 3.9 Missing doc-comment prefixes (`commentstart`, currently disabled)

`kubeapilinter/commentstart` is disabled in `.golangci.yml`. Several fields lack a leading comment that starts with the JSON field name as required by API-CONVENTIONS.md. Notable examples:

- `GCPResourceLabel.Key` and `GCPResourceLabel.Value` — no field-level doc comment
- `NodePoolPlatformSpec.Type` — no doc comment
- `NodePoolPlatformSpec.GCP` — no doc comment
- `ClusterList.Items` — has comment but it starts with "items" (lowercase) ✅
- `PlatformRoleSpec.Permissions`, `RoleSpec.Permissions` — no doc comment

Enabling `commentstart` would surface all missing comments. This should be done in a dedicated cleanup pass.

---

### 3.10 Public field doc-strings contain internal implementation details

API-CONVENTIONS.md prohibits internal details in public field doc-strings. The following public fields contain references to internal tooling or implementation details that should be moved to private-only comments:

| Field | Issue |
|---|---|
| `WorkloadIdentitySpec.PoolID` | Mentions `hypershift infra create gcp` command (internal tooling) |
| `WorkloadIdentitySpec.ProjectNumber` | Mentions `gcloud projects describe` (tool-specific) |
| `WorkloadIdentitySpec.ProviderID` | Mentions `hypershift infra create gcp` command |
| `ServiceAccountsRef.*Email` (all 6) | Mention `cmd/infra/gcp/iam-bindings.json` (internal path), `hypershift infra create gcp` |
| `ClusterSpec.IssuerURL` | Contains URLs to kube-apiserver docs — acceptable as standards references, but the sentence "which only works for in-cluster validation" is implementation-specific |

The doc-strings for the service account fields are particularly verbose with IAM role lists and internal JSON file paths. These are valuable for operators but are not customer-facing documentation. Move them to a separate internal design document or restrict to the private API comment (not on `+orlop:public` fields).

---

### 3.11 `Cluster` printcolumn condition type uses internal condition name

```go
// +kubebuilder:printcolumn:name="Available",type=string,JSONPath=`.status.conditions[?(@.type=="HostedClusterAvailable")].status`
```

`HostedClusterAvailable` is a HyperShift-internal condition type. The Gecko public API condition type for cluster availability should be a Gecko-defined name in the `gcp.managed.openshift.io` domain. If the condition is re-emitted under a Gecko name, the printcolumn JSONPath should reference that name instead.

---

### Summary of convention findings

| ID | Category | Severity | Fix effort |
|---|---|---|---|
| 3.1 | `+required` with `omitempty` | High | Low — remove `omitempty` from JSON tags |
| 3.2 | `+optional` on list `Items` | Medium | Low — remove `+optional` marker |
| 3.3 | Non-standard markers | Low | Low — replace `+kubebuilder:validation:ListType` with `+listType` |
| 3.4 | Missing scalar bounds | Medium | Medium — add MaxLength/format validation per field |
| 3.5a | Optional string fields without MinLength | Medium | Medium — audit and add MinLength or convert to pointer |
| 3.5b | Struct fields missing `omitzero` | Medium | Medium — requires regeneration |
| 3.5c | Conditions missing struct tags | Low | Low — add patchStrategy/patchMergeKey struct tags |
| 3.7 | Root `Spec` field `+required` with `omitempty` | High | Low — same fix as 3.1 |
| 3.8 | `AutoscalingSpec.Min` required pointer | Medium | Low — change to `+optional` |
| 3.9 | Missing doc-comment prefixes | Low | High — enable `commentstart`, write comments |
| 3.10 | Internal details in public doc-strings | Medium | Medium — rewrite six SA field comments |
| 3.11 | Printcolumn references internal condition | Low | Low — update JSONPath if condition is renamed |
