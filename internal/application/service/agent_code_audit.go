package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/Tencent/WeKnora/internal/agent"
	"github.com/Tencent/WeKnora/internal/agent/collaboration"
	"github.com/Tencent/WeKnora/internal/agent/tools"
	"github.com/Tencent/WeKnora/internal/sandbox"
	"github.com/Tencent/WeKnora/internal/types"
)

// codeAuditFiles grants inspection of exactly the delegating project's root.
// The parent session comes from the runtime binding, never tool arguments.
// Deliberately implements no write or shell interfaces.
type codeAuditFiles struct {
	source    tools.SandboxFileSource
	parentID  string
	layout    sandbox.WorkspaceLayout
	authorize func(context.Context) error
}

func (s *codeAuditFiles) SessionWorkspaceLayout(context.Context, string) (sandbox.WorkspaceLayout, error) {
	return s.layout, nil
}

func (s *codeAuditFiles) checkedPath(ctx context.Context, p string) (string, error) {
	if err := s.authorize(ctx); err != nil {
		return "", err
	}
	clean := sandbox.ResolveWorkspacePathIn(s.layout, p)
	root := strings.TrimRight(s.layout.Root, "/")
	if root == "" || (clean != root && !strings.HasPrefix(clean, root+"/")) {
		return "", fmt.Errorf("code audit files must stay inside the reviewed project")
	}
	return clean, nil
}

func (s *codeAuditFiles) ListSessionFiles(ctx context.Context, _ string, dir string) ([]sandbox.RemoteDirEntry, error) {
	p, err := s.checkedPath(ctx, dir)
	if err != nil {
		return nil, err
	}
	return s.source.ListSessionFiles(ctx, s.parentID, p)
}

func (s *codeAuditFiles) StatSessionFile(ctx context.Context, _ string, path string) (*sandbox.RemoteStatEntry, error) {
	p, err := s.checkedPath(ctx, path)
	if err != nil {
		return nil, err
	}
	return s.source.StatSessionFile(ctx, s.parentID, p)
}

func (s *codeAuditFiles) ReadSessionFile(ctx context.Context, _ string, path string) ([]byte, error) {
	p, err := s.checkedPath(ctx, path)
	if err != nil {
		return nil, err
	}
	return s.source.ReadSessionFile(ctx, s.parentID, p)
}

func (s *agentService) configureCodeAuditScope(
	ctx context.Context, engine *agent.AgentEngine, registry *tools.ToolRegistry, cfg *types.AgentConfig,
) error {
	if !cfg.CodeAuditMode {
		return nil
	}
	// Apply after every capability has registered, including saved MCPs and
	// collaboration, so an edited template cannot turn an auditor into a writer.
	registry.RestrictTools([]string{
		tools.ToolThinking, tools.ToolReadFile, tools.ToolListSandboxFiles,
		tools.ToolSearchKnowledge, tools.ToolReadDocument, tools.ToolListDocuments,
		tools.ToolWebSearch, tools.ToolWebFetch, "send_message",
	})
	b := collaboration.FromContext(ctx)
	if b == nil || b.Child == nil || b.Child.Member.AgentID != types.BuiltinCodeAuditorID {
		return nil // A directly opened auditor inspects its own authorized project.
	}
	manager, err := s.resolveWorkspaceSandbox(ctx, b.Scope.SessionID, cfg)
	if err != nil {
		return fmt.Errorf("resolve code audit project: %w", err)
	}
	store := sessionSandboxFileStore(manager)
	if store == nil {
		return nil // Inline code in the assignment can still be reviewed.
	}
	layout := sessionWorkspaceLayout(ctx, b.Scope.SessionID, manager, nil, s.hostSandbox, cfg.SandboxConfigID)
	if !layout.HasRoot() {
		return fmt.Errorf("code audit project is unavailable")
	}
	source := &codeAuditFiles{source: store, parentID: b.Scope.SessionID, layout: layout,
		authorize: func(ctx context.Context) error {
			if err := b.Runtime.CheckOwner(ctx, *b.Child); err != nil {
				return err
			}
			if s.db == nil {
				return fmt.Errorf("code audit project ownership cannot be verified")
			}
			var count int64
			if err := s.db.WithContext(ctx).Table("sessions").Where(
				"id = ? AND tenant_id = ? AND user_id = ? AND deleted_at IS NULL",
				b.Scope.SessionID, b.Scope.TenantID, b.Scope.UserID,
			).Count(&count).Error; err != nil {
				return err
			}
			if count != 1 {
				return fmt.Errorf("code audit project is unavailable")
			}
			return nil
		}}
	if existing, err := registry.GetTool(tools.ToolReadFile); err == nil {
		if reader, ok := existing.(*tools.ReadFileTool); ok {
			reader.WithWorkspace(source)
		}
	} else {
		registry.RegisterTool(tools.NewReadFileTool(source))
	}
	registry.RegisterTool(tools.NewListSandboxFilesTool(source))
	registry.BindSession(b.Child.Member.SessionID)
	engine.SetWorkspaceLayout(layout)
	return nil
}
