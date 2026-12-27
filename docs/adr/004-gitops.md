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
