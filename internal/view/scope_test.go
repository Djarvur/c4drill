package view_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Djarvur/c4drill/internal/model"
	"github.com/Djarvur/c4drill/internal/parser"
	"github.com/Djarvur/c4drill/internal/view"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateC1View_ReturnsViewWithLevelC1(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test System"},
		Units:      map[string]*model.Unit{},
	}

	v := view.GenerateC1View(m)

	require.NotNil(t, v)
	assert.Equal(t, view.LevelC1, v.Level)
}

func TestGenerateC1View_IncludesAllTopLevelUnits(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test System"},
		Units: map[string]*model.Unit{
			"api": {
				Type: model.TypeSystem,
				Name: "API System",
			},
			"db": {
				Type: model.TypeDb,
				Name: "Database",
			},
			"user": {
				Type: model.TypePerson,
				Name: "User",
			},
		},
	}

	v := view.GenerateC1View(m)

	require.NotNil(t, v)
	require.Len(t, v.Units, 3)
	assert.Contains(t, v.Units, "api")
	assert.Contains(t, v.Units, "db")
	assert.Contains(t, v.Units, "user")
}

func TestGenerateC1View_TitleFromProperties(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "My Architecture"},
		Units:      map[string]*model.Unit{},
	}

	v := view.GenerateC1View(m)

	require.NotNil(t, v)
	assert.Equal(t, "My Architecture", v.Title)
}

func TestGenerateC1View_EdgesFromProperties(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Edges: "spline"},
		Units:      map[string]*model.Unit{},
	}

	v := view.GenerateC1View(m)

	require.NotNil(t, v)
	assert.Equal(t, "spline", v.Edges)
}

func TestGenerateC1View_FullPathEqualsUnitName(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"mainsystem": {
				Type: model.TypeSystem,
				Name: "Main System",
			},
		},
	}

	v := view.GenerateC1View(m)

	require.NotNil(t, v)
	require.Contains(t, v.Units, "mainsystem")
	assert.Equal(t, "mainsystem", v.Units["mainsystem"].FullPath)
}

func TestGenerateC1View_HasSubunitsTrueWhenUnitHasSubunits(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"system": {
				Type: model.TypeSystem,
				Name: "System",
				Subunits: map[string]*model.Unit{
					"api": {Type: model.TypeContainer},
				},
			},
			"db": {
				Type: model.TypeDb,
				Name: "Database",
			},
		},
	}

	v := view.GenerateC1View(m)

	require.NotNil(t, v)
	require.Contains(t, v.Units, "system")
	require.Contains(t, v.Units, "db")
	assert.True(t, v.Units["system"].HasSubunits)
	assert.False(t, v.Units["db"].HasSubunits)
}

func TestGenerateC1View_IsExternalBasedOnType(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"internal": {
				Type: model.TypeSystem,
				Name: "Internal",
			},
			"external": {
				Type: model.TypeSystemExternal,
				Name: "External",
			},
		},
	}

	v := view.GenerateC1View(m)

	require.NotNil(t, v)
	require.Contains(t, v.Units, "internal")
	require.Contains(t, v.Units, "external")
	assert.False(t, v.Units["internal"].IsExternal)
	assert.True(t, v.Units["external"].IsExternal)
}

func TestGenerateC1View_ExternalBoundaryNodesForReferencedUnits(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"api": {
				Type: model.TypeSystem,
				Name: "API",
				Links: []model.Link{
					{Peer: "externaldb"},
				},
			},
		},
	}

	v := view.GenerateC1View(m)

	require.NotNil(t, v)
	// Should have both the defined unit and the external boundary node
	assert.Contains(t, v.Units, "api")
	assert.Contains(t, v.Units, "externaldb")

	// External boundary node should be marked external
	assert.True(t, v.Units["externaldb"].IsExternal)
	assert.Equal(t, model.TypeSystemExternal, v.Units["externaldb"].Unit.Type)
}

func TestGenerateC1View_ExternalBoundaryFromLinksFrom(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"api": {
				Type: model.TypeSystem,
				Name: "API",
				LinksFrom: []model.Link{
					{Peer: "externaluser"},
				},
			},
		},
	}

	v := view.GenerateC1View(m)

	require.NotNil(t, v)
	assert.Contains(t, v.Units, "externaluser")
	assert.True(t, v.Units["externaluser"].IsExternal)
}

func TestGenerateC1View_NoDuplicateExternalBoundaryNodes(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"api": {
				Type: model.TypeSystem,
				Name: "API",
				Links: []model.Link{
					{Peer: "externaldb"},
				},
			},
			"web": {
				Type: model.TypeSystem,
				Name: "Web",
				Links: []model.Link{
					{Peer: "externaldb"},
				},
			},
		},
	}

	v := view.GenerateC1View(m)

	require.NotNil(t, v)
	// Should only have one external boundary node for externaldb
	assert.Contains(t, v.Units, "externaldb")
	assert.Len(t, v.Units, 3) // api, web, externaldb
}

func TestGenerateC1View_IsExpandedWhenUnitExpandsSelf(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"system": {
				Type:     model.TypeSystem,
				Name:     "System",
				Expanded: []string{"system"}, // Unit expands itself
			},
			"db": {
				Type: model.TypeDb,
				Name: "Database",
			},
		},
	}

	v := view.GenerateC1View(m)

	require.NotNil(t, v)
	assert.True(t, v.Units["system"].IsExpanded)
	assert.False(t, v.Units["db"].IsExpanded)
}

// D-05: expansion precedence is OR — a top-level unit expands in C1 if
// properties.expanded contains its path OR its own expanded list
// self-references it (union, no conflict).
func TestGenerateC1View_IsExpandedOrSemantics(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test", Expanded: []string{"sysprops"}},
		Units: map[string]*model.Unit{
			// Expanded via properties.expanded only (no per-unit self-reference)
			"sysprops": {
				Type: model.TypeSystem,
				Name: "Sys",
				Subunits: map[string]*model.Unit{
					"api": {Type: model.TypeContainer},
				},
			},
			// Expanded via per-unit self-reference only
			"sysself": {
				Type:     model.TypeSystem,
				Name:     "Self",
				Expanded: []string{"sysself"},
				Subunits: map[string]*model.Unit{
					"api": {Type: model.TypeContainer},
				},
			},
		},
	}

	v := view.GenerateC1View(m)

	require.NotNil(t, v)
	assert.True(t, v.Units["sysprops"].IsExpanded, "properties.expanded side of the OR")
	assert.True(t, v.Units["sysself"].IsExpanded, "per-unit self-reference side of the OR")
}

// D-06: properties.expanded entries that match no top-level unit are silently
// ignored — no error, and the non-matching entry has no effect on other units.
func TestGenerateC1View_SilentlyIgnoresUnknownExpandedEntries(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test", Expanded: []string{"bogus"}},
		Units: map[string]*model.Unit{
			"app": {
				Type: model.TypeSystem,
				Subunits: map[string]*model.Unit{
					"api": {Type: model.TypeContainer},
				},
			},
		},
	}

	v := view.GenerateC1View(m)

	require.NotNil(t, v, "non-matching expanded entry must not error")
	assert.False(t, v.Units["app"].IsExpanded, "non-matching entry has no effect; app renders collapsed")
}

func TestGenerateC1View_NilModelReturnsNil(t *testing.T) {
	t.Parallel()

	v := view.GenerateC1View(nil)
	assert.Nil(t, v)
}

func TestGenerateC1View_EmptyModelReturnsEmptyView(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Empty"},
		Units:      map[string]*model.Unit{},
	}

	v := view.GenerateC1View(m)

	require.NotNil(t, v)
	assert.Empty(t, v.Units)
}

// Tests for GenerateC2View

func TestGenerateC2View_ReturnsViewWithLevelC2(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"system": {
				Type: model.TypeSystem,
				Name: "System",
				Subunits: map[string]*model.Unit{
					"api": {Type: model.TypeContainer, Name: "API"},
				},
			},
		},
	}

	v := view.GenerateC2View(m, "system")

	require.NotNil(t, v)
	assert.Equal(t, view.LevelC2, v.Level)
}

func TestGenerateC2View_ContainsSubunitsOfExpandedSystem(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"system": {
				Type: model.TypeSystem,
				Name: "System",
				Subunits: map[string]*model.Unit{
					"api": {Type: model.TypeContainer, Name: "API"},
					"web": {Type: model.TypeContainer, Name: "Web"},
					"db":  {Type: model.TypeContainerDb, Name: "Database"},
				},
			},
		},
	}

	v := view.GenerateC2View(m, "system")

	require.NotNil(t, v)
	require.Len(t, v.Units, 3)
	assert.Contains(t, v.Units, "system.api")
	assert.Contains(t, v.Units, "system.web")
	assert.Contains(t, v.Units, "system.db")
}

func TestGenerateC2View_ParentSetToSystemPath(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"system": {
				Type: model.TypeSystem,
				Name: "System",
				Subunits: map[string]*model.Unit{
					"api": {Type: model.TypeContainer, Name: "API"},
				},
			},
		},
	}

	v := view.GenerateC2View(m, "system")

	require.NotNil(t, v)
	assert.Equal(t, "system", v.Parent)
}

func TestGenerateC2View_ExpandedUnitSetToSystemPath(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"system": {
				Type: model.TypeSystem,
				Name: "System",
				Subunits: map[string]*model.Unit{
					"api": {Type: model.TypeContainer, Name: "API"},
				},
			},
		},
	}

	v := view.GenerateC2View(m, "system")

	require.NotNil(t, v)
	assert.Equal(t, "system", v.ExpandedUnit)
}

func TestGenerateC2View_TitleIncludesSystemName(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"mainsystem": {
				Type: model.TypeSystem,
				Name: "Main System",
				Subunits: map[string]*model.Unit{
					"api": {Type: model.TypeContainer, Name: "API"},
				},
			},
		},
	}

	v := view.GenerateC2View(m, "mainsystem")

	require.NotNil(t, v)
	assert.Contains(t, v.Title, "Main System")
}

func TestGenerateC2View_EdgesFromExpandedUnit(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test", Edges: "spline"},
		Units: map[string]*model.Unit{
			"system": {
				Type:  model.TypeSystem,
				Name:  "System",
				Edges: "straight",
				Subunits: map[string]*model.Unit{
					"api": {Type: model.TypeContainer, Name: "API"},
				},
			},
		},
	}

	v := view.GenerateC2View(m, "system")

	require.NotNil(t, v)
	assert.Equal(t, "straight", v.Edges) // From expanded unit, not properties
}

func TestGenerateC2View_NilModelReturnsNil(t *testing.T) {
	t.Parallel()

	v := view.GenerateC2View(nil, "system")
	assert.Nil(t, v)
}

func TestGenerateC2View_NonExistentPathReturnsNil(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units:      map[string]*model.Unit{},
	}

	v := view.GenerateC2View(m, "nonexistent")
	assert.Nil(t, v)
}

// TestGenerateC2View_ResolvedLinksKeepMultiplicity verifies WR-01: the C2
// cross-link synthesis must NOT pre-dedup ResolvedLinks by resolved peer —
// countPairMultiplicity (D-05) needs every contributing link so collapsed
// pairs thicken to penwidth 2.0 (D-04). Edge dedup is the builder's job
// (pair-only markSeen), not the view's.
func TestGenerateC2View_ResolvedLinksKeepMultiplicity(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"mainsystem": {
				Type: model.TypeSystem,
				Name: "Main System",
				Subunits: map[string]*model.Unit{
					"api": {
						Type: model.TypeContainer,
						Name: "API",
						Links: []model.Link{
							{Peer: "mainsystem.db", Technology: "SQL"},
							{Peer: "mainsystem.db", Technology: "HTTP"},
						},
					},
					"db": {Type: model.TypeContainerDb, Name: "Database"},
				},
				SubunitOrder: []string{"api", "db"},
			},
		},
	}

	v := view.GenerateC2View(m, "mainsystem")
	require.NotNil(t, v)

	api := v.Units["mainsystem.api"]
	require.NotNil(t, api)
	require.NotNil(t, api.ResolvedLinks)
	require.Len(t, api.ResolvedLinks, 2, "both contributing links must survive synthesis (D-05)")
	assert.Equal(t, "mainsystem.db", api.ResolvedLinks[0].Peer)
	assert.Equal(t, "mainsystem.db", api.ResolvedLinks[1].Peer)
}

// CTX-02 in C2: a cross-subunit link whose true target lies deeper under a
// collapsed sibling keeps the target's container chain and terminates at the
// TRUE target — not at the deepest visible ancestor.
func TestGenerateC2View_DeepCrossLinkTargetChain(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"mainSystem": {
				Type: model.TypeSystem,
				Name: "Main System",
				Subunits: map[string]*model.Unit{
					"api": {
						Type: model.TypeContainer,
						Name: "API",
						Links: []model.Link{
							{Peer: "mainSystem.worker.pool.runner"},
						},
					},
					"worker": {
						Type: model.TypeContainer,
						Name: "Worker",
						Subunits: map[string]*model.Unit{
							"pool": {
								Type: model.TypeContainer,
								Name: "Pool",
								Subunits: map[string]*model.Unit{
									"runner": {Type: model.TypeComponent, Name: "Runner"},
								},
							},
						},
					},
				},
				SubunitOrder: []string{"api", "worker"},
			},
		},
	}

	v := view.GenerateC2View(m, "mainSystem")
	require.NotNil(t, v)

	// The api subunit's resolved link terminates at the TRUE target.
	api := v.Units["mainSystem.api"]
	require.NotNil(t, api)
	require.NotNil(t, api.ResolvedLinks)
	require.Len(t, api.ResolvedLinks, 1)
	assert.Equal(t, "mainSystem.worker.pool.runner", api.ResolvedLinks[0].Peer)
	assert.NotEqual(t, "mainSystem.worker", api.ResolvedLinks[0].Peer)

	// The chain entries down to the target are registered and stay in scope.
	for _, path := range []string{"mainSystem.worker", "mainSystem.worker.pool", "mainSystem.worker.pool.runner"} {
		entry := v.Units[path]
		require.NotNil(t, entry, "chain entry %s must exist", path)
		assert.False(t, entry.IsBoundary, "chain entry %s stays in scope", path)
	}

	// mainSystem.worker was pre-existing (a subunit of the expanded system);
	// pool and runner are new chain entries following the VisiblePaths
	// registration contract so the builder renders them only via the
	// ancestor-cluster recursion.
	assert.True(t, v.VisiblePaths["mainSystem.worker.pool"])
	assert.True(t, v.VisiblePaths["mainSystem.worker.pool.runner"])

	// The collapsed chain-bearing ancestor is marked for unfolding.
	worker := v.Units["mainSystem.worker"]
	require.NotNil(t, worker)
	assert.True(t, worker.UnfoldChain)
	assert.False(t, worker.IsExpanded, "worker was NOT author-expanded")
}

// Tests for GenerateC3View

func TestGenerateC3View_ReturnsViewWithLevelC3(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"system": {
				Type: model.TypeSystem,
				Name: "System",
				Subunits: map[string]*model.Unit{
					"api": {
						Type: model.TypeContainer,
						Name: "API",
						Subunits: map[string]*model.Unit{
							"handler": {Type: model.TypeComponent, Name: "Handler"},
						},
					},
				},
			},
		},
	}

	v := view.GenerateC3View(m, "system.api")

	require.NotNil(t, v)
	assert.Equal(t, view.LevelC3, v.Level)
}

func TestGenerateC3View_ContainsSubunitsOfExpandedContainer(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"system": {
				Type: model.TypeSystem,
				Name: "System",
				Subunits: map[string]*model.Unit{
					"api": {
						Type: model.TypeContainer,
						Name: "API",
						Subunits: map[string]*model.Unit{
							"handler": {Type: model.TypeComponent, Name: "Handler"},
							"service": {Type: model.TypeComponent, Name: "Service"},
							"repo":    {Type: model.TypeComponentDb, Name: "Repository"},
						},
					},
				},
			},
		},
	}

	v := view.GenerateC3View(m, "system.api")

	require.NotNil(t, v)
	require.Len(t, v.Units, 3)
	assert.Contains(t, v.Units, "system.api.handler")
	assert.Contains(t, v.Units, "system.api.service")
	assert.Contains(t, v.Units, "system.api.repo")
}

func TestGenerateC3View_FullPathIsParentChildFormat(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"system": {
				Type: model.TypeSystem,
				Name: "System",
				Subunits: map[string]*model.Unit{
					"api": {
						Type: model.TypeContainer,
						Name: "API",
						Subunits: map[string]*model.Unit{
							"handler": {Type: model.TypeComponent, Name: "Handler"},
						},
					},
				},
			},
		},
	}

	v := view.GenerateC3View(m, "system.api")

	require.NotNil(t, v)
	require.Contains(t, v.Units, "system.api.handler")
	assert.Equal(t, "system.api.handler", v.Units["system.api.handler"].FullPath)
}

func TestGenerateC3View_ExternalBoundaryFromSubunitLinks(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"system": {
				Type: model.TypeSystem,
				Name: "System",
				Subunits: map[string]*model.Unit{
					"api": {
						Type: model.TypeContainer,
						Name: "API",
						Subunits: map[string]*model.Unit{
							"handler": {
								Type: model.TypeComponent,
								Name: "Handler",
								Links: []model.Link{
									{Peer: "externalservice"},
								},
							},
						},
					},
				},
			},
		},
	}

	v := view.GenerateC3View(m, "system.api")

	require.NotNil(t, v)
	assert.Contains(t, v.Units, "externalservice")
	assert.True(t, v.Units["externalservice"].IsExternal)
}

// TestGenerateC3View_SiblingContainerIsBoundaryNotParent locks in DEFERRED-04 /
// BOUND-01: when a component inside the expanded container links to a SIBLING
// container (a peer that shares the same parent system), the C3 view must
// surface the sibling container as the boundary node — NOT the parent system.
//
// Before the fix, addResolvedBoundaryNode walked past the sibling level
// (mainSystem.rbac -> mainSystem -> break) and created a boundary node for the
// parent system "mainSystem", which is confusing: the parent is the expanded
// container's own ancestor, not an external boundary.
func TestGenerateC3View_SiblingContainerIsBoundaryNotParent(t *testing.T) {
	t.Parallel()

	// Model mirrors the multilevel.toml sibling case:
	//   mainSystem (system)
	//     .localIDP (container)        <- the C3 view target
	//       .grpcAPIs (componentBox)
	//         .authAPI (component) -> Links {mainSystem.rbac}   <- cross-container sibling link
	//     .rbac (container)            <- the sibling that should become the boundary node
	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"mainSystem": {
				Type: model.TypeSystem,
				Name: "Main System",
				Subunits: map[string]*model.Unit{
					"localIDP": {
						Type: model.TypeContainer,
						Name: "Local IDP",
						Subunits: map[string]*model.Unit{
							"grpcAPIs": {
								Type: model.TypeComponentBox,
								Name: "gRPC APIs",
								Subunits: map[string]*model.Unit{
									"authAPI": {
										Type: model.TypeComponent,
										Name: "Authenticate API",
										Links: []model.Link{
											{Peer: "mainSystem.rbac"}, // cross-container sibling link
										},
									},
								},
							},
						},
					},
					"rbac": {
						Type: model.TypeContainer,
						Name: "RBAC",
					},
				},
			},
		},
	}

	v := view.GenerateC3View(m, "mainSystem.localIDP")
	require.NotNil(t, v)

	// The sibling container is the boundary node.
	assert.Contains(t, v.Units, "mainSystem.rbac")
	// The sibling boundary node carries the real unit data (Name "RBAC").
	require.NotNil(t, v.Units["mainSystem.rbac"])
	require.NotNil(t, v.Units["mainSystem.rbac"].Unit)
	assert.Equal(t, "RBAC", v.Units["mainSystem.rbac"].Unit.Name)

	// The parent system is NOT surfaced as a boundary node for this view.
	assert.NotContains(t, v.Units, "mainSystem")
}

// TestGenerateC3View_CrossSubtreeLinkResolvesToSiblingBranch locks in the
// deeper-nesting variant of DEFERRED-04: when a component inside a deeply
// nested container links to a unit in a DIFFERENT subtree of the same parent
// system (not a direct sibling), the boundary node must resolve to the
// diverging ancestor, not walk all the way up to the parent system.
//
// Before the proper fix, addResolvedBoundaryNode's expandedParent guard only
// caught direct siblings under the same parent. A peer from a different
// subtree (e.g. mainSystem.sshAuth.* in a view of mainSystem.storages.*)
// walked past the divergence point to mainSystem, creating a parent-system
// boundary node.
func TestGenerateC3View_CrossSubtreeLinkResolvesToSiblingBranch(t *testing.T) {
	t.Parallel()

	// Model:
	//   mainSystem (system)
	//     .storages (containerBox)
	//       .localStorage (container)      <- the C3 view target
	//         .lookupAPI (component) -> LinksFrom {mainSystem.dacProxy}
	//     .sshAuth (container)             <- different subtree
	//       .systemd (containerBox)
	//         .userdbd (component) -> Links {mainSystem.storages.localStorage.lookupAPI}
	//     .dacProxy (container)            <- direct child of mainSystem (sibling of storages)
	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"mainSystem": {
				Type: model.TypeSystem,
				Name: "Main System",
				Subunits: map[string]*model.Unit{
					"storages": {
						Type: model.TypeContainerBox,
						Name: "Storages",
						Subunits: map[string]*model.Unit{
							"localStorage": {
								Type: model.TypeContainer,
								Name: "Local Storage",
								Subunits: map[string]*model.Unit{
									"lookupAPI": {
										Type: model.TypeComponent,
										Name: "Lookup API",
										// Incoming links from outside the storages subtree —
										// these trigger boundary node resolution.
										LinksFrom: []model.Link{
											{Peer: "mainSystem.sshAuth.systemd.userdbd"}, // cross-subtree
											{Peer: "mainSystem.dacProxy"},                // different branch
										},
									},
								},
							},
						},
					},
					"sshAuth": {
						Type: model.TypeContainer,
						Name: "SSH Auth",
						Subunits: map[string]*model.Unit{
							"systemd": {
								Type: model.TypeComponentBox,
								Name: "Systemd",
								Subunits: map[string]*model.Unit{
									"userdbd": {
										Type: model.TypeComponent,
										Name: "Userdbd",
										Links: []model.Link{
											// Cross-subtree link: from sshAuth.systemd into storages.localStorage
											{Peer: "mainSystem.storages.localStorage.lookupAPI"},
										},
									},
								},
							},
						},
					},
					"dacProxy": {
						Type: model.TypeContainer,
						Name: "DAC Proxy",
						Links: []model.Link{
							// Direct sibling link: dacProxy (child of mainSystem) into storages.localStorage
							{Peer: "mainSystem.storages.localStorage.lookupAPI"},
						},
					},
				},
			},
		},
	}

	v := view.GenerateC3View(m, "mainSystem.storages.localStorage")
	require.NotNil(t, v)

	// The sshAuth subtree link should resolve to mainSystem.sshAuth (the
	// diverging ancestor), NOT mainSystem (the parent system).
	assert.Contains(t, v.Units, "mainSystem.sshAuth",
		"cross-subtree peer should resolve to the diverging ancestor (sshAuth), not the parent (mainSystem)")

	// The dacProxy link should resolve to mainSystem.dacProxy (a direct
	// sibling of storages under mainSystem — boundary at depth 1+1=2... wait,
	// dacProxy is at depth 1 (mainSystem.dacProxy), expanded is at depth 2
	// (mainSystem.storages.localStorage). Common prefix = [mainSystem] (length 1).
	// Boundary = peer ancestor at depth 1+1=2 = mainSystem.dacProxy.
	assert.Contains(t, v.Units, "mainSystem.dacProxy",
		"different-subtree peer (dacProxy) should be the boundary node, not mainSystem")

	// The parent system must NOT appear as a boundary node.
	assert.NotContains(t, v.Units, "mainSystem",
		"parent system must never be a boundary node in a C3 view of its descendant")
}

func TestGenerateC3View_EdgesFromExpandedUnit(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"system": {
				Type:  model.TypeSystem,
				Name:  "System",
				Edges: "spline",
				Subunits: map[string]*model.Unit{
					"api": {
						Type:  model.TypeContainer,
						Name:  "API",
						Edges: "square",
						Subunits: map[string]*model.Unit{
							"handler": {Type: model.TypeComponent, Name: "Handler"},
						},
					},
				},
			},
		},
	}

	v := view.GenerateC3View(m, "system.api")

	require.NotNil(t, v)
	assert.Equal(t, "square", v.Edges) // From expanded container, not parent system
}

func TestGenerateC3View_NilModelReturnsNil(t *testing.T) {
	t.Parallel()

	v := view.GenerateC3View(nil, "system.api")
	assert.Nil(t, v)
}

func TestGenerateC3View_NonExistentPathReturnsNil(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units:      map[string]*model.Unit{},
	}

	v := view.GenerateC3View(m, "nonexistent.path")
	assert.Nil(t, v)
}

func TestGenerateC2View_ExternalBoundaryFromSubunitLinks(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"system": {
				Type: model.TypeSystem,
				Name: "System",
				Subunits: map[string]*model.Unit{
					"api": {
						Type: model.TypeContainer,
						Name: "API",
						Links: []model.Link{
							{Peer: "externaldb"},
						},
					},
				},
			},
		},
	}

	v := view.GenerateC2View(m, "system")

	require.NotNil(t, v)
	assert.Contains(t, v.Units, "externaldb")
	assert.True(t, v.Units["externaldb"].IsExternal)
}

// D-08: actors are NOT filtered from deeper views — a linked personExternal
// renders as an external boundary node in the C2 view. Must use
// TypePersonExternal, not TypePerson (IsExternalType is false for TypePerson).
func TestGenerateC2View_ActorBoundaryFromSubunitLinks(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			webUserPath: {
				Type: model.TypePersonExternal,
				Name: webUserName,
			},
			"system": {
				Type: model.TypeSystem,
				Name: "System",
				Subunits: map[string]*model.Unit{
					"api": {
						Type: model.TypeContainer,
						Name: "API",
						Links: []model.Link{
							{Peer: webUserPath},
						},
					},
				},
			},
		},
	}

	v := view.GenerateC2View(m, "system")

	require.NotNil(t, v)
	assert.Contains(t, v.Units, webUserPath)
	assert.True(t, v.Units[webUserPath].IsExternal)
}

func TestGenerateC2View_IsExpandedForChildUnits(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"system": {
				Type:     model.TypeSystem,
				Name:     "System",
				Expanded: []string{"api"}, // Expand the api subunit
				Subunits: map[string]*model.Unit{
					"api": {
						Type: model.TypeContainer,
						Name: "API",
						Subunits: map[string]*model.Unit{
							"handler": {Type: model.TypeComponent},
						},
					},
					"web": {Type: model.TypeContainer, Name: "Web"},
				},
			},
		},
	}

	v := view.GenerateC2View(m, "system")

	require.NotNil(t, v)
	assert.True(t, v.Units["system.api"].IsExpanded)
	assert.False(t, v.Units["system.web"].IsExpanded)
}

// Tests for GenerateExpandedView

func TestGenerateExpandedView_NilModelReturnsNil(t *testing.T) {
	t.Parallel()

	// Test 1: GenerateExpandedView returns nil for nil model
	v := view.GenerateExpandedView(nil)
	assert.Nil(t, v)
}

func TestGenerateExpandedView_IncludesAllTopLevelUnits(t *testing.T) {
	t.Parallel()

	// Test 2: GenerateExpandedView includes all top-level units
	m := &parser.Model{
		Properties: model.Properties{Name: "Test System"},
		Units: map[string]*model.Unit{
			"api": {
				Type: model.TypeSystem,
				Name: "API System",
			},
			"db": {
				Type: model.TypeDb,
				Name: "Database",
			},
			"user": {
				Type: model.TypePerson,
				Name: "User",
			},
		},
	}

	v := view.GenerateExpandedView(m)

	require.NotNil(t, v)
	require.Len(t, v.Units, 3)
	assert.Contains(t, v.Units, "api")
	assert.Contains(t, v.Units, "db")
	assert.Contains(t, v.Units, "user")
}

func TestGenerateExpandedView_RecursivelyIncludesNestedSubunits(t *testing.T) {
	t.Parallel()

	// Test 3: GenerateExpandedView recursively includes nested subunits
	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"mainapp": {
				Type: model.TypeSystem,
				Name: "Main App",
				Subunits: map[string]*model.Unit{
					"api": {
						Type: model.TypeContainer,
						Name: "API Container",
						Subunits: map[string]*model.Unit{
							"handler": {
								Type: model.TypeComponent,
								Name: "Handler",
							},
							"service": {
								Type: model.TypeComponent,
								Name: "Service",
							},
						},
					},
					"web": {
						Type: model.TypeContainer,
						Name: "Web Container",
					},
				},
			},
			"externaldb": {
				Type: model.TypeDbExternal,
				Name: "External DB",
			},
		},
	}

	v := view.GenerateExpandedView(m)

	require.NotNil(t, v)

	// Should include top-level units
	assert.Contains(t, v.Units, "mainapp")
	assert.Contains(t, v.Units, "externaldb")

	// Should include second-level subunits
	assert.Contains(t, v.Units, "mainapp.api")
	assert.Contains(t, v.Units, "mainapp.web")

	// Should include third-level subunits
	assert.Contains(t, v.Units, "mainapp.api.handler")
	assert.Contains(t, v.Units, "mainapp.api.service")

	// Verify full paths are correct
	assert.Equal(t, "mainapp", v.Units["mainapp"].FullPath)
	assert.Equal(t, "mainapp.api", v.Units["mainapp.api"].FullPath)
	assert.Equal(t, "mainapp.api.handler", v.Units["mainapp.api.handler"].FullPath)
}

func TestGenerateExpandedView_SkipsExternalBoundaryNodesForLinkedUnits(t *testing.T) {
	t.Parallel()

	// D-12: GenerateExpandedView no longer synthesizes boundary nodes for
	// linked units missing from the model — the validator is the single
	// gatekeeper for undefined peers (internal/validator/rules.go).
	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"api": {
				Type: model.TypeSystem,
				Name: "API",
				Subunits: map[string]*model.Unit{
					"handler": {
						Type: model.TypeComponent,
						Name: "Handler",
						Links: []model.Link{
							{Peer: "cloudstorage"},
						},
					},
				},
			},
		},
	}

	v := view.GenerateExpandedView(m)

	require.NotNil(t, v)

	// Should include all nested units
	assert.Contains(t, v.Units, "api")
	assert.Contains(t, v.Units, "api.handler")

	// Should NOT include an external boundary node for the linked unit
	assert.NotContains(t, v.Units, "cloudstorage")
}

func TestGenerateExpandedView_HasSubunitsReflectsActualState(t *testing.T) {
	t.Parallel()

	// Additional test: HasSubunits reflects actual state at each level
	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"system": {
				Type: model.TypeSystem,
				Name: "System",
				Subunits: map[string]*model.Unit{
					"container": {
						Type: model.TypeContainer,
						Name: "Container",
						Subunits: map[string]*model.Unit{
							"component": {
								Type: model.TypeComponent,
								Name: "Component",
							},
						},
					},
				},
			},
		},
	}

	v := view.GenerateExpandedView(m)

	require.NotNil(t, v)

	// system has subunits
	assert.True(t, v.Units["system"].HasSubunits)

	// container has subunits
	assert.True(t, v.Units["system.container"].HasSubunits)

	// component has no subunits
	assert.False(t, v.Units["system.container.component"].HasSubunits)
}

func TestGenerateExpandedView_IsExpandedTrueWhenHasSubunits(t *testing.T) {
	t.Parallel()

	// In expanded view, units with subunits are always shown as expanded
	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"system": {
				Type: model.TypeSystem,
				Name: "System",
				Subunits: map[string]*model.Unit{
					"container": {
						Type: model.TypeContainer,
						Name: "Container",
					},
				},
			},
			"standalone": {
				Type: model.TypeSystem,
				Name: "Standalone",
			},
		},
	}

	v := view.GenerateExpandedView(m)

	require.NotNil(t, v)

	// Units with subunits should be marked as expanded
	assert.True(t, v.Units["system"].IsExpanded)

	// Units without subunits should not be marked as expanded
	assert.False(t, v.Units["standalone"].IsExpanded)
	assert.False(t, v.Units["system.container"].IsExpanded)
}

func TestGenerateExpandedView_TitleFromProperties(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "My Architecture"},
		Units:      map[string]*model.Unit{},
	}

	v := view.GenerateExpandedView(m)

	require.NotNil(t, v)
	assert.Equal(t, "My Architecture", v.Title)
}

func TestGenerateExpandedView_LevelIsC1(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units:      map[string]*model.Unit{},
	}

	v := view.GenerateExpandedView(m)

	require.NotNil(t, v)
	assert.Equal(t, view.LevelC1, v.Level)
}

func TestGenerateC1ViewDefinitionOrder(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		UnitOrder:  []string{"zulu", "alpha", "gamma"},
		Units: map[string]*model.Unit{
			"zulu":  {Type: model.TypeSystem, Name: "Zulu"},
			"alpha": {Type: model.TypeSystem, Name: "Alpha"},
			"gamma": {Type: model.TypeDb, Name: "Gamma"},
		},
	}

	v := view.GenerateC1View(m)
	require.NotNil(t, v)

	// View should propagate UnitOrder from Model
	require.Len(t, v.UnitOrder, 3, "UnitOrder should have 3 entries")
	assert.Equal(t, "zulu", v.UnitOrder[0], "first should be zulu")
	assert.Equal(t, "alpha", v.UnitOrder[1], "second should be alpha")
	assert.Equal(t, "gamma", v.UnitOrder[2], "third should be gamma")
}

// Fixture path constants shared by the expanded-C1 tests (D-07..D-11) in this
// package. Constants keep repeated fixture literals below the goconst threshold.
const (
	webUserPath     = "webUser"
	keycloakPath    = "keycloak"
	linuxSystemPath = "linuxSystem"
	sshAuthPath     = "linuxSystem.sshAuth"
	webAPIPath      = "linuxSystem.webAPI"
	webUserName     = "Web User"
)

// expandedC1Model builds a C1 fixture model with an expanded linuxSystem
// top-level unit: webUser links into a hidden grandchild
// (linuxSystem.sshAuth.sshd), keycloak is a peer target, and linuxSystem
// exposes sshAuth (with child sshd) and webAPI as visible subunits.
// sshAuthLinks configures the subunit's own links.
func expandedC1Model(sshAuthLinks []model.Link) *parser.Model {
	return &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			webUserPath: {
				Type: model.TypePersonExternal,
				Name: webUserName,
				Links: []model.Link{
					{Peer: sshAuthPath + ".sshd"},
				},
			},
			keycloakPath: {
				Type: model.TypeSystemExternal,
				Name: "Keycloak",
			},
			linuxSystemPath: {
				Type:     model.TypeSystem,
				Name:     "Linux System",
				Expanded: []string{linuxSystemPath},
				Subunits: map[string]*model.Unit{
					"sshAuth": {
						Type:  model.TypeContainerBox,
						Name:  "SSH Auth",
						Links: sshAuthLinks,
						Subunits: map[string]*model.Unit{
							"sshd": {
								Type: model.TypeContainer,
								Name: "SSHD",
							},
						},
					},
					"webAPI": {
						Type: model.TypeContainer,
						Name: "Web API",
					},
				},
			},
		},
	}
}

// expandedC1BoxModel is the D-11 box-grouping variant of expandedC1Model:
// the expanded top-level unit is a TypeBox instead of a TypeSystem.
func expandedC1BoxModel(sshAuthLinks []model.Link) *parser.Model {
	m := expandedC1Model(sshAuthLinks)
	m.Units[linuxSystemPath].Type = model.TypeBox

	return m
}

// deepLinkChainModel builds the CTX-02 fixture: webApp links to
// linuxSystem.sshAuth.sshd while linuxSystem (with nested sshAuth → sshd) is
// NOT expanded — the deep-link target hides under a collapsed top-level
// ancestor. TestGenerateC1View_ExternalLinkNoChain reuses it with the link
// re-pointed at an undefined external top-level peer.
func deepLinkChainModel() *parser.Model {
	return &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"webApp": {
				Type: model.TypeContainer,
				Name: "Web App",
				Links: []model.Link{
					{Peer: "linuxSystem.sshAuth.sshd"},
				},
			},
			"linuxSystem": {
				Type: model.TypeSystem,
				Name: "Linux System",
				Subunits: map[string]*model.Unit{
					"sshAuth": {
						Type: model.TypeContainer,
						Name: "SSH Auth",
						Subunits: map[string]*model.Unit{
							"sshd": {Type: model.TypeContainer, Name: "SSHD"},
						},
					},
				},
			},
		},
	}
}

func TestGenerateC1View_ExpandedUnitExposesVisibleSubunits(t *testing.T) {
	t.Parallel()

	v := view.GenerateC1View(expandedC1Model(nil))
	require.NotNil(t, v)

	// Direct subunits of an expanded top-level unit become visible entries
	assert.Contains(t, v.Units, sshAuthPath)
	assert.Contains(t, v.Units, webAPIPath)
	assert.True(t, v.VisiblePaths[sshAuthPath])
	assert.True(t, v.VisiblePaths[webAPIPath])

	// AFE-01 (owner directive 07.12.2026): the grandchild sshd stays HIDDEN at
	// C1 even though webUser deep-links to it — the root never unfolds chains;
	// the link resolves to the nearest visible unit (asserted by the
	// ResolvesToVisibleSubunit test below).
	assert.NotContains(t, v.Units, sshAuthPath+".sshd")
	assert.False(t, v.VisiblePaths[sshAuthPath+".sshd"])
}

// D-07 as refined by AFE-01 (owner directive 07.12.2026): a link to a hidden
// grandchild under a visible subunit resolves to the NEAREST VISIBLE UNIT —
// the visible subunit itself — never to the hidden true target and never via
// a registered chain.
func TestGenerateC1View_ResolvesToVisibleSubunit(t *testing.T) {
	t.Parallel()

	v := view.GenerateC1View(expandedC1Model(nil))
	require.NotNil(t, v)

	webUser := v.Units[webUserPath]
	require.NotNil(t, webUser)
	require.NotNil(t, webUser.ResolvedLinks)
	require.Len(t, webUser.ResolvedLinks, 1)
	assert.Equal(t, sshAuthPath, webUser.ResolvedLinks[0].Peer)
	assert.NotEqual(t, sshAuthPath+".sshd", webUser.ResolvedLinks[0].Peer)

	// No chain entry is registered and no entry is marked for unfolding.
	assert.False(t, v.VisiblePaths[sshAuthPath+".sshd"])
	assert.False(t, v.Units[sshAuthPath].UnfoldChain)
}

// D-09: the edge source also resolves to its deepest visible ancestor — a
// link authored inside an expanded cluster starts at the visible subunit.
func TestGenerateC1View_SourceResolvesToVisibleSubunit(t *testing.T) {
	t.Parallel()

	v := view.GenerateC1View(expandedC1Model([]model.Link{{Peer: keycloakPath}}))
	require.NotNil(t, v)

	sshAuth := v.Units[sshAuthPath]
	require.NotNil(t, sshAuth)
	require.NotNil(t, sshAuth.ResolvedLinks)
	require.Len(t, sshAuth.ResolvedLinks, 1)
	assert.Equal(t, keycloakPath, sshAuth.ResolvedLinks[0].Peer)
}

// D-10: a link whose source and target are both visible inside the same
// expanded cluster renders as a within-cluster edge; D-08: no parent-level
// edge is synthesized for it.
func TestGenerateC1View_WithinClusterEdge(t *testing.T) {
	t.Parallel()

	v := view.GenerateC1View(expandedC1Model([]model.Link{{Peer: webAPIPath}}))
	require.NotNil(t, v)

	sshAuth := v.Units[sshAuthPath]
	require.NotNil(t, sshAuth)
	require.NotNil(t, sshAuth.ResolvedLinks)
	require.Len(t, sshAuth.ResolvedLinks, 1)
	assert.Equal(t, webAPIPath, sshAuth.ResolvedLinks[0].Peer)

	// D-08: the parent entry carries no edge for this link
	assert.Nil(t, v.Units[linuxSystemPath].ResolvedLinks)
}

// D-08: a link to a hidden grandchild produces ONLY the nearest-visible-unit
// edge — no redundant parent-level edge is added.
func TestGenerateC1View_NoRedundantParentEdge(t *testing.T) {
	t.Parallel()

	v := view.GenerateC1View(expandedC1Model(nil))
	require.NotNil(t, v)

	webUser := v.Units[webUserPath]
	require.NotNil(t, webUser)
	require.Len(t, webUser.ResolvedLinks, 1)
	assert.Equal(t, sshAuthPath, webUser.ResolvedLinks[0].Peer)
}

// D-11: box grouping units follow the SAME resolution rules as systems — no
// special-casing for TypeBox.
func TestGenerateC1View_BoxResolutionParity(t *testing.T) {
	t.Parallel()

	v := view.GenerateC1View(expandedC1BoxModel([]model.Link{
		{Peer: keycloakPath},
		{Peer: webAPIPath},
	}))
	require.NotNil(t, v)

	// Visible subunits exposed
	assert.Contains(t, v.Units, sshAuthPath)
	assert.True(t, v.VisiblePaths[sshAuthPath])

	// Target resolves to the visible child itself (D-07, AFE-01)
	webUser := v.Units[webUserPath]
	require.NotNil(t, webUser)
	require.NotNil(t, webUser.ResolvedLinks)
	require.Len(t, webUser.ResolvedLinks, 1)
	assert.Equal(t, sshAuthPath, webUser.ResolvedLinks[0].Peer)

	// Source resolves to the visible child (D-09)
	sshAuth := v.Units[sshAuthPath]
	require.NotNil(t, sshAuth)
	require.NotNil(t, sshAuth.ResolvedLinks)
	require.Len(t, sshAuth.ResolvedLinks, 2)
	assert.Equal(t, keycloakPath, sshAuth.ResolvedLinks[0].Peer)

	// Within-cluster edge recorded (D-10); no parent-level edge (D-08)
	assert.Equal(t, webAPIPath, sshAuth.ResolvedLinks[1].Peer)
	assert.Nil(t, v.Units[linuxSystemPath].ResolvedLinks)
}

// AFE-01 (owner directive 07.12.2026): a C1 link whose true target lies under
// a collapsed top-level ancestor resolves to the COLLAPSED ANCESTOR BOX — the
// nearest visible unit. The root renders expanded clusters only for
// author-declared expansions; CTX-02 deep-link chains are a C2/C3 contract
// (they keep the true-target semantics on the drill-down views).
func TestGenerateC1View_DeepLinkTargetResolvesToCollapsedAncestor(t *testing.T) {
	t.Parallel()

	m := deepLinkChainModel()

	v := view.GenerateC1View(m)
	require.NotNil(t, v)

	// (a) NO ancestor chain is registered — the nested units stay hidden
	require.NotContains(t, v.Units, "linuxSystem.sshAuth")
	require.NotContains(t, v.Units, "linuxSystem.sshAuth.sshd")
	assert.False(t, v.VisiblePaths["linuxSystem.sshAuth"])
	assert.False(t, v.VisiblePaths["linuxSystem.sshAuth.sshd"])

	// (b) the resolved link points at the collapsed ancestor box
	webApp := v.Units["webApp"]
	require.NotNil(t, webApp)
	require.NotNil(t, webApp.ResolvedLinks)
	require.Len(t, webApp.ResolvedLinks, 1)
	assert.Equal(t, "linuxSystem", webApp.ResolvedLinks[0].Peer)
	assert.NotEqual(t, "linuxSystem.sshAuth.sshd", webApp.ResolvedLinks[0].Peer)

	// (c) the collapsed ancestor keeps its containment affordance and never
	// gains the unfold marker
	linuxSystem := v.Units["linuxSystem"]
	require.NotNil(t, linuxSystem)
	assert.True(t, linuxSystem.HasSubunits, "the collapsed box keeps its [+] containment hint")
	assert.False(t, linuxSystem.UnfoldChain, "C1 never marks chain unfolding")
	assert.False(t, linuxSystem.IsExpanded, "the ancestor was NOT author-expanded")

	// (d) the view stays compact: exactly the two top-level units
	assert.Len(t, v.Units, 2)
}

// AFE-01, reporter's shape: an external ACTOR deep-linking into a collapsed
// system's nested unit (user -> server1.mgmt.gateway) resolves to the
// collapsed top-level box at C1 — no chain registration, no UnfoldChain, the
// box keeps its drill affordance for the C2 view where the true target lives.
func TestGenerateC1View_ActorDeepLinkResolvesToCollapsedBox(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Reporter Shape"},
		UnitOrder:  []string{"user", "server1"},
		Units: map[string]*model.Unit{
			"user": {
				Type: model.TypePerson,
				Name: "User",
				Links: []model.Link{
					{Peer: "server1.mgmt.gateway"},
				},
			},
			"server1": {
				Type:         model.TypeSystem,
				Name:         "Server 1",
				SubunitOrder: []string{"mgmt"},
				Subunits: map[string]*model.Unit{
					"mgmt": {
						Type:         model.TypeContainer,
						Name:         "Mgmt",
						SubunitOrder: []string{"gateway"},
						Subunits: map[string]*model.Unit{
							"gateway": {Type: model.TypeComponent, Name: "Gateway"},
						},
					},
				},
			},
		},
	}

	v := view.GenerateC1View(m)
	require.NotNil(t, v)

	// The deep link resolves to the collapsed top-level box.
	user := v.Units["user"]
	require.NotNil(t, user)
	require.NotNil(t, user.ResolvedLinks)
	require.Len(t, user.ResolvedLinks, 1)
	assert.Equal(t, "server1", user.ResolvedLinks[0].Peer)

	// Nothing under the collapsed ancestor is registered.
	assert.NotContains(t, v.Units, "server1.mgmt")
	assert.NotContains(t, v.Units, "server1.mgmt.gateway")
	assert.False(t, v.VisiblePaths["server1.mgmt"])
	assert.False(t, v.VisiblePaths["server1.mgmt.gateway"])

	// No entry carries the unfold marker; the box keeps its affordance.
	for path, entry := range v.Units {
		assert.False(t, entry.UnfoldChain, "entry %s must not gain UnfoldChain", path)
	}

	assert.True(t, v.Units["server1"].HasSubunits)
	assert.Len(t, v.Units, 2)
}

// CTX-02 boundary lock: links to external top-level peers keep today's
// boundary-node behavior — no chain entries, no UnfoldChain marking. After
// AFE-01 this generalizes: at C1 NO link ever chains (see
// TestGenerateC1View_DeepLinkTargetResolvesToCollapsedAncestor).
func TestGenerateC1View_ExternalLinkNoChain(t *testing.T) {
	t.Parallel()

	m := deepLinkChainModel()
	m.Units["webApp"].Links = []model.Link{{Peer: "externalSys"}}

	v := view.GenerateC1View(m)
	require.NotNil(t, v)

	// The external peer is added as today: a synthesized boundary node.
	require.Contains(t, v.Units, "externalSys")
	assert.True(t, v.Units["externalSys"].IsBoundary)
	assert.True(t, v.Units["externalSys"].IsExternal)

	// No chain entries: the nested units under the unlinked system stay hidden.
	assert.NotContains(t, v.Units, "linuxSystem.sshAuth")
	assert.NotContains(t, v.Units, "linuxSystem.sshAuth.sshd")
	assert.Len(t, v.Units, 3) // webApp, linuxSystem, externalSys

	// No entry gains the unfold marker.
	for path, entry := range v.Units {
		assert.False(t, entry.UnfoldChain, "entry %s must not gain UnfoldChain", path)
	}
}

// TestGenerateC2C3View_EdgesFallback verifies GEDGE-01: a unit without its
// own edges falls back to the global properties.edges so disabling splines
// affects every generated diagram; a unit-local edges still wins.
func TestGenerateC2C3View_EdgesFallback(t *testing.T) {
	t.Parallel()

	baseModel := func(unitEdges, globalEdges string) *parser.Model {
		m := &parser.Model{
			Properties: model.Properties{Name: "Test", Edges: globalEdges},
			Units: map[string]*model.Unit{
				"system": {
					Type:  model.TypeSystem,
					Name:  "System",
					Edges: unitEdges,
					Subunits: map[string]*model.Unit{
						"api": {Type: model.TypeContainer, Name: "API"},
					},
				},
				"store": {
					Type: model.TypeSystem,
					Name: "Store",
					Subunits: map[string]*model.Unit{
						"db": {Type: model.TypeContainerDb, Name: "DB"},
					},
				},
			},
		}

		return m
	}

	t.Run("C2 falls back to global when unit has none", func(t *testing.T) {
		t.Parallel()

		v := view.GenerateC2View(baseModel("", "straight"), "system")
		require.NotNil(t, v)
		assert.Equal(t, "straight", v.Edges)
	})

	t.Run("C2 unit edges win over global", func(t *testing.T) {
		t.Parallel()

		v := view.GenerateC2View(baseModel("ortho", "straight"), "system")
		require.NotNil(t, v)
		assert.Equal(t, "ortho", v.Edges)
	})

	t.Run("C3 falls back to global when unit has none", func(t *testing.T) {
		t.Parallel()

		m := baseModel("", "spline")
		v := view.GenerateC3View(m, "store.db")
		require.NotNil(t, v)
		assert.Equal(t, "spline", v.Edges)
	})

	t.Run("both empty yields empty", func(t *testing.T) {
		t.Parallel()

		v := view.GenerateC2View(baseModel("", ""), "system")
		require.NotNil(t, v)
		assert.Empty(t, v.Edges)
	})
}

// TestGenerateC2C3View_KindSurvivesResolution pins the RANK-02/KIND survival
// contract at view level: resolved links carry Kind (and Rank) through
// boundary resolution.
func TestGenerateC2C3View_KindSurvivesResolution(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Test"},
		Units: map[string]*model.Unit{
			"app": {
				Type:  model.TypeSystem,
				Name:  "App",
				Links: []model.Link{{Peer: "ext", Kind: model.KindRead, Rank: model.RankReverse}},
			},
			"ext": {Type: model.TypeSystemExternal, Name: "Ext"},
		},
	}

	v := view.GenerateC1View(m)
	require.NotNil(t, v)

	found := false

	for _, entry := range v.Units {
		for _, link := range entry.ResolvedLinks {
			if link.Kind == model.KindRead {
				found = true

				assert.Equal(t, model.RankReverse, link.Rank)
			}
		}
	}

	assert.True(t, found, "resolved link carries Kind and Rank")
}

// TestViewAncestorChainInvariant proves CTX-01 over the multilevel fixture:
// on EVERY non-expanded view (C1 plus every C2/C3 drill-down), every depicted
// element renders inside its complete chain of ancestor containers. For every
// path in View.VisiblePaths (deep-link chains) and every Units entry that is
// neither a boundary node nor external, every strict ancestor prefix that lies
// within the view's scope (strictly below the drilled-into root) must also be
// present in View.Units — the view-level definition of "renders inside its
// complete chain" once the recursive cluster builders (CTX-03) render nested
// entries as nested clusters.
//
// Boundary-node exclusion (RESEARCH scoping decision, T-37-10): entries with
// IsBoundary or IsExternal are deliberately top-level — their out-of-scope
// position IS their context. The invariant must not require ancestors for
// them.
//
// CTX-01 falls out of CTX-02 (deep-link ancestor chains) + CTX-03 (recursive
// clusters); if this invariant fails, a real nesting gap surfaced — fix the
// view code, not the test.
func TestViewAncestorChainInvariant(t *testing.T) {
	t.Parallel()

	m, err := parser.ParseFile(filepath.Join("..", "..", "cmd", "c4drill", "testdata", "multilevel.toml"))
	require.NoError(t, err, "parse multilevel fixture")
	require.NotEmpty(t, m.UnitOrder, "parsed fixture captures definition order")

	// Enumerate every non-expanded view exactly like the CLI does
	// (collectExpandedPaths + isC2Path): C1, then a C2 view for every
	// top-level unit with subunits and a C3 view for every nested unit with
	// subunits, in definition order.
	views := enumerateNonExpandedViews(m)

	require.Len(t, views, 17, "C1 + C2(mainSystem) + 15 C3 drill-downs for the 4-level fixture")

	for path, v := range views {
		label := path
		if label == "" {
			label = "C1"
		}

		require.NotNil(t, v, "%s view must generate", label)

		assertAncestorChainInvariant(t, v, label)
	}
}

// enumerateNonExpandedViews generates the C1 view plus a C2/C3 view for every
// unit with subunits — the non-expanded view set the CLI walks — keyed by
// drill path ("" for C1).
func enumerateNonExpandedViews(m *parser.Model) map[string]*view.View {
	views := map[string]*view.View{"": view.GenerateC1View(m)}

	for _, name := range m.UnitOrder {
		if unit := m.Units[name]; unit != nil {
			walkSubunitViews(views, m, name, unit, 1)
		}
	}

	return views
}

// walkSubunitViews generates a C2 view for a top-level unit with subunits and
// a C3 view for deeper ones, recursing into every subunit with children.
func walkSubunitViews(views map[string]*view.View, m *parser.Model, parentPath string, unit *model.Unit, depth int) {
	if len(unit.Subunits) == 0 {
		return
	}

	if depth == 1 {
		views[parentPath] = view.GenerateC2View(m, parentPath)
	} else {
		views[parentPath] = view.GenerateC3View(m, parentPath)
	}

	for _, subName := range subunitOrderForTest(unit) {
		if sub := unit.Subunits[subName]; sub != nil {
			walkSubunitViews(views, m, parentPath+"."+subName, sub, depth+1)
		}
	}
}

// assertAncestorChainInvariant pins CTX-01 on one view: every depicted
// in-scope element must render inside each of its in-scope strict ancestors.
func assertAncestorChainInvariant(t *testing.T, v *view.View, label string) {
	t.Helper()

	// Depicted in-scope paths: every VisiblePaths entry (deep-link chains)
	// plus every Units entry that is neither boundary nor external.
	depicted := make(map[string]bool, len(v.Units))

	for p := range v.VisiblePaths {
		depicted[p] = true
	}

	for p, entry := range v.Units {
		if entry != nil && !entry.IsBoundary && !entry.IsExternal {
			depicted[p] = true
		}
	}

	for p := range depicted {
		// Walk strict ancestor prefixes shallowest-first via LastIndex
		// segmentation (top-level paths have no dot and impose nothing).
		for idx := strings.LastIndex(p, "."); idx > 0; idx = strings.LastIndex(p[:idx], ".") {
			ancestor := p[:idx]

			// Only prefixes strictly below the view root are required:
			// the drilled-into root itself (and its own ancestors) is the
			// container the view opens, not an entry of it. In C1
			// (ExpandedUnit empty) every prefix is in scope.
			if v.ExpandedUnit != "" && !strings.HasPrefix(ancestor, v.ExpandedUnit+".") {
				continue
			}

			assert.Contains(t, v.Units, ancestor,
				"%s view: depicted element %q must render inside its ancestor %q (CTX-01)",
				label, p, ancestor)
		}
	}
}

// subunitOrderForTest returns the unit's subunit iteration order: SubunitOrder
// when captured, otherwise a fallback over map keys (test-model parity with
// scope.go's subunitOrderOf, which is unexported).
func subunitOrderForTest(unit *model.Unit) []string {
	if len(unit.SubunitOrder) > 0 {
		return unit.SubunitOrder
	}

	names := make([]string, 0, len(unit.Subunits))

	for name := range unit.Subunits {
		names = append(names, name)
	}

	return names
}

// TestGenerateC3View_DeepLinkTargetsAttachAtTrueUnit pins the nesting-context
// contract ("deep links keep their target") on the C3 boundary view: a link
// aimed at a deeply nested unit that the view DEPICTS (inside an unfolded
// container cluster) terminates at the true target — the recorded mirror
// lands on the true owner's entry, not on the aggregated ancestor, and the
// chain registers order-independently (upfront, not as a side effect of
// whichever link happens to be walked first).
func TestGenerateC3View_DeepLinkTargetsAttachAtTrueUnit(t *testing.T) {
	t.Parallel()

	m := &parser.Model{
		Properties: model.Properties{Name: "Deep Link C3"},
		UnitOrder:  []string{"actors", "sys"},
		Units: map[string]*model.Unit{
			"actors": {
				Type: model.TypePersonExternal,
				Name:  "Actors",
				Links: []model.Link{{Peer: "sys.edge.gateway.router"}},
			},
			"sys": {
				Type:          model.TypeSystem,
				Name:          "Sys",
				SubunitOrder:  []string{"webui", "edge", "audit"},
				Subunits: map[string]*model.Unit{
					"webui": {
						Type: model.TypeContainer,
						Name: "WebUI",
						Links: []model.Link{
							{Peer: "sys.edge.gateway.router", Technology: "HTTPS"},
						},
					},
					"edge": {
						Type:         model.TypeBox,
						Name:         "Edge",
						SubunitOrder: []string{"gateway"},
						Subunits: map[string]*model.Unit{
							"gateway": {
								Type:         model.TypeContainer,
								Name:         "GW",
								SubunitOrder: []string{"router"},
								Subunits: map[string]*model.Unit{
									"router": {
										Type: model.TypeComponent,
										Name: "Router",
										Links: []model.Link{
											{Peer: "sys.audit"},
										},
									},
								},
							},
						},
					},
					"audit": {Type: model.TypeContainer, Name: "Audit"},
				},
			},
		},
	}

	// Validator-synthesized mirrors (as the CLI pipeline provides): the
	// incoming links on router drive the boundary-edge recording.
	for _, peer := range []string{"actors", "sys.webui"} {
		m.Units["sys"].Subunits["edge"].Subunits["gateway"].Subunits["router"].LinksFrom = append(
			m.Units["sys"].Subunits["edge"].Subunits["gateway"].Subunits["router"].LinksFrom,
			model.Link{Peer: peer, Mirror: true},
		)
	}

	v := view.GenerateC3View(m, "sys.edge")
	require.NotNil(t, v)

	// The deep-link chain registered the true target as a depicted entry.
	require.Contains(t, v.Units, "sys.edge.gateway.router",
		"the deep-link chain must register the true target (order-independent)")

	// The incoming links from actors/webui attach at the TRUE target entry,
	// not at the aggregated gateway — the arrows terminate at Router.
	router := v.Units["sys.edge.gateway.router"]
	peers := make([]string, 0, len(router.ResolvedLinksFrom))

	for _, l := range router.ResolvedLinksFrom {
		peers = append(peers, l.Peer)
	}

	assert.Contains(t, peers, "actors", "actors link terminates at Router")
	assert.Contains(t, peers, "sys.webui", "webui link terminates at Router")

	gateway := v.Units["sys.edge.gateway"]
	for _, l := range gateway.ResolvedLinksFrom {
		assert.NotContains(t, []string{"actors", "sys.webui"}, l.Peer,
			"no aggregated stand-in edge when the true target is depicted")
	}
}
