package service

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/agent"
	"github.com/Tencent/WeKnora/internal/agent/collaboration"
	"github.com/Tencent/WeKnora/internal/agent/tools"
	"github.com/Tencent/WeKnora/internal/sandbox"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/require"
)

type auditFileStore struct {
	stubSessionFileStore
	session, path string
	reads         int
}

func (s *auditFileStore) ReadSessionFile(_ context.Context, session, path string) ([]byte, error) {
	s.session, s.path, s.reads = session, path, s.reads+1
	return []byte("package project\n"), nil
}

func (s *auditFileStore) StatSessionFile(_ context.Context, session, path string) (*sandbox.RemoteStatEntry, error) {
	s.session, s.path = session, path
	return &sandbox.RemoteStatEntry{Type: sandbox.RemoteEntryFile, Size: 16}, nil
}

func TestCodeAuditorBuiltinIsSelectableAndReadOnly(t *testing.T) {
	require.NoError(t, types.LoadBuiltinAgentsConfig(filepath.Join("..", "..", "..", "config")))
	auditor := types.GetBuiltinAgent(types.BuiltinCodeAuditorID, 7)
	require.NotNil(t, auditor)
	require.Contains(t, types.GetBuiltinAgentIDs(), auditor.ID)
	require.Equal(t, "code_auditor", auditor.Config.SystemPromptID)
	require.Equal(t, "none", auditor.Config.MCPSelectionMode)
	model := &fakeAgentChatModel{}
	svc := &agentService{sandboxResolver: stubSandboxResolver{mgr: &capableManager{
		typ: sandbox.SandboxTypeCube, shell: &stubShellExecutor{}, files: &auditFileStore{},
	}}}
	ctx := context.WithValue(t.Context(), types.TenantIDContextKey, uint64(7))
	engine, err := svc.CreateAgentEngine(ctx, &types.AgentConfig{
		CodeAuditMode: true, SandboxConfigID: "cfg", SkillsEnabled: true,
		AllowedTools: []string{"thinking"},
	}, model, nil, nil, "audit", "audit-message")
	require.NoError(t, err)
	_, err = engine.Execute(ctx, "audit", "audit-message", "Review this project's changed code", nil)
	require.NoError(t, err)
	require.Contains(t, model.lastToolNames, tools.ToolReadFile)
	require.Contains(t, model.lastToolNames, tools.ToolListSandboxFiles)
	for _, name := range []string{tools.ToolShellExec, tools.ToolShellExecAsync, tools.ToolWriteSandboxFile,
		tools.ToolEditSandboxFile, "spawn_agent", tools.ToolCallMCPTool} {
		require.NotContains(t, model.lastToolNames, name)
	}
}

func TestCodeAuditFilesUseOnlyAuthorizedParentProject(t *testing.T) {
	store := &auditFileStore{}
	allowed := true
	source := &codeAuditFiles{source: store, parentID: "parent", layout: sandbox.RemoteWorkspaceLayout(),
		authorize: func(context.Context) error {
			if !allowed {
				return errors.New("review is no longer authorized")
			}
			return nil
		}}
	_, err := source.ReadSessionFile(t.Context(), "model-supplied-session", "src/main.go")
	require.NoError(t, err)
	require.Equal(t, "parent", store.session)
	require.Equal(t, "/workspace/src/main.go", store.path)
	for _, path := range []string{"../private.go", "/etc/passwd", "/workspace-other/main.go"} {
		_, err = source.ReadSessionFile(t.Context(), "other", path)
		require.Error(t, err, path)
	}
	allowed = false
	_, err = source.ReadSessionFile(t.Context(), "parent", "src/main.go")
	require.Error(t, err)
	require.Equal(t, 1, store.reads, "out-of-scope reads must never reach the provider")
}

func TestDelegatedCodeAuditorReadsParentAndLosesAccessWhenCancelled(t *testing.T) {
	s, _, _, ctx := collaborationService(t)
	scope := collaboration.Scope{TenantID: 7, UserID: "u", SessionID: "parent", ID: "answer"}
	b, err := s.Runtime.AcquireParent(ctx, scope)
	require.NoError(t, err)
	require.NoError(t, s.db.Table("sessions").Create(map[string]any{"id": "parent", "tenant_id": 7, "user_id": "u"}).Error)
	_, err = s.Runtime.Spawn(ctx, scope, "review", "code_audit", types.BuiltinCodeAuditorID, "{}", "Review src/main.go")
	require.NoError(t, err)
	var work collaboration.Work
	require.NoError(t, s.Runtime.Store.Change(b.Context(ctx), scope, func(g *collaboration.Group) error {
		m := g.Members[0]
		m.Runs[0].State, m.Runs[0].Owner, m.Runs[0].Lease = "running", "reviewer", time.Now().Add(time.Minute)
		work = collaboration.Work{Scope: scope, Member: *m, Run: *m.Runs[0]}
		return nil
	}))
	childCtx := collaboration.WithBinding(ctx, &collaboration.Binding{Runtime: s.Runtime, Scope: scope, Child: &work})
	store := &auditFileStore{}
	svc := &agentService{db: s.db, sandboxResolver: stubSandboxResolver{mgr: &capableManager{
		typ: sandbox.SandboxTypeCube, files: store,
	}}}
	registry := tools.NewToolRegistry()
	cfg := &types.AgentConfig{CodeAuditMode: true, SandboxConfigID: "cfg"}
	svc.registerSandboxFileTools(childCtx, registry, work.Member.SessionID, cfg, tools.HostApprovals{})
	require.Empty(t, registry.ListTools(), "do not bind the auditor to a fresh child workspace")
	engine := agent.NewAgentEngine(cfg, &fakeAgentChatModel{}, registry, nil, nil, nil, work.Member.SessionID, "")
	require.NotNil(t, engine)
	require.NoError(t, svc.configureCodeAuditScope(childCtx, engine, registry, cfg))
	readCtx := tools.WithToolExecContext(childCtx, &tools.ToolExecContext{SessionID: work.Member.SessionID})
	result, err := registry.ExecuteTool(readCtx, tools.ToolReadFile, json.RawMessage(`{"path":"src/main.go"}`))
	require.NoError(t, err)
	require.True(t, result.Success, "%+v", result)
	require.Equal(t, "parent", store.session)
	require.Equal(t, "/workspace/src/main.go", store.path)
	require.NoError(t, s.db.Where("id = ?", "parent").Delete(&types.Session{}).Error)
	result, err = registry.ExecuteTool(readCtx, tools.ToolReadFile, json.RawMessage(`{"path":"src/other.go"}`))
	require.NoError(t, err)
	require.False(t, result.Success, "a removed parent project must immediately become unreadable")
	require.NoError(t, s.Runtime.Cancel(ctx, scope))
	result, err = registry.ExecuteTool(readCtx, tools.ToolReadFile, json.RawMessage(`{"path":"src/other.go"}`))
	require.NoError(t, err)
	require.False(t, result.Success)
	require.Equal(t, 1, store.reads)
}

func TestCodeAuditorDelegationKeepsReviewProfileAndParentEnvironment(t *testing.T) {
	s, agents, _, ctx := collaborationService(t)
	agents.agent.ID, agents.agent.IsBuiltin = types.BuiltinCodeAuditorID, true
	agents.agent.Config.SystemPromptID = "code_auditor"
	ctx = context.WithValue(ctx, childSourceKey{}, childSource{ModelID: "parent-model", SandboxConfigID: "pinned-cfg"})
	registry := tools.NewToolRegistry()
	require.NoError(t, s.attach(ctx, &agent.AgentEngine{}, registry, &types.AgentConfig{
		SandboxConfigID: "configured-cfg", AssistantAccess: types.AssistantAccessAutoWrite,
	}, "parent", "parent-answer"))
	callCtx := tools.WithToolExecContext(ctx, &tools.ToolExecContext{ToolCallID: "review", AssistantMessageID: "parent-answer"})
	result, err := registry.ExecuteTool(callCtx, "spawn_agent", json.RawMessage(
		`{"agent_id":"builtin-code-auditor","task_name":"code_audit","message":"Review src/main.go"}`))
	require.NoError(t, err)
	require.True(t, result.Success, "%+v", result)
	g, err := s.Runtime.Store.Read(ctx, collaboration.Scope{TenantID: 7, UserID: "u", SessionID: "parent", ID: "parent-answer"})
	require.NoError(t, err)
	require.Len(t, g.Members, 1)
	var saved delegatedConfig
	require.NoError(t, json.Unmarshal([]byte(g.Members[0].ConfigJSON), &saved))
	require.Equal(t, "code_auditor", saved.Agent.Config.SystemPromptID)
	require.Equal(t, "parent-model", saved.Agent.Config.ModelID)
	require.Equal(t, "pinned-cfg", saved.Agent.Config.SandboxConfigID)
	require.Equal(t, types.AssistantAccessReadOnly, saved.Access)
}
