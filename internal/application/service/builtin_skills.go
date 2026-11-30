package service

import (
	"context"
	_ "embed"

	"github.com/Tencent/WeKnora/internal/types"
)

// agentBrowserSkillMD teaches the model the agent-browser CLI that the desktop
// base image ships. It is a skill row synthesized per run rather than an
// installed one: the CLI and its wrapper live in the image's system paths
// (never in the tenant-writable skills tree), so there is nothing to install
// and no per-workspace step to forget.
//
//go:embed builtin_skills/agent-browser/SKILL.md
var agentBrowserSkillMD string

// builtinSkillRows does not advertise desktop-image helpers in this CLI-only
// fork. Administrators can still install browser skills explicitly.
func builtinSkillRows(
	ctx context.Context, cfg *types.TenantSandboxConfig, tenantID uint64, configID string,
) []*types.TenantSkillEntity {
	return nil
}

// mergeBuiltinSkills appends builtin rows after the installed ones. An
// installed skill of the same name wins: an administrator who installed their
// own agent-browser skill meant to replace this one.
func mergeBuiltinSkills(installed, builtin []*types.TenantSkillEntity) []*types.TenantSkillEntity {
	merged := installed
	for _, b := range builtin {
		if b == nil {
			continue
		}
		taken := false
		for _, row := range installed {
			if row != nil && row.Name == b.Name {
				taken = true
				break
			}
		}
		if !taken {
			merged = append(merged, b)
		}
	}
	if len(merged) == 0 {
		return nil
	}
	return merged
}
