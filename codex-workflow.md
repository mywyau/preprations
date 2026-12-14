# Developing with Codex

You can use one Codex session for most changes. Give it the intended behaviour, access to the relevant checkout, and a way to demonstrate success. Review the resulting diff and its evidence. A separate worktree, a reusable skill, or a longer-running Goal becomes useful when the task has a concrete need for it. [OpenAI Cookbook, Iterating Development Workflows with Codex](https://developers.openai.com/cookbook/examples/codex/iterating-development-workflows-with-codex)

## A loop for everyday work

1. **Start with an outcome.** Name the behaviour you want, the caller or entry point, and one example of success and failure. Give Codex the issue, relevant file, error message, or failing test if you have it. Include stable constraints such as Go and the standard library where they affect the solution.
2. **Match planning to the size of the change.** A small reversible change can go straight to implementation. For a schema migration or cross-cutting feature, ask Codex to inspect the code first and identify compatibility risks and the verification path. Choose the behaviour you want before reviewing a wide patch.
3. **Make the verification concrete.** For a bug, use a focused test or reproducible input that fails on the original behaviour and passes after the fix. For a feature, check the normal entry point, meaningful boundaries, and failure states. For a docs change, follow the links and actually run any changed instructions. Use the narrow check first, then broader checks when the change affects shared code.
4. **Read the diff yourself.** Look for changed contracts, surprising defaults, unrelated edits, and missing validation. Ask Codex what evidence supports each claim in its summary. If a test was skipped or a dependency was unavailable, distinguish exactly what ran from what remains unverified.
5. **Commit a coherent change.** Review the files and staged diff before committing. Use `git status --short` to see new files as well as modifications. `git diff` shows unstaged changes to tracked files, and `git diff --cached` shows staged changes. Run the project’s normal CI as the change moves into review.

### A prompt for a focused change

```text
In the Go worker-pool example, add a reproducible demonstration of cancelling
a batch after work has started. Keep the example runnable from the README and
keep the existing successful batch behaviour.

Inspect how cancellation and channel shutdown work now. Make the smallest
change that demonstrates the behaviour. Run the normal example and the new
cancellation path with the race detector. Give me the exact commands and the
observed output, and point me to the part of the diff I should review first.
```

That prompt specifies the observable outcome and the constraint that matters. Codex has room to choose a suitable implementation and can tell you how it verified the change. If you are using Codex as a tutor, ask it to explain the lifecycle or review your patch first, then try one modification independently.

## Get a review with a specific brief

A fresh review pass can focus on what the diff actually does. Identify the comparison base, include relevant untracked files if they are part of the change, and name the failure modes worth inspecting. On Codex surfaces that expose `/review`, the documented command can review uncommitted changes, a base-branch diff, or a commit. A plain-language review request also works when you can specify the scope. [ChatGPT Learn, Developer commands](https://learn.chatgpt.com/docs/developer-commands)

```text
Review my working-tree change, including the new Go example in the diff.
Focus on incorrect results, goroutine leaks, missed cancellation, and
changes to callers that the tests miss. For each finding, give the file and
line, an input or sequence that triggers it, and the user-visible effect.
Leave edits for a follow-up after I decide which findings to address.
```

Follow up by asking for the changed case to be tested or demonstrated. A review finding should be tied to the code and an observable scenario. A generic assertion that more tests would be beneficial gives you little to verify.

## Put repeated context in the right place

| When you need… | Use… |
| --- | --- |
| A constraint for one task | Put it in the prompt or current thread. |
| A rule that applies across work in a repository | Keep a short `AGENTS.md` with the normal commands, file layout, and durable conventions. Use nested guidance only for meaningful differences in a subdirectory. |
| A repeatable workflow with its own steps or references | Use a skill when you keep repeating the same instructions for a workflow such as release verification. |
| A second independent change on the same repo | Use a separate Git worktree when the available Codex surface supports it, or prepare one with Git. Review each diff against its base before combining them. |
| A task that needs repeated attempts after new evidence | If Goals is available in your surface, define the measurable finish condition, the check that proves it, and the point where Codex should report a blocker. |

Keep tool permissions appropriate to the environment. A local workspace is handy when the relevant dependencies and fixtures already exist there. A worktree is handy when a separate checkout would prevent tasks from mixing changes. Use local or test fixtures for work that does not need access to shared systems, and review requests to write outside the checkout or publish externally as distinct actions. [ChatGPT Learn, AGENTS.md](https://learn.chatgpt.com/docs/agent-configuration/agents-md) · [ChatGPT Learn, Worktrees](https://learn.chatgpt.com/docs/environments/git-worktrees) · [ChatGPT Learn, Permissions](https://learn.chatgpt.com/docs/permission-modes) · [OpenAI, Skills](https://developers.openai.com/plugins/concepts/skills) · [OpenAI Cookbook, Using Goals in Codex](https://developers.openai.com/cookbook/examples/codex/using_goals_in_codex)

## Apply it to this study repo

The instructions you gave for this repo already make a useful brief: topic-based Markdown, enough material to study offline, and Go for runnable code. The next useful habit is to give each addition a checkable outcome. For a Big O page, ask for derivations and worked answers, then check the bounds against the code. For a Go example, ask for a normal run and edge cases, and inspect whether the code actually teaches the algorithm you wanted. When a new chat starts, point it to the root README and the chapter being changed.

For the existing examples, start with the individual `go run` commands in the [repo README](README.md). A standalone example can be checked with `go test` over the relevant files when a temporary or committed test exists. On a Go project with a module, `go test ./...` from the module root exercises all its packages. Pick the command that matches how the project is structured.

If you later build a feature that calls a model, keep a small set of representative inputs and expected outcomes alongside ordinary tests. Include a typical case, an ambiguous case, and a tool or dependency failure. Run that set when you change the prompt, model, or tools. Check observable outcomes like a valid final record or a correct decision, alongside latency and cost when they matter. [OpenAI, Evaluate agent workflows](https://developers.openai.com/api/docs/guides/agent-evals)

## Quick revision

1. A Codex answer says tests passed. What evidence lets you check it?
2. When should a convention go in `AGENTS.md` instead of a one-off prompt?
3. You want to fix a Go race and rewrite unrelated documentation. Where should the two changes live if you want to review them independently?

<details>
<summary>Answers</summary>

1. Ask for the exact command, exit result, and the cases it covered. Verify that the test ran against the changed files and exercises the affected behaviour.
2. Put it in `AGENTS.md` when it represents a durable repository convention, such as a required test command or public API compatibility rule.
3. Use independent branches or worktrees when it helps prevent edits from mixing. If you do them in one checkout, keep the diffs and commits separated by purpose.

</details>

## Further reading

- Review current repository guidance and the scope of nested instruction files. [ChatGPT Learn, Custom instructions with AGENTS.md](https://learn.chatgpt.com/docs/agent-configuration/agents-md)
- See how to give a longer-running task a verification condition. [OpenAI Cookbook, Using Goals in Codex](https://developers.openai.com/cookbook/examples/codex/using_goals_in_codex)
- Check the changelog when a command or feature differs across surfaces. [ChatGPT & Codex changelog](https://learn.chatgpt.com/docs/changelog)
