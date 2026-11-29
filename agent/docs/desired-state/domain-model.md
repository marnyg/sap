# Domain Model — the agent product

<!-- High-level entities and how they relate. Conceptual, not an ERD.
     Nouns and relationships, Mermaid diagram, glossary. Exempt from
     the desired-state line budget.

     This is the PRODUCT's model. Protocol terms (Actor, Facet,
     Chain-on-connect, Spawner, Provisioner, Lease, Outfit, Starter
     kit, …) are defined in the protocol's model and only linked here:
     ../../../docs/desired-state/domain-model.md. A deployment's terms
     (talos-config: Sandbox, Agent run, Forgejo as it hosts it) stay in
     that deployment's glossary.

     Provenance: entries moved 2026-11-29 (protocol ADR-0013, agent
     ADR-0001) from talos-config:docs/desired-state/domain-model.md
     (Parent → Agent backend, Session, Workspace, Project, Goal, Flow,
     Persona, Task; Transition and Attempt followed 2026-11-29,
     sap-paa) and from the protocol's model (Uploader). Bead and
     ADR ids in _(…)_ notes without a repo prefix are talos-config's
     unless marked `sap-`. -->

What the product models, in one sentence: **a person files a task on a
project; the task walks a flow whose agent states each spend a session
— a sandboxed child rented over the protocol, running the coding agent
on one repo — and every session's result is a branch and a pull
request.**

The protocol underneath — how the backend rents a child
([Spawner](../../../docs/desired-state/domain-model.md#glossary),
Provisioner, Lease), dresses it (Outfit), and admits its stream
(Facet, Chain-on-connect) — is the protocol's
[glossary](../../../docs/desired-state/domain-model.md#glossary).

## Relationship overview

```mermaid
classDiagram
    class Backend["Agent backend (durable-key actor; store)"]
    class Project["Project (owner, flow@v, goals)"]
    class Goal["Goal ({id, text})"]
    class Flow["Flow (immutable, versioned states)"]
    class Persona["Persona (prompt prefix on a state)"]
    class Task["Task (one state of its flow)"]
    class Session["Session (one attempt; event stream + pointer)"]
    class Child["Agent child (protocol child on a lease)"]
    class Workspace["Workspace (repo + ref; one branch per task)"]
    class Uploader["Uploader (agent-events stream, resumable)"]
    Backend --> Project : stores
    Project --> Flow : pinned version
    Project --> Goal : carries
    Flow --> Persona : agent states name
    Project --> Task : contains
    Task --> Goal : names one
    Task --> Task : parent / origin
    Task --> Session : spends attempts
    Backend --> Child : #spawn via a provisioner, #task, #steer, #abort
    Session --> Child : runs on
    Child --> Workspace : clones, pushes, opens PR
    Child --> Uploader : streams the run
    Uploader --> Backend : agent-events facet (chain-on-connect)
```

---

## Glossary

- **Agent backend** _(was **Parent** in talos-config's glossary —
  renamed here because "parent" is a protocol role (the actor that
  spawns a child); the product's own name for it is open, `sap-i14`
  may rename it again. Built 2026-10-18, `ivof.4`–`ivof.8`, talos
  ADR-0037)_ — one long-lived sovereign actor (`agent/parent`,
  `agent/cmd/parent`; in talos-config it runs as Deployment
  `sap-parent` with a PVC for key + store + cookie key). Per session
  it rents a child from the provisioner (`#spawn` → birth → `#ping` →
  `#task`), is the sink of the child's stream (the `agent-events`
  facet, admitted by chain-on-connect, `Handler` into the store),
  forwards `#steer`/`#abort` stamped with the sender's wallet, refuses
  `#renew` to a child whose session ended and `#kill`s its lease once
  the session shipped (or a grace later). A **durable-key actor**
  _(talos-config root invariant 2)_: on restart it re-installs the
  consents it issued and `spawn.Adopt`s its born table from the store,
  loses what it cannot vouch for (a session whose child is not in the
  cache), and the children's resumable uploads find it again. Its UI is
  an OIDC client of an OIDC provider (talos: `siwe-oidc`; hand-rolled
  RP: PKCE, RS256 via JWKS; the principal rides the backend's own HMAC
  cookie, or the same value as a bearer token for `agent/cmd/sap`, the
  terminal client, handed over by `/cli/authorize` to a `127.0.0.1`
  listener; `hp79`); in talos it is opted out of the admins group gate
  because the share list names wallets and groups beyond admins.
  Store: SQLite + FTS5 (`modernc.org/sqlite`, pure Go), tables
  `sessions`, `events` (+ `events_fts` over finished messages and tool
  results — never deltas), `shares`, the two actor-state caches
  `children` and `consents`, and since the task layer (talos ADR-0043,
  2026-10-22) `projects`, `goals`, `flows`, `tasks`, `task_log`.
  _(Decision `4ijo`: deployed before talos `bsj` — its loss is
  transcripts and share lists, not a security regression — a trade the
  task layer tightens, since flows and goals are policy the store alone
  holds.)_
- **Session** _(designed 2026-10-11, epic `ivof`; child side built
  2026-10-12, backend 2026-10-18)_ — the record of one agent run as the
  **agent backend** keeps it: pi's event stream (the child runs pi as
  an RPC subprocess, `agent/pirpc`, and relays every record up over a
  stream facet — the **Uploader**), pi's own session JSONL shipped at
  settle (what `--session`/`--fork` resume from), and the pointer
  `{status, branch, head, pr}` — the result itself is a branch + PR on
  the forge, the report as the PR body. The `#task` reply is only an
  ack `{started, session}`; the pointer rides the stream as its last
  line (`child_settled`: `{status, events, session, repo, branch, head,
  pr}` since `e6pu.3`). Lives in the backend's own store (the born
  table stays a cache). A session has its own id (the backend's) and
  the child's **task id** (the stream's path); statuses `pending` (the
  `#spawn` is out) → `running` (born) → `settled | aborted | failed`
  (the child's last line) or `lost` (the backend gave up without one:
  the child lapsed, or a restart found no child to re-adopt).
  **Owner** = the wallet that submitted the task; a **share list** of
  wallets/groups at two rights, `view` (live tail, transcript, search)
  and `steer` (`steer`/`abort`, follow-ups — the sender's wallet is
  stamped on the event); `admins` views all, nothing is public. The UI
  is an OIDC client (talos: `siwe-oidc`, the person gate, talos
  ADR-0032: per-user state); a terminal client of the same stream
  (`agent/cmd/sap`) is the power-user path. _(In talos `kubectl exec`
  is the debug door.)_
- **Workspace** _(built 2026-10-11, `ivof.2`; in the child since
  2026-10-18, `e6pu.3`; `agent/child/workspace.go`)_ — the repo and ref
  an agent task works on: a clone under the child's workspace dir
  (`/workspace/<name>`, beside HOME so pi's dot-dirs stay out of the
  result) from the forge (talos: its in-cluster **Forgejo**), named by
  `#task` (`repo`, `ref`) — never carried as a secret. The bot user's
  token is a data-plane credential the provisioner's
  [**Outfit**](../../../docs/desired-state/domain-model.md#glossary)
  dresses the image in (talos: SealedSecret `forgejo-agent`); the child
  reads it once, scrubs it from pi's environment, and hands it to git
  as an HTTP header per subprocess — no file, no argv, and the agent
  cannot read it. The result is **one branch per task** —
  `#task.branch`, the backend's `agent/<task-id>`; `""` ⇒
  `agent/<session-id>` for a bare direct session (today
  `agent/cmd/agent-spawn -prompt`) — and one PR against `ref` whose
  body is pi's final message. The child clones `ref`, then checks the
  branch out from the origin when an earlier session of the task pushed
  it (the reviewer sees the worker's commits; a sent-back worker
  continues them), else cuts it at `ref`; a 409 on the PR resolves to
  the task's. Pushed after settle on every status (an aborted run's
  partial work too); never force-pushed; the pointer `{repo, branch,
  head, pr}` rides `child_settled`. "Nothing to push" is HEAD unmoved
  from the clone, not an empty index: the flow-v2 worker commits as it
  goes (decision `talos-config-m3x4`, 2026-10-20; until then the branch
  was per run and a committed tree pushed nothing). _(First live runs
  in talos: PR #1 on `agents/scratch` (shell, `agent-scratch-1`), PR #2
  (a protocol child, `spawn -repo`).)_
- **Uploader** _(built 2026-10-12, talos `e6pu.2`, talos ADR-0037;
  resumable since 2026-10-18, talos `ivof.6`; moved from the protocol's
  model 2026-11-29; `agent/child/task.go`)_ — the agent child's use of
  [chain-on-connect](../../../docs/desired-state/domain-model.md#glossary):
  per `#task`, one admitted `agent-events` connection to the backend
  carrying one long chunked `POST /events/<task-id>?from=N` (every pi
  record in order, ndjson) and, at settle, `PUT /session/<task-id>`
  (pi's own session JSONL). The upload is **resumable**: every line is
  kept for the run, a POST that dies is re-dialled and resumed from the
  backend's `GET /events/<task-id>` → `{count}` with backoff for the
  run's life plus a grace, and the PUT retries on its own — the
  backend's store is the record, and a backend restart must not strand
  a run's tail. The `#task` reply is an **ack** `{started, session}` —
  handlers run inline in the receiver's mailbox loop, so a reply cannot
  wait on the run — and the outcome is the stream's last line,
  `child_settled {status, events, session}`. The child dials the
  agent-events facet *before* that ack (bounded, `sap-7vu`,
  2026-11-29): a backend it cannot stream to hears a refused `#task`
  with the reason, never a started session no line would reach.
  `#steer` and `#abort` are ordinary actor facets on the child,
  consented to the backend at Born beside `#ping`. Deadline, lapse or
  `#abort` ⇒ read the session, close pi's stdin, drain, last line, PUT;
  the child's run waits (bounded) before exiting.
- **Project** _(built 2026-10-22, spike `y8m0`, talos ADR-0043)_ — the
  frame above sessions: an owner's named container for tasks, bound to
  one **flow** at a pinned version (a flow edit never moves a task
  mid-flight) and carrying the **goals** every task in it must name one
  of. Its owner's acts are the task's acts (one right for now); the API
  is the only front door (`/api/projects`, the board at `/tasks`).
- **Goal** — one line of intent on a project (`{id, text}`), the thing
  a task is *for*: the framer picks the goal a raw task serves and
  writes the "because …" a worker reads first; a task naming no goal of
  its project is refused. Project-level, never deployment-level.
- **Flow** — an immutable, versioned state machine a project runs its
  tasks on: `{initial, leaf, stuck, states{driver, persona, next[]}}`.
  Each **state** has one **driver** — `human` (a person moves it),
  `agent` (entering it spawns one session under the state's
  **persona**, and only that session's last word moves it on), or
  `children` (it waits until every task carved out of it ends) — and
  the exits it allows. `initial` is where tasks are filed, `leaf` where
  children are filed, `stuck` where the engine parks what it cannot
  move (`needs-human` in the default flow). Stored as a JSON document
  in `flows`; the default flow seeds on first open.
- **Persona** — the voice an agent state is run in: a prompt prefix
  (`framer`, `groomer`, `worker`, `reviewer`, `closer`, …) rendered
  with the task's frame (project, goal, why, previous step, previous
  failure) and the exit contract into one `#task` prompt. A persona is
  text on the flow, not a separate actor or image; `tools[]` per
  persona is an open edge (`pd5c`).
- **Task** — a unit of work above a session: `{project, owner, title,
  description, goal, why, repo, ref, state, retries, error, session}`
  plus `parent` (the task it was carved out of) and `origin` (the task
  whose run filed it as a follow-up). A task sits in exactly one state
  of its project's flow version; an agent state holds at most one live
  session per attempt (`sessions.task` links them, one row per
  attempt). Moves only by **transition**.
- **Transition** — the task layer's single operation: `{to, note,
  set{title, goal, why, repo, ref}, children[], followups[], artifact}`,
  asked for by the agent (a fenced ```transition block in its last
  message), by a person (the API, in a human state or an agent state
  with no live session), or by the backend itself (a children state
  whose children all ended; giving up). Validated against the state's
  exits and the project's goals, applied in one transaction with the
  children (at `leaf`) and follow-ups (at `initial`) it files, logged
  to `task_log` with the actor (`wallet`, `session:<id>`, `parent`) and
  artifact. A move resets `retries` and clears `session`.
- **Attempt** — one session at an agent state. A run that settles
  without a block, with a bad block, failed or lost **counts a retry**;
  the next attempt waits out a **backoff** (`Backoff`, doubling per
  failure, capped; the beat's `reconcileTasks` is the retry clock, due
  from the failure's `updated`) and its prompt carries the previous
  failure. After `Retries` more attempts the task is **parked** in
  `stuck` by the backend with the reason. A run whose model call the
  provider refused is reported as `model error: …`; a refusal no retry
  can change (401–404, billing, authentication) parks at once without
  spending attempts (added 2026-10-19 after the first live run met
  OpenRouter `402`). An aborted run parks at once. (`kmlg`: the framer
  has not yet answered live.)
