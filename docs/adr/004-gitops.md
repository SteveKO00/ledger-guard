# ADR 004 · Local infrastructure experiment

Use a temporary local Terraform backend and the checksum-locked AWS
provider. Provision a queue against an isolated emulator instance, check
an empty follow-up plan and destroy the test resource. Only initialization
uses the registry. The apply process has an isolated environment and a
non-routable outbound proxy except for the loopback endpoint. Never use
personal credentials or remote state. Use make infra-test after make emulator.

Use make gitops-test only on a dedicated Linux Docker host with kubectl and
a public, pushed lab commit. The script creates its own kubeconfig and
named clusters. It measures elapsed startup including image downloads and
samples container CPU, RAM and API readiness three times per engine.
These single-node observations are directional. Do not choose a default
from a single cold run. Compare repeated warm runs on equal hosts.

Argo CD is the lab controller because its Application status exposes sync
and health for the exercise. Flux separates sources and reconcilers and
would fit a CLI-first workflow with finer controller selection. Running
both adds no evidence here. Apply only a non-sensitive marker ConfigMap
from the pushed revision. Change its mode, verify self-healing and remove
only the generated clusters. A production rollback should revert desired
state by PR. This drill verifies reconciliation, not a live wallet rollout.
Use a fresh cluster if sync fails. No remote kubeconfig is accepted.

## Repeatability and rollback

Run first and warm clusters on the same disposable runner. First can
include cached layers. Collect three consecutive readyz reads with CPU
and memory samples. On reset log only state, OOM and restart count.
Require restricted Pod Security to reject a privileged server dry run.
After self-healing version 2, pin the Application to the previous Git
commit 8e94d04 and verify version 1 and Synced at that SHA. No history
rewrite. This checks a marker, not database or wallet rollback.

Inspect the created container before running it. Sign the source SHA,
image configuration digest and SPDX checksum with an ephemeral Ed25519
key and reject a changed manifest. Trust is scoped to the same job.
No independently trusted builder identity or distribution approval follows.
