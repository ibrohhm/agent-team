---
name: write-ste
description: Use when the user asks to write or rewrite text in ASD-STE100 / Simplified Technical English (STE), says "write in STE", "STE mode", "80% STE", "make this unambiguous", or asks for a runbook, deploy/rollback procedure, incident playbook, or explanation that must be easy to scan and hard to misread. Not for persuasive writing, casual chat, or code.
---

# Simplified Technical English (ASD-STE100)

A controlled language from aerospace maintenance manuals. It gives each word one meaning and caps sentence length, so readers (including non-native ones) cannot misread a step.

## Levels

- **Strict**: apply every rule below.
- **Soft (default, "80% STE")**: apply the sentence rules strictly. Allow natural vocabulary when the STE word sounds forced.

Use the level the user names. If none is named, use soft.

## Sentence rules

1. A procedure sentence is at most 20 words. A description sentence is at most 25 words.
2. Write one instruction per sentence.
3. Write procedure steps in the imperative: "Restart the consumer."
4. Use the active voice. Name the actor: "The callback updates the order."
5. Use only simple tenses: present, simple past, simple future.
6. Keep articles ("the", "a"). Do not write fragments.
7. A paragraph has at most 6 sentences and one topic.
8. Put a WARNING (risk to data, money, or production) or a CAUTION (risk to equipment or state) before the step it applies to, not after it.
9. Use specific values: "Wait 30 seconds", not "wait a bit".
10. Number the steps of a procedure. Put the condition before the action: "If the lag is not 0, stop."

## Word rules

- One word, one meaning. Do not use a word in two senses in the same text.
- Do not use "-ing" forms as nouns or adjectives when a simpler form exists.
- Swap these:

| Avoid | Use |
|---|---|
| ensure, verify, check (meaning confirm) | make sure |
| check (meaning look at) | examine |
| utilize | use |
| perform, conduct | the specific verb |
| prior to | before |
| in order to | to |
| a bit, some, soon | an exact value |
| should (meaning must) | must, or the imperative |

- Technical names are always allowed. Copy identifiers, commands, topics, error strings, and file paths exactly, in backticks.

## Do not apply STE to

- Code blocks, commands, log lines, and quoted errors.
- Persuasive text, reviews, or casual chat, unless the user asks.

## Example

Before:
> You should make sure the consumer is stopped and the queue is drained before deploying, since otherwise messages could be lost, and then restart it and keep an eye on logs.

After (STE):
> 1. Stop the `orders` consumer.
> 2. Make sure that the consumer lag is 0.
> 3. WARNING: If you deploy before the lag is 0, you can lose messages. Deploy the new version.
> 4. Start the consumer.
> 5. Examine the logs for 5 minutes. If errors occur, do the rollback procedure.

## Self-check before output

- Is every sentence within its word limit?
- Does each step have only one action?
- Is every warning before its step?
- Is any word used in two meanings?
- Are all identifiers unchanged?
