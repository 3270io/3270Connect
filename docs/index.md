---
seo_title: "3270Connect — replay IBM 3270 workflows at any scale"
description: >-
  3270Connect turns a recorded 3270 session into a repeatable JSON workflow:
  run it headless in CI, fan it out across hundreds of workers, watch it
  live.
hide:
  - toc
---

<div class="hero" markdown>
<div class="split" markdown>
<div markdown>

<div class="hero-lockup">
<p class="hero-mark"></p>
</div>

# Replay the mainframe at any scale

<p class="lede" markdown>
Turn a 3270 session into a JSON workflow, then replay it: once in CI, where the
exit status is the result, or across many workers to see how the host holds up.
A bundled sample host means you can try it without a mainframe.
</p>

<div class="hero-actions" markdown>
[Quick start: about 5 minutes](quick-start.md){ .md-button .md-button--primary }
[Installation](installation.md){ .md-button }
</div>

</div>
<div markdown>

<div class="term">
  <div class="term-head">
    <span>sample host · one replay</span>
    <span class="right">exit 0</span>
  </div>
  <pre class="term-body"><span class="sig">$</span> 3270connect -sampleWorkflow sample-workflow.json
Created sample-workflow.json
<span class="sig">$</span> 3270connect -config sample-workflow.json -headless
<span class="sig">›</span> workflows started    1 launched
<span class="sig">›</span> workflows completed  1 <span class="tag">all green</span>
<span class="sig">›</span> workflows failed     0 none
<span class="sig">›</span> <span class="cmt">summary saved to: logs/summary_10224.txt</span>
<span class="sig">$</span> echo $?
0</pre>
</div>

</div>
</div>
</div>

## Start with one successful replay

1. **Install.** The [Docker lab](installation.md#the-lab) brings its own 3270
   host; the [binary](installation.md#linux) runs the bundled sample host
   itself.
2. **Replay the sample workflow** with `-headless`. It types a name, presses
   Enter and checks the reply.
3. **Check the result.** `echo $?` prints `0`, and the summary under `logs/`
   says one workflow completed.

The [quick start](quick-start.md) has the exact commands for both routes, the
output to expect, and what to do when it differs.

## What it does

<div class="grid cards" markdown>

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

## The operations console

<figure markdown>
![The 3270Connect operations console showing run outcomes, latency charts and the process table](assets/dashboard/console-overview.webp){: .shot }
<figcaption>The <a href="dashboard/">operations console</a>: live workflow
metrics, latency percentiles, per-process controls and logs, served by the
binary itself.</figcaption>
</figure>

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
