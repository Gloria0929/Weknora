package service

import (
	"context"
	"os"
	"strconv"
	"testing"

	"github.com/Tencent/WeKnora/internal/sandbox"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestResolvePerRequestMCPScope_SelectedIntersection(t *testing.T) {
	effective, mode := resolvePerRequestMCPScope(
		[]string{"mcp-b", "mcp-c"},
		[]string{"mcp-a", "mcp-b"},
		"selected",
		false,
	)
	assert.Equal(t, "selected", mode)
	assert.Equal(t, []string{"mcp-b"}, effective)
}

func TestResolvePerRequestMCPScope_SelectedRejectsOutsidePreset(t *testing.T) {
	effective, mode := resolvePerRequestMCPScope(
		[]string{"mcp-x"},
		[]string{"mcp-a"},
		"selected",
		false,
	)
	assert.Empty(t, effective)
	assert.Equal(t, "selected", mode)
}

func TestResolvePerRequestMCPScope_NoneRejectsMention(t *testing.T) {
	effective, mode := resolvePerRequestMCPScope(
		[]string{"mcp-iwiki"},
		nil,
		"none",
		false,
	)
	assert.Empty(t, effective)
	assert.Equal(t, "none", mode)
}

func TestResolvePerRequestMCPScope_SharedAgentBlocksOutsidePreset(t *testing.T) {
	effective, mode := resolvePerRequestMCPScope(
		[]string{"mcp-x"},
		[]string{"mcp-a"},
		"all",
		true,
	)
	assert.Empty(t, effective)
	assert.Equal(t, "all", mode)
}

func TestResolvePerRequestMCPScope_SharedAgentAllowsPreset(t *testing.T) {
	effective, mode := resolvePerRequestMCPScope(
		[]string{"mcp-a", "mcp-x"},
		[]string{"mcp-a", "mcp-b"},
		"all",
		true,
	)
	assert.Equal(t, "selected", mode)
	assert.Equal(t, []string{"mcp-a"}, effective)
}

func TestApplyPerRequestMCPScope_SelectedPinsWithoutNarrowing(t *testing.T) {
	cfg := &types.AgentConfig{MCPSelectionMode: "selected", MCPServices: []string{"mcp-a", "mcp-b"}}
	applyPerRequestMCPScope(context.Background(), cfg, []string{"mcp-a", "mcp-b"}, false, []string{"mcp-b"})
	assert.Equal(t, "selected", cfg.MCPSelectionMode)
	assert.Equal(t, []string{"mcp-a", "mcp-b"}, cfg.MCPServices)
	assert.Equal(t, []string{"mcp-b"}, cfg.PinnedMCPServiceIDs)
}

func TestApplyPerRequestMCPScope_NoneIgnoresMentionAndDoesNotPin(t *testing.T) {
	cfg := &types.AgentConfig{MCPSelectionMode: "none", MCPServices: []string{"mcp-a"}}
	applyPerRequestMCPScope(context.Background(), cfg, []string{"mcp-a"}, false, []string{"mcp-a"})
	assert.Equal(t, "none", cfg.MCPSelectionMode)
	assert.Empty(t, cfg.PinnedMCPServiceIDs)
}

func TestApplyPerRequestSkillScope_SelectedPinsMentionedAndKeepsAllowed(t *testing.T) {
	cfg := &types.AgentConfig{SkillsEnabled: true, AllowedSkills: []string{"a", "b"}}
	applyPerRequestSkillScope(context.Background(), cfg, "selected", []string{"a"})
	assert.True(t, cfg.SkillsEnabled)
	// Allow-gate is not narrowed: a prompt-mandated skill the user did not
	// @mention (b) must remain callable.
	assert.Equal(t, []string{"a", "b"}, cfg.AllowedSkills)
	assert.Equal(t, []string{"a"}, cfg.PinnedSkillNames)
}

func TestApplyPerRequestSkillScope_SelectedMentionOutsideAllowedIsNotPinned(t *testing.T) {
	cfg := &types.AgentConfig{SkillsEnabled: true, AllowedSkills: []string{"a", "b"}}
	applyPerRequestSkillScope(context.Background(), cfg, "selected", []string{"c"})
	// Skills stay enabled (no narrowing-to-empty disable); the out-of-scope
	// mention is simply not pinned.
	assert.True(t, cfg.SkillsEnabled)
	assert.Equal(t, []string{"a", "b"}, cfg.AllowedSkills)
	assert.Empty(t, cfg.PinnedSkillNames)
}

func TestApplyPerRequestSkillScope_AllPinsMentionedWithoutNarrowingGate(t *testing.T) {
	cfg := &types.AgentConfig{SkillsEnabled: true}
	applyPerRequestSkillScope(context.Background(), cfg, "all", []string{"analysis", "analysis"})
	assert.True(t, cfg.SkillsEnabled)
	// "all" mode keeps AllowedSkills empty (= all allowed); it does not narrow
	// to only the mentioned set, so other skills the agent needs stay callable.
	assert.Empty(t, cfg.AllowedSkills)
	assert.Equal(t, []string{"analysis"}, cfg.PinnedSkillNames)
}

func TestApplyPerRequestSkillScope_NoneIgnores(t *testing.T) {
	cfg := &types.AgentConfig{SkillsEnabled: true, AllowedSkills: []string{"a"}}
	applyPerRequestSkillScope(context.Background(), cfg, "none", []string{"a"})
	assert.Empty(t, cfg.PinnedSkillNames)
}

func TestConfigureSkillsFromAgentDoesNotLoadHostPreloadedDir(t *testing.T) {
	svc := &sessionService{}
	cfg := &types.AgentConfig{}
	svc.configureSkillsFromAgent(context.Background(), cfg, &types.CustomAgent{
		Config: types.CustomAgentConfig{
			SandboxConfigID:     "cfg-1",
			SkillsSelectionMode: "all",
		},
	})
	assert.True(t, cfg.SkillsEnabled)
	assert.Equal(t, "cfg-1", cfg.SandboxConfigID)
	assert.Empty(t, cfg.SkillDirs,
		"a host skill directory is not what the sandbox image carries")
}

// The unified workspace activates smart reasoning for code/build tasks, not
// the legacy coding assistant. Exercise both YAML defaults and persisted rows
// through the same normalization and runtime skill gate used on requests.
func TestWorkspaceAgentsOfferSkillsWithoutMentions(t *testing.T) {
	data, err := os.ReadFile("../../../config/builtin_agents.yaml")
	require.NoError(t, err)
	var file struct {
		Agents []types.BuiltinAgentEntry `yaml:"builtin_agents"`
	}
	require.NoError(t, yaml.Unmarshal(data, &file))
	defaults := make(map[string]types.CustomAgentConfig)
	for _, entry := range file.Agents {
		defaults[entry.ID] = entry.Config
	}
	for _, id := range []string{types.BuiltinSmartReasoningID, types.BuiltinCodingAssistantID} {
		for _, persisted := range []bool{false, true} {
			t.Run(id+"/persisted="+strconv.FormatBool(persisted), func(t *testing.T) {
				config, ok := defaults[id]
				require.True(t, ok)
				if persisted {
					// Older saved agents predate the skill selection default.
					config.SkillsSelectionMode = ""
				}
				agent := &types.CustomAgent{ID: id, Config: config}
				agent.EnsureDefaults()
				cfg := &types.AgentConfig{}
				(&sessionService{}).configureSkillsFromAgent(context.Background(), cfg, agent)
				applyPerRequestSkillScope(context.Background(), cfg, agent.Config.SkillsSelectionMode, nil)
				require.True(t, cfg.SkillsEnabled, "workspace skills must be available without @mentions")
				require.Empty(t, cfg.AllowedSkills)
				require.Empty(t, cfg.PinnedSkillNames)
				cfg.SandboxConfigID = "cfg-remote"
				cfg.TenantSkills = []*types.TenantSkillEntity{{
					ID: "sk-1", TenantID: 7, SandboxConfigID: "cfg-remote",
					Name: "frontend-design", Description: "Build frontend interfaces",
					Status: types.SkillStatusReady, Enabled: true,
				}}
				model := &fakeAgentChatModel{}
				svc := &agentService{sandboxResolver: stubSandboxResolver{mgr: &capableManager{
					typ: sandbox.SandboxTypeCube, shell: &stubShellExecutor{}, files: stubSessionFileStore{},
				}}}
				ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(7))
				engine, err := svc.CreateAgentEngine(ctx, cfg, model, nil, nil, "session", "message")
				require.NoError(t, err)
				_, err = engine.Execute(ctx, "session", "message", "Build a frontend interface", nil)
				require.NoError(t, err)
				require.Contains(t, model.lastToolNames, "read_file")
				require.Contains(t, model.lastSystemPrompt, "skill://frontend-design/SKILL.md")
				require.Contains(t, model.lastSystemPrompt, "Do not wait for the user to select or @mention a matching skill")
			})
		}
	}
}
