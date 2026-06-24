---
name: prompt-creator
description: Expert prompt engineering for Claude, GPT, and other LLMs. Use when writing system prompts, user prompts, few-shot examples, or stress-testing existing prompts. Covers Anthropic and OpenAI techniques.
license: MIT
metadata:
  maintainer: izo
---

<objective>
Create highly effective prompts using proven techniques from Anthropic and OpenAI research. Before writing, run a focused discovery interview to clarify intent and edge cases. Every prompt produced should be clear, specific, and optimized for the target model.
</objective>

<discovery_interview>
**Always run Phase 0 before writing any prompt.** Ask questions ONE AT A TIME — never list them all at once.

Start with the most fundamental question and walk the decision tree:

1. What should the prompt accomplish? (generate content / analyze / transform data / make decisions)
2. What model will use this? (Claude → XML tags; GPT → markdown; other?)
3. What does failure look like? (What outputs would be wrong or harmful?)
4. What are the 2-3 hardest edge cases?
5. What is the exact output format expected?

If a question can be answered by exploring an existing codebase or doc, do that instead of asking.

**Stop and proceed to Phase 1 only when you have:** purpose, model, failure modes, edge cases, format.
</discovery_interview>

<core_structure>
Every effective prompt has:

```xml
<context>
Background information the model needs
</context>

<task>
Clear, specific instruction of what to do
</task>

<requirements>
- Specific constraints
- Output format
- Edge cases to handle
</requirements>

<examples>
Input/output pairs demonstrating expected behavior
</examples>

<success_criteria>
How to know the task was completed correctly
</success_criteria>
```

</core_structure>

<core_techniques>
<technique name="be_clear_and_direct">
State exactly what you want. Avoid "try to", "maybe", "generally".
Use "Always..." or "Never..." instead of "Should probably..."
</technique>

<technique name="use_xml_tags">
Claude was trained with XML tags. Use them for:
- Separating sections: `<context>`, `<task>`, `<output>`
- Wrapping data: `<document>`, `<schema>`, `<example>`
</technique>

<technique name="few_shot_examples">
Provide 2-4 input/output pairs when output format matters or pattern recognition is easier than rules.

```xml
<examples>
<example number="1">
<input>User clicked signup button</input>
<output>track('signup_initiated', { source: 'homepage' })</output>
</example>
</examples>
```

</technique>

<technique name="chain_of_thought">
For complex reasoning or multi-step analysis:
- "Think step by step before answering"
- "First analyze X, then consider Y, finally conclude Z"
- Use `<thinking>` tags for Claude's extended thinking
</technique>

<technique name="prefilling">
Claude-specific: start Claude's response to enforce format:
```
Assistant: {"result":
```
Forces JSON output without preamble.
</technique>

<technique name="stress_test_mode">
When the user wants to stress-test an existing prompt:
- Run Phase 0 discovery on the EXISTING prompt as if you were the adversary
- Ask: "What input could make this prompt fail?"
- Walk each edge case one by one
- Propose specific fixes per failure mode
</technique>
</core_techniques>

<prompt_creation_workflow>
<step_1>
Draft using this template:

```xml
<context>
[Background the model needs]
</context>

<objective>
[Clear statement of what to accomplish]
</objective>

<instructions>
[Step-by-step process, numbered if sequential]
</instructions>

<constraints>
[Rules, limitations, things to avoid]
</constraints>

<output_format>
[Exact structure of expected output]
</output_format>

<examples>
[2-4 input/output pairs if format matters]
</examples>

<success_criteria>
[How to verify the task was done correctly]
</success_criteria>
```

</step_1>

<step_2>
Apply techniques by complexity:
- **Simple**: clear instructions + output format
- **Medium**: add examples + constraints
- **Complex**: add reasoning steps + edge cases + validation
</step_2>

<step_3>
Review checklist:
- [ ] Task clearly stated?
- [ ] Ambiguous words removed?
- [ ] Output format specified with example?
- [ ] Edge cases from discovery addressed?
- [ ] Would someone with no context understand it?
</step_3>
</prompt_creation_workflow>

<anti_patterns>
<pitfall name="vague_instructions">
❌ "Help with the data"
✅ "Extract email addresses from the CSV, remove duplicates, output as JSON array"
</pitfall>

<pitfall name="negative_prompting">
❌ "Don't use technical jargon"
✅ "Write in plain language suitable for a non-technical audience"
</pitfall>

<pitfall name="no_examples">
❌ Describing format in words only
✅ Showing 2-3 concrete input/output examples
</pitfall>

<pitfall name="missing_edge_cases">
❌ "Process the file"
✅ "Process the file. If empty, return []. If malformed, return error with line number."
</pitfall>
</anti_patterns>

<success_criteria>
A well-crafted prompt has:
- Clear, unambiguous objective
- Specific output format with example
- Relevant context provided
- Edge cases from discovery addressed
- No vague language (try, maybe, generally)
- Appropriate technique selection for task complexity
- Success criteria defined
</success_criteria>
