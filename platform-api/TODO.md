# Platform API TODOs

## cluster_types.go

| File | Line | Field | TODO |
|------|------|-------|------|
| `api/private/v1/cluster_types.go` | 50 | `ClusterSpec.InfraID` | Do we want to generate this id when not set by the user? |
| `api/private/v1/cluster_types.go` | 73 | `ClusterSpec.IssuerURL` | GCP specific documentation |
| `api/private/v1/cluster_types.go` | 104 | `ClusterPlatformSpec` | We only support GCP, should we flatten this structure? |
| `api/private/v1/cluster_types.go` | 151 | `GCPClusterPlatform.Network` | Rename to NetworkName/NetworkID or even VPCNetworkName? |
| `api/private/v1/cluster_types.go` | 163 | `GCPClusterPlatform.Subnet` | maps to PrivateServiceConnectSubnet in HyperShift, rename? |
| `api/private/v1/cluster_types.go` | 417 | `ReleaseSpec.ChannelGroup` | Description, validation and examples. |
| `api/private/v1/cluster_types.go` | 471 | `NetworkingSpec.NetworkType` | Do we (GCP) even support other types? Can we drop this field? |
| `api/private/v1/cluster_types.go` | 498 | `ClusterNetworkEntry.HostPrefix` | Clarify for GCP. |
| `api/private/v1/cluster_types.go` | 537 | `ClusterStatus.PlacementResult` | Move this to .spec. |

## nodepool_types.go

| File | Line | Field | TODO |
|------|------|-------|------|
| `api/private/v1/nodepool_types.go` | 51 | `NodePoolSpec.ClusterRef` | Should this be ClusterName? |
| `api/private/v1/nodepool_types.go` | 63 | `NodePoolSpec.Platform` | We only support GCP, can we collapse this? |
| `api/private/v1/nodepool_types.go` | 77 | `NodePoolSpec.NodeCount` | Field called "replicas" in hypershift, rename? |
| `api/private/v1/nodepool_types.go` | 289 | `NodePoolAutoscaling.Max` | Is there a max on GCP to enforce? |
