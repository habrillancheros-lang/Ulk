# LLM Session Best Practices

## The 50% Rule
- NEVER exceed 50% context and expect good results
- Use `/clear` proactively when approaching 40%
- Persist state externally (issues, docs/todo.md) before clearing
- Use subagents for exploration to avoid polluting main context

## One Session = One Task
- Don't chain unrelated tasks in one session
- Each task: start -> implement -> commit -> /clear

## Predictable Workflow
1. START: Read task from issue/todo
2. RESEARCH (subagent): Explore code, identify impacts
3. PLAN (subagent): Propose approach, list steps
4. IMPLEMENT: Execute plan, test, commit
5. REVIEW: Verify, update issue/todo, /clear

## Before `/clear`
- [ ] Changes committed
- [ ] Issue/todo updated
- [ ] Next steps documented

## Anti-Patterns
| Pattern | Solution |
|---------|----------|
| "Buddy mode" | Keep exchanges transactional |
| Infinite exploration | Use subagents |
| Multi-tasking | One task per session |
| Ignoring context % | Monitor and /clear proactively |

## Gandalf Commands
- `gandalf` — Full health check
- `gandalf status` — Quick context evaluation
- `gandalf save` — Guide to persist state
- `gandalf rules` — Best practices reminder
