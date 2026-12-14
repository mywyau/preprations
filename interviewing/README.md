# Behavioural and interview preparation

## Choose a target role and recognise the format

Read the job description and pick three responsibilities you can connect to actual work. For each one, name a project, the decision you owned, and evidence of the outcome. Experience from internships, coursework, volunteer work, open source, and personal projects can all supply relevant examples. Choose examples by the scope and decision they show. If the posting focuses on product, bring a story about understanding a user need and evolving a feature. If it focuses on infrastructure, bring a story about measurable reliability, capacity, or developer productivity.

Meta’s public generalist SWE guides describe a technical screen and a full loop that can include coding, design, and behavioural discussions. In the recruiter conversation, confirm the exact rounds, the expected design flavour, supported languages, tools, and rules around AI assistance. Ask for role-specific preparation materials and any platform familiarisation or practice sessions available in your Career Profile. [Meta SWE Technical Screen Guide](https://d3no4ktch0fdq4.cloudfront.net/public/course/files/Meta_SWE_tech_screen_guide.pdf) · [Meta SWE Full Loop Interview Guide](https://d3no4ktch0fdq4.cloudfront.net/public/course/files/Meta_SWE_full_loop_guide.pdf)

For classic coding practice, solve in Go while explaining assumptions and manually checking the result. If your round explicitly allows an AI assistant, practise in that format as well. In a small unfamiliar Go project, reproduce a failing input, inspect the existing tests, describe a narrow change, and use the allowed assistant for a bounded step such as suggesting test cases. Review any generated change, run the relevant checks, and explain the behaviour and trade-offs yourself.

## Build stories around decisions

Meta’s guide describes behavioural evaluation around conflict, growth, ambiguity, results, and communication. Prepare examples that expose a real decision, another person’s concern, and the observable outcome. A launch can cover delivery and ambiguity. An incident can cover ownership and growth. A disagreement can show how you worked with a peer or a cross-functional partner. Keep first-person statements for your own choices and use team language when describing shared work. [Meta SWE Full Loop Interview Guide, behavioural section](https://d3no4ktch0fdq4.cloudfront.net/public/course/files/Meta_SWE_full_loop_guide.pdf#page=7)

**Situation** sets the scene and explains why the outcome mattered. **Task** identifies your responsibility and the constraint. **Action** shows what you did, why you chose it, and how you worked with others. **Result** gives a concrete outcome and what you learned. If the numbers are available, name the baseline, the result, and how you measured it. If the outcome is qualitative, name the evidence, such as fewer manual escalations or a process the team adopted. [MIT Career Toolkit, Interviewing](https://capd.mit.edu/resources/career-toolkit-interviewing/)

| Prompt | Evidence to prepare |
| --- | --- |
| Tell me about a disagreement with another engineer. | Their strongest argument, the decision criteria you agreed on, and how you proceeded after the decision. |
| Tell me about a mistake or difficult feedback. | What you owned, the feedback, the concrete change you made, and a later example where you applied it. |
| Tell me about a vague or changing requirement. | The questions that reduced the uncertainty, the assumptions you carried, and how you limited the cost of reversing course. |
| Tell me about a time you drove an outcome. | The baseline, barriers you removed, decisions you made, and how you know your work helped. |
| Tell me about explaining a technical issue to a different audience. | What the other person needed to decide, the details you selected, and what happened after the conversation. |

## Worked story: a disagreement about a rollout

This example is fictional. Use it to see how much concrete detail fits in a short answer.

> **Situation and task.** We needed to remove a slow query before launching a feature. One engineer proposed a denormalised read model. I owned the launch design and needed to keep the release reversible.
>
> **Action.** I asked the engineer to walk me through the future read volume they were concerned about. We agreed on a p95 target, a representative dataset, and a point at which we would revisit the design. I benchmarked a composite index against the current query and a small prototype of the read model. The index met the target with less migration work, so I proposed shipping it and tracking read volume and write overhead. My teammate reviewed the benchmark and helped define the alert threshold.
>
> **Result.** The query p95 fell from 410 ms to 125 ms in the launch region over the next week, below our 150 ms target. We recorded the workload at which to reassess and put the metric in the feature dashboard. On my next launch proposal, I shared the performance budget earlier so the team could discuss trade-offs before implementation.

Expect follow-ups. What data made the benchmark representative? What did the other engineer get right? What would have happened if the index had increased write latency? What part did you personally own? If you can answer these in specific terms, the story shows judgement as well as a result.

## Project deep dive and application material

Prepare a two-minute overview of one project. Describe the users, your remit, a constraint, your chosen design, and the outcome. Be ready to draw its main data path, describe the hardest trade-off, and explain how you measured success. A useful second project shows a different type of scope. If your first story is a solo implementation, consider a second involving coordination or mentorship. For a senior scope, show how you aligned owners and improved outcomes that persisted after the launch. For an early-career scope, explain the decisions you actually controlled and how you incorporated feedback.

Write résumé bullets that can survive probing. “Cut report generation p95 from 12 seconds to 5 seconds by moving filtering into an indexed query” identifies the result, the work, and a measure. Include genuine scope such as dataset size or number of teams where it adds meaning. Prepare a short reason for your interest in one role. Connect a problem the team works on to an engineering choice you enjoyed making. Use a technical article as context for a real question about the team, such as how the team evaluates a ranking rollout or manages a freshness budget. [Engineering at Meta](https://engineering.fb.com/)

## Mock interview review

| Round | Questions to ask yourself after a mock |
| --- | --- |
| Coding | Did I clarify the contract, describe an invariant, implement it cleanly, estimate cost, and catch boundary errors by hand? |
| System design | Did I use assumptions to justify the storage, topology, and failure handling? Could the interviewer follow the key read and write paths? |
| Product architecture | Did I define the client-visible outcomes and handle permissions, pagination, retries, and old clients? |
| Behavioural | Did I answer the actual prompt, identify my contribution, explain other perspectives, and give evidence of the result? |

Score each criterion as missing, partial, or clear. Write the exact moment the interview went off track, then redo that moment. For example, practise the explanation of why a hash map is right for an unsorted input, or redraw the write path around an outbox. This narrows the work to a correction you can verify on the next attempt.

## Quick revision

1. Convert one résumé bullet into a story with a decision and a measurable outcome.
2. Give the most charitable explanation for the other person’s view in a conflict story.
3. Pick a project where the outcome fell short and identify the specific behaviour you changed afterwards.
4. Explain how you would measure whether your change worked and what signal would make you reverse it.

For these questions, use the worked story and mock review criteria as a self-check. A strong answer should be specific enough that a follow-up question can test your reasoning.

## Further reading

- Review each round’s stated expectations before a mock. [Meta SWE Full Loop Interview Guide](https://d3no4ktch0fdq4.cloudfront.net/public/course/files/Meta_SWE_full_loop_guide.pdf)
- Practise STAR and learn how to structure the opening and close of a conversation. [MIT Career Toolkit, Interviewing](https://capd.mit.edu/resources/career-toolkit-interviewing/)
- Read a technical case study related to the role and prepare a question about its trade-offs. [Engineering at Meta](https://engineering.fb.com/)
