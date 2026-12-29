#!/bin/bash
# Saves durable facts from the closed session with the memory skill, in a detached claude run.
[ -d "$HOME/agent-memory" ] || exit 0
# One-shot `claude -p` runs are not conversations.
[ "$CLAUDE_CODE_ENTRYPOINT" = "sdk-cli" ] && exit 0

input=$(cat)
sid=$(jq -r '.session_id' <<<"$input")
transcript=$(jq -r '.transcript_path' <<<"$input")
[ -s "$transcript" ] || exit 0
cd "$CLAUDE_PROJECT_DIR" || exit 0

prompt="The session is closed. Use the agent-team:memory skill to save each durable fact from this conversation. Follow its skip and duplicate rules. Today is $(date +%F). The current repo is $(basename "$PWD"). If nothing qualifies, save nothing. List the paths written."
mcp=mcp__plugin_agent-team_agent-memory__

# disableAllHooks stops this run from firing SessionEnd again.
nohup claude -p "$prompt" \
  --resume "$sid" --fork-session --no-session-persistence \
  --model sonnet --permission-mode dontAsk \
  --settings '{"disableAllHooks": true}' \
  --tools "Skill" \
  --allowedTools "Skill(agent-team:memory)" \
    "${mcp}search_notes" "${mcp}read_note" "${mcp}read_multiple_notes" "${mcp}list_directory" \
    "${mcp}write_note" "${mcp}patch_note" "${mcp}move_note" \
  </dev/null >>"$HOME/.claude/save-memory.log" 2>&1 &
