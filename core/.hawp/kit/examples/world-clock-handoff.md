# Your first Markdown handoff: a local world clock

Start with one question: can the next person tell what to check before changing
the app? This is a practice exercise, not a shipped clock. The
[Zacatl greetings example at the recorded revision](https://github.com/sentzunhat/zacatl/tree/3d5b3d6e1a4f3a85f6e8ac2cd96e59527e3468d4/examples/fastify-sqlite-svelte)
owns the app and setup instructions. HAWP describes the work, not how to run it.

## Copy this into task.md

```text
input: |
  Help me add a world clock beside the existing greetings.
context: |
  The starting app is Zacatl's Fastify, SQLite and Svelte greetings example.
  We have not yet confirmed that greetings work on the learner's computer.
mission: |
  Verify the existing greeting survives a browser refresh before adding a clock.
constraints: |
  Keep the greetings UI, API, model and data intact. Stay local.
  Don't add a service, install the HAWP CLI, or edit code for this first check.
output: |
  Enter "Hello Winnipeg" with language EN. Add the greeting and refresh.
  Record whether the same greeting still appears with language en.
  If it doesn't, record the first error or unexpected result; stop there.
```

The **input** is the request, **context** is the starting point, and **mission**
is just the next objective. **Constraints** protect the current app.
**Output** is what someone can actually see. These five fields stand on their
own. A fresh session needs this file and your result, not the original chat.

## Try both handoffs

These are alternative example checkpoints, not evidence that your app ran.
Pick the one your own observation supports. The optional `checkpoint` field
travels with your task. If circumstances change, update the context and
mission too; don't keep contradictory snapshots.

**A. No refresh result yet.** If all you have is a repeated request or the setup
guide, leave the original mission in place. You can add:

```text
checkpoint: |
  Setup instructions were shared. No local result was supplied.
  Next: ask whether "Hello Winnipeg" appeared with language en after refresh.
  If setup stopped earlier, ask for the first error with private details removed.
```

Do not infer that setup ran. If you cannot open the repository, say which
revision or excerpt you are using; request the relevant file before guessing.

**B. The learner reports a pass.** Only after they report the result, save
this next version of the task. It retains the original request and protections.

```text
input: |
  Help me add a world clock beside the existing greetings.
context: |
  The learner saw "Hello Winnipeg" with language en after refreshing.
mission: |
  Add the device's local date and time beside greetings in Svelte.
checkpoint: |
  Learner evidence: "Hello Winnipeg" survived a refresh as en. This is a
  reported observation, not a live repo check. The clock is untested.
  Next: inspect the existing Svelte component or request its exact contents.
constraints: |
  Change only the Svelte UI. Preserve all greetings, the API, model and data.
output: |
  Observe the time tick twice without reloading. Confirm the greeting still
  appears and the timer is cleaned up when the component is removed.
```

An agent may now propose the UI edit; it should not claim it ran it. If the
learner reports a failure, work on the first failure instead of switching to B.

## Later, one milestone at a time

- Format **one instant** for America/Winnipeg, Europe/London and Asia/Tokyo.
  Show local dates too. Test winter and summer instants and a Tokyo next-day
  rollover with named zones rather than fixed offsets.
- Persist only favourite zone IDs in SQLite. Add one, try a duplicate, remove
  one, refresh, then restart the backend. Record which choices survived.
- Keep the device clock ticking locally. Inspect the browser network activity
  while watching several ticks: there should be no per-second time requests.

These are proposed checks for future tasks, not features of the starter.
