---
seo_title: "3270Connect — volume and performance testing for 3270 hosts"
description: >-
  Record a 3270 session once and replay it as a crowd: as many virtual users
  as your hardware runs, with human think-time, staggered starts and a live
  console.
hide:
  - toc
  - navigation
---

<div class="hero home-hero" markdown>
<div markdown>

<div class="hero-lockup">
<p class="hero-mark"></p>
</div>

# Record a 3270 session. Replay it as a crowd.

<p class="lede" markdown>
Simple volume and performance testing for mainframe applications. One recorded script becomes as many virtual users as your hardware will run, each pausing like a person and starting when you say. Free and open source.
</p>

<div class="hero-actions" markdown>
[Quick start: about 5 minutes](quick-start.md){ .md-button .md-button--primary }
[Load testing](load-testing.md){ .md-button }
</div>

</div>

<div class="home-rig" role="img" aria-label="The operations console during a load run. Three panels are called out: the run dialog where the number of virtual users is set, the parsed workflow showing a ramp-up of four users every 0.8 seconds, and the live list of what each virtual user is doing.">
<img class="home-rig-main" src="assets/dashboard/theme-phosphor.webp" alt="" width="1200" height="720">
<span class="crop c-users"></span><span class="pin p-users">Set the number of virtual users</span>
<span class="crop c-ramp"></span><span class="pin p-ramp">Ramp-up: 4 users every 0.8s</span>
<span class="crop c-live"></span><span class="pin p-live">Where every virtual user is, live</span>
</div>

</div>

## Three steps from a session to a load test

<div class="home-steps" markdown>
<div markdown>
<span class="shot s-record" role="img" aria-label="A recorded workflow open in the console's workflow viewer"></span>

### Record it once

Click through the application in [3270Web](https://3270web.3270.io), or export what its AI exploration found. You get one [JSON script](workflow.md) you can read, review and commit.
</div>
<div markdown>
<span class="shot s-crowd" role="img" aria-label="The run dialog: load test mode, concurrent workflows and runtime"></span>

### Choose the crowd

Drop the script into the [console](dashboard.md), set how many virtual users and for how long. Ramp-up and think-time come from the script.
</div>
<div markdown>
<span class="shot s-watch" role="img" aria-label="The live screen flow: one row per virtual user with its current step"></span>

### Watch every user

See which screen each virtual user is on, where they stall, and the [latency](metrics.md) the host is giving them.
</div>
</div>

## Four settings make a realistic load

| What you control | Setting | What the host sees |
|---|---|---|
| **How many users** | `-concurrent 500` | That many sessions at once. No licence counts them; the runner and the host set the ceiling. |
| **When they start** | `RampUpBatchSize`, `RampUpDelay` | Users arriving in waves, like a shift signing on, instead of all at the same instant. |
| **How they pause** | `EveryStepDelay`, `EndOfTaskDelay` | A random think-time between keystrokes and a longer rest between tasks. |
| **How long it runs** | `-runtime 600` | A steady load for ten minutes, with latency percentiles and throughput on the live console. |

[Load testing](load-testing.md) has the full run, and the limits to plan for.

## Prove one replay first

A load test is only as good as the script under it. Run the script once,
headless, and let the exit status tell you it works: `0` for success, `4` for a
failed check, `3` for an unreachable host. A bundled sample host means you can
do this without a mainframe; the [quick start](quick-start.md) has the commands.

## What it does

<div class="grid cards two" markdown>

-   :material-file-code: **Replay**

    ---

    Describe a session once as JSON (connect, fill, press, check, capture,
    disconnect) and replay it anywhere. The 3270 emulator ships inside the
    binary.

    [:octicons-arrow-right-24: Workflow steps](workflow.md)

-   :material-source-branch-check: **Gate CI on it**

    ---

    Run headless on a CI runner. A failed check exits `4`, an unreachable
    host `3`, success `0`, so the job fails when the transaction does.

    [:octicons-arrow-right-24: CI with GitHub Actions](github-actions.md)

-   :material-speedometer: **Load the host**

    ---

    Run the same workflow across concurrent workers for a fixed time, with
    ramp-up, per-workflow timeouts and a grace period at the end.

    [:octicons-arrow-right-24: Load testing](load-testing.md)

-   :material-view-dashboard: **Observe runs**

    ---

    Watch runs in the operations console (latency percentiles, outcomes,
    per-process controls, logs) or scrape the same numbers with Prometheus.

    [:octicons-arrow-right-24: Operations console](dashboard.md)

</div>

Also built in: an [HTTP API](advanced-features.md), an [MCP server](mcp.md)
for AI clients, a [host compatibility profiler](host-profiler.md), and
[accounts and sign-in](authentication.md) for a shared console. Recording a
session and AI chat happen in [3270Web](https://3270web.3270.io), the sibling
browser terminal.

## See it work

<figure class="demo-video">
  <video controls preload="metadata" playsinline
         poster="/assets/video/console-tour.jpg">
    <source src="/assets/video/console-tour.mp4" type="video/mp4">
    <a href="/assets/video/console-tour.mp4">Download the video</a>.
  </video>
  <figcaption>
    The operations console: launching an eight-worker load run from the browser,
    then watching the process table, the live screen flow and the charts fill in.
  </figcaption>
</figure>

??? note "What happens in this video"
    1. A workflow is uploaded in the console's start-process dialog and given
       a load profile of eight workers.
    2. The run appears in the process table.
    3. The live screen flow shows the screens the workers pass through.
    4. The latency and outcome charts fill in as workflows complete.
    5. The log stream follows the run.
    6. The console is switched through its four colour palettes.

    Recorded against the bundled sample host.

??? note "More walk-throughs"
    | Video | Where |
    |---|---|
    | Your first workflow: describe a session in JSON and replay it | [Basic usage](basic-usage.md#your-first-workflow) |
    | Run it at scale with `-concurrent` and `-runtime` | [Basic usage](basic-usage.md#running-it-at-scale) |
    | Call it over HTTP: one POST returns the screen | [API mode](advanced-features.md#api-mode-in-practice) |
    | The operations console, end to end | [Operations console](dashboard.md#a-tour-of-the-console) |
    | Sign-in and administration with `AUTH_MODE=local` | [Accounts and sign-in](authentication.md#what-it-looks-like) |
    | Profile a host before you trust a workflow against it | [Host profiler](host-profiler.md#quick-start) |
    | Drive it from an AI client over MCP | [MCP server](mcp.md#check-it-works-first) |

[Platform support and prerequisites](installation.md) · [Source and licence](https://github.com/3270io/3270Connect)
