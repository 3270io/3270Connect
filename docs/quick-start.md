---
seo_title: "3270Connect quick start: one successful replay in minutes"
description: >-
  Replay a 3270 workflow against a bundled sample host in a few commands, with
  the Docker lab or the single binary, and check the exit status a CI job reads.
search:
  boost: 2
---

# Quick start

One workflow, replayed once against a sample host, ending in exit status `0`.
No mainframe and no account needed. Pick the route that matches your machine:
the lab if you have Docker, the binary if you do not.

=== "Docker lab"

    Needs Docker with Compose. The first run pulls two images.

    ```shell
    curl -fsSL https://3270connect.3270.io/install.sh | bash -s -- --method lab --yes
    cd 3270-lab
    docker compose run --rm 3270connect -config workflow-sampleapp.json -headless; echo $?
    ```

    The installer writes `3270-lab/` with a Compose stack and a workflow
    already aimed at its sample host (`sampleapps`, port 3272), starts the
    stack, and waits for it to answer. The console is then on
    <http://localhost:9200/dashboard> and a browser terminal on
    <http://localhost:3270>.

=== "Binary (no Docker)"

    Linux x86-64. On Windows, [download `3270Connect.exe`](installation.md#windows)
    and run the same commands with that name.

    ```shell
    curl -fsSL https://3270connect.3270.io/install.sh | bash -s -- --method binary --yes
    3270connect -sampleWorkflow sample-workflow.json
    ```

    Start the sample host in a second terminal and leave it running:

    ```shell
    3270connect -runApp 1 -runApp-port 3270
    ```

    Back in the first terminal, replay the workflow:

    ```shell
    3270connect -config sample-workflow.json -headless; echo $?
    ```

    The binary goes to `~/.local/bin/3270connect`. The emulator it drives is
    inside it; nothing else to install.

## What success looks like

Either route ends with a run summary like this one (from the binary route; the
lab names its own host and workflow file):

```text title="Terminal"
Workflow completed: time for a victory lap

RUN SUMMARY performance report 0s elapsed

workflows started: 1 launched
workflows completed: 1 all green
workflows failed: 0 none

average workflow time: 0.79s average
run duration: 0s completed

summary saved to: logs/summary_10224.txt

INFO: No errors encountered during the workflows.
```

and `echo $?` prints `0`. That exit status is the whole contract with a CI
job: `0` when every workflow completed, `3` when the host could not be reached,
`4` when a step failed. The full table is in
[Basic usage](basic-usage.md#exit-status).

The workflow typed a name into the sample screen, pressed Enter, and checked
the reply. The screens it captured are in the file named by its
`OutputFilePath` (`sample-output-3270.html` on the binary route).

## Didn't see this?

??? failure "`bind: address already in use` when starting the sample host"
    Something else already listens on port 3270, often the lab's browser
    terminal. Start the host on another port and point the workflow at it:

    ```shell
    3270connect -runApp 1 -runApp-port 3300
    ```

    then change `"Port": 3270` to `"Port": 3300` in `sample-workflow.json`.

??? failure "`could not connect: 1 host unreachable` and exit status 3"
    The workflow's `Host` and `Port` do not lead to a listening host. On the
    binary route, check the sample host is still running in the other
    terminal and on the port the workflow names. In the lab, the workflow
    must say `sampleapps`, not `localhost`: it runs inside the Compose
    network, where `localhost` is the workflow's own container.

??? failure "`Cannot connect to the Docker daemon` or `docker: command not found`"
    The lab needs a running Docker engine with the Compose plugin. Start
    Docker and run the installer again. Without Docker, use the binary route.

??? failure "`3270connect: command not found` after installing the binary"
    `~/.local/bin` is not on your `PATH`. The installer prints the line to
    add; for the current shell:

    ```shell
    export PATH="$HOME/.local/bin:$PATH"
    ```

??? failure "`workflows failed: 1` and exit status 4"
    The host answered but a check did not match. The `ERROR:` line under the
    summary names the step, the text it expected and the text it found.

## Next

<div class="grid cards" markdown>

-   **Point it at your host**

    ---

    Record a session in [3270Web](https://3270web.3270.io/workflow/) or write
    the JSON by hand, then replay it the same way.

    [:octicons-arrow-right-24: Workflow steps](workflow.md)

-   **Run 8 workers against the lab**

    ---

    From `3270-lab/`, the same workflow, eight at a time for thirty seconds:

    ```shell
    docker compose run --rm 3270connect \
      -config workflow-sampleapp.json \
      -headless -concurrent 8 -runtime 30
    ```

    [:octicons-arrow-right-24: Load testing](load-testing.md)

</div>
