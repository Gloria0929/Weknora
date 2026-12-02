package agent

import (
	"context"
	"testing"

	"github.com/Tencent/WeKnora/internal/agent/skills"
	agenttools "github.com/Tencent/WeKnora/internal/agent/tools"
	"github.com/Tencent/WeKnora/internal/event"
	"github.com/Tencent/WeKnora/internal/sandbox"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/require"
)

func skillWorkflowEngine(t *testing.T, model *mockChat) *AgentEngine {
	t.Helper()
	manager := skills.NewManager(&skills.ManagerConfig{Enabled: true}, sandbox.NewDisabledManager()).
		WithTenantSource(skills.NewTenantSkillSource([]*types.TenantSkillEntity{
			{Name: "unslop", Description: "Polish user interfaces", Instructions: "Inspect the interface.", Status: types.SkillStatusReady, Enabled: true},
			{Name: "diagnosing-bugs", Description: "Diagnose defects", Instructions: "Build a reproducible diagnosis.", Status: types.SkillStatusReady, Enabled: true},
		}, nil))
	require.NoError(t, manager.Initialize(t.Context()))
	engine := newTestEngine(t, model)
	engine.SetSkillsManager(manager)
	engine.toolRegistry = agenttools.NewToolRegistry()
	engine.toolRegistry.RegisterTool(agenttools.NewReadFileTool(nil).WithSkills(manager, false))
	engine.toolRegistry.RegisterTool(newCountingTool("thinking"))
	return engine
}

func TestSkillWorkflowAnnouncesNewlyReadSkillsDuringExecution(t *testing.T) {
	call := func(id, name, args string) types.LLMToolCall {
		return types.LLMToolCall{ID: id, Function: types.FunctionCall{Name: name, Arguments: args}}
	}
	const uiUpdate = "我会使用「unslop」技能检查界面的视觉问题。"
	const debugUpdate = "我会使用「diagnosing-bugs」技能建立复现并定位缺陷。"
	model := &mockChat{responses: []mockResponse{
		{chunks: []types.StreamResponse{{Done: true, FinishReason: "tool_calls", ToolCalls: []types.LLMToolCall{
			call("ui", "read_file", `{"path":"skill://unslop/SKILL.md"}`),
		}}}},
		{chunks: []types.StreamResponse{{Content: uiUpdate, Done: true, FinishReason: "tool_calls", ToolCalls: []types.LLMToolCall{
			call("debug", "read_file", `{"path":"skill://diagnosing-bugs/SKILL.md"}`),
		}}}},
		{chunks: []types.StreamResponse{{Content: debugUpdate, Done: true, FinishReason: "tool_calls", ToolCalls: []types.LLMToolCall{
			call("work", "thinking", `{}`),
		}}}},
		{chunks: []types.StreamResponse{{Content: "检查完成。", Done: true, FinishReason: "stop"}}},
	}}
	engine := skillWorkflowEngine(t, model)
	engine.SetPinnedMentions(nil, []*PinnedSkillInfo{{Name: "unslop"}})
	var progress []string
	engine.eventBus.On(event.EventAgentProgress, func(_ context.Context, evt event.Event) error {
		progress = append(progress, evt.Data.(event.AgentProgressData).Content)
		return nil
	})
	state, err := engine.Execute(t.Context(), "session", "message", "检查界面，然后定位报错", nil)
	require.NoError(t, err)
	require.True(t, state.IsComplete)
	require.Len(t, model.opts, 4, "skill reminders must not add a separate model call")
	require.Contains(t, model.opts[0].RuntimeNotice, `"type":"skill_selection"`)
	require.Contains(t, model.opts[1].RuntimeNotice, `"skills":["unslop"]`)
	require.Contains(t, model.opts[2].RuntimeNotice, `"skills":["diagnosing-bugs"]`)
	require.Contains(t, model.opts[2].RuntimeNotice, "brief user-facing progress update")
	require.NotContains(t, model.opts[2].RuntimeNotice, "unslop")
	require.Empty(t, model.opts[3].RuntimeNotice)
	require.Equal(t, uiUpdate, state.RoundSteps[1].Progress)
	require.Equal(t, debugUpdate, state.RoundSteps[2].Progress)
	require.Equal(t, []string{uiUpdate, debugUpdate}, progress)
	require.Equal(t, "检查完成。", state.FinalAnswer)
}

func TestSkillWorkflowOnlyAnnouncesNewSuccessfulManifestReads(t *testing.T) {
	read := func(path string, success bool) types.ToolCall {
		return types.ToolCall{Name: "read_file", Args: map[string]any{"path": path}, Result: &types.ToolResult{Success: success}}
	}
	manifest := read("skill://diagnosing-bugs/SKILL.md", true)
	proxy := manifest
	proxy.Target = &types.ToolCallTarget{Name: "read_file"}
	for _, tc := range []struct {
		name  string
		steps []types.AgentStep
		want  bool
	}{
		{name: "first successful read", steps: []types.AgentStep{{ToolCalls: []types.ToolCall{manifest}}}, want: true},
		{name: "failed read", steps: []types.AgentStep{{ToolCalls: []types.ToolCall{read("skill://diagnosing-bugs/SKILL.md", false)}}}},
		{name: "workspace file", steps: []types.AgentStep{{ToolCalls: []types.ToolCall{read("/workspace/SKILL.md", true)}}}},
		{name: "bundled reference", steps: []types.AgentStep{{ToolCalls: []types.ToolCall{read("skill://diagnosing-bugs/reference.md", true)}}}},
		{name: "unavailable skill", steps: []types.AgentStep{{ToolCalls: []types.ToolCall{read("skill://unavailable/SKILL.md", true)}}}},
		{name: "proxy is not the native reader", steps: []types.AgentStep{{ToolCalls: []types.ToolCall{proxy}}}},
		{name: "continuation read", steps: []types.AgentStep{{ToolCalls: []types.ToolCall{manifest}}, {ToolCalls: []types.ToolCall{manifest}}}},
		{name: "read in earlier round", steps: []types.AgentStep{{ToolCalls: []types.ToolCall{manifest}}, {}}},
		{name: "retry after failure", steps: []types.AgentStep{{ToolCalls: []types.ToolCall{read("skill://diagnosing-bugs/SKILL.md", false)}}, {ToolCalls: []types.ToolCall{manifest}}}, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := skillWorkflowEngine(t, &mockChat{})
			notice := engine.skillWorkflowNotice(t.Context(), &types.AgentState{CurrentRound: len(tc.steps), RoundSteps: tc.steps})
			if tc.want {
				require.Contains(t, notice, `"skills":["diagnosing-bugs"]`)
			} else {
				require.Empty(t, notice)
			}
		})
	}
}

func TestSkillWorkflowFollowsAvailableCapabilities(t *testing.T) {
	state := &types.AgentState{}
	engine := newTestEngine(t, &mockChat{})
	require.Empty(t, engine.skillWorkflowNotice(t.Context(), state))
	engine = skillWorkflowEngine(t, &mockChat{})
	engine.toolRegistry.RestrictTools([]string{"thinking"})
	require.Empty(t, engine.skillWorkflowNotice(t.Context(), state), "skills must be readable before suggesting their use")
	engine = skillWorkflowEngine(t, &mockChat{})
	engine.config.EnableSkillInstallMode(types.BuiltinSkillInstallerID, "/skills/demo")
	require.Empty(t, engine.skillWorkflowNotice(t.Context(), state), "installation must not execute the end-user skill workflow")
}
