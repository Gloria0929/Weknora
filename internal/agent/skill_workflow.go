package agent

import (
	"context"
	"encoding/json"
	"slices"

	agenttools "github.com/Tencent/WeKnora/internal/agent/tools"
	"github.com/Tencent/WeKnora/internal/types"
)

// Skill decisions belong to the task, not just the user's @mentions. Keep
// the reminder close to the current work without adding a routing model call.
// Successful manifest reads also prompt a concrete user-facing explanation;
// failed reads, bundled resources and rereads must not claim new skill use.
func (e *AgentEngine) skillWorkflowNotice(ctx context.Context, state *types.AgentState) string {
	opts := e.systemPromptOptions(ctx)
	if opts.SkillInstallMode || len(opts.SkillsMetadata) == 0 ||
		!slices.Contains(opts.SelectedTools, agenttools.ToolReadFile) {
		return ""
	}
	notice := struct {
		Source  string   `json:"source"`
		Type    string   `json:"type"`
		Message string   `json:"message"`
		Skills  []string `json:"skills,omitempty"`
	}{Source: "runtime"}
	if state.CurrentRound == 0 && len(state.RoundSteps) == 0 {
		notice.Type = "skill_selection"
		notice.Message = "Before substantive work, match the current task to the available skill descriptions " +
			"and read the relevant SKILL.md instructions yourself. An @mentioned skill does not exclude " +
			"other matching skills unless the user explicitly restricts the task. After successfully " +
			"reading a skill you will apply, give a brief user-facing progress update naming it and " +
			"its concrete purpose, then continue the task. If no skill fits, proceed normally."
	} else {
		if len(state.RoundSteps) == 0 {
			return ""
		}
		paths := make(map[string]string, len(opts.SkillsMetadata))
		for _, skill := range opts.SkillsMetadata {
			if skill != nil {
				paths["skill://"+skill.Name+"/SKILL.md"] = skill.Name
			}
		}
		readSkill := func(call types.ToolCall) string {
			if call.Name != agenttools.ToolReadFile || call.Target != nil ||
				call.Result == nil || !call.Result.Success {
				return ""
			}
			path, _ := call.Args["path"].(string)
			return paths[path]
		}
		last := len(state.RoundSteps) - 1
		for _, call := range state.RoundSteps[last].ToolCalls {
			if name := readSkill(call); name != "" && !slices.Contains(notice.Skills, name) {
				notice.Skills = append(notice.Skills, name)
			}
		}
		// Most rounds do not load a skill. Only inspect earlier reads when
		// this round has an actual announcement candidate.
		if len(notice.Skills) == 0 {
			return ""
		}
		for _, step := range state.RoundSteps[:last] {
			for _, call := range step.ToolCalls {
				if name := readSkill(call); name != "" {
					notice.Skills = slices.DeleteFunc(notice.Skills, func(candidate string) bool { return candidate == name })
				}
			}
		}
		if len(notice.Skills) == 0 {
			return ""
		}
		notice.Type = "skills_loaded"
		notice.Message = "These skill instructions were successfully read in the preceding round. " +
			"For the skills you are applying, give a brief user-facing progress update in the user's " +
			"language before continuing work: 'I will use <skill> to <specific purpose for this task>'. " +
			"Do not repeat an explanation already given. If you only inspected a skill, do not claim " +
			"you are applying it. Continue execution in the same turn; a skill announcement is not a final answer."
	}
	data, _ := json.Marshal(notice)
	return "<runtime_event>\n" + string(data) + "\n</runtime_event>"
}
