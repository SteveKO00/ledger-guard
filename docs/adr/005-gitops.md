# ADR 005 · Local infrastructure experiment

Use a temporary local Terraform backend and the checksum-locked AWS
provider. Provision a queue against an isolated emulator instance, check
an empty follow-up plan and destroy the test resource. Only initialization
uses the registry. The apply process has an isolated environment and a
non-routable outbound proxy except for the loopback endpoint. Never use
personal credentials or remote state. Use make infra-test after make emulator.

Use make gitops-test only on a dedicated Linux Docker host with kubectl and
a reviewed marker checkout. The script creates its own kubeconfig and
named clusters. It measures elapsed startup including image downloads and
samples container CPU, RAM and API readiness three times per engine.
These single-node observations are directional. Do not choose a default
from a single cold run. Compare repeated warm runs on equal hosts.

Argo CD is the lab controller because its Application status exposes sync
and health for the exercise. Flux separates sources and reconcilers and
would fit a CLI-first workflow with finer controller selection. Running
both adds no evidence here. Apply only a non-sensitive marker ConfigMap
from the local Git fixture. Change its mode, verify self-healing and remove
only the generated clusters. A production rollback should revert desired
state by PR. This drill verifies reconciliation, not a live wallet rollout.
Use a fresh cluster if sync fails. No remote kubeconfig is accepted.

## Repeatability and rollback

Run first and warm clusters on the same disposable runner. First can
include cached layers. Collect three consecutive readyz reads with CPU
and memory samples. On reset log only state, OOM and restart count.
Require restricted Pod Security to reject a privileged server dry run.
After self-healing version 2, pin the Application to the previous fixture Git
commit and verify version 1 and Synced at that SHA. No history
rewrite. This checks a marker, not database or wallet rollback.

Inspect the created container before running it. Sign the source SHA,
image configuration digest and SPDX checksum with an ephemeral Ed25519
key and reject a changed manifest. Trust is scoped to the same job.
No independently trusted builder identity or distribution approval follows.

[First retry](https://github.com/SteveKO00/ledger-guard/actions/runs/52095251091/job/161083227185)
completed Terraform and observed first K3s ready at 24 s and Kind at 47 s.
Warm K3s restarted 11 times, OOM false, and failed after 82 probes.
The failure remains unexplained. Exercise Kind reconciliation independently
first. Use distinct K3s cluster names and omit bundled ingress, load balancer,
metrics and storage on both K3s trials for the control-plane comparison.
These samples are not directly comparable with the original bundled image.

Run 52096127821 passed both Kind samples (59 s and 37 s) and server-side
Pod Security denial. Argo returned ComparisonError with no reason captured.
Isolate reconciliation from external connectivity by serving two synthetic
marker commits on the disposable repo-server loopback. Check the candidate
and baseline SHAs separately. This does not test upstream repository access.

## Verified profile · PR #15

[Run 52141000234](https://github.com/SteveKO00/ledger-guard/actions/runs/52141000234/job/161229697901)
tested 2cbe562. Terraform applied a local queue, returned no drift on
the next plan and destroyed the queue. Three consecutive API probes
succeeded in each trial. Measurements include startup and probe time.

|Engine|First / warm seconds|CPU range across six samples|Container memory MiB|
|---|---:|---:|---:|
|Kind|49 / 39|7.44–284.83%|507.5–512.7|
|K3s with optional components disabled|22 / 17|7.66–59.28%|242.9–308.8|

CPU can span multiple cores. First-run image caches were uncontrolled.
Keep Kind for the controller drill because this is where the restricted
namespace, sync, self-healing and Git rollback were exercised. K3s is a
lighter candidate for this reduced profile. Earlier restarts remain
unexplained. The marker fixture proved rollback from version 2 to 1.
External GitHub reachability from the controller remains unverified.
