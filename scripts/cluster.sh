#!/usr/bin/env bash
set -euo pipefail
[[ -z "${DOCKER_HOST:-}" && $(docker context show) == default ]]
[[ "$(docker context inspect default --format '{{.Endpoints.docker.Host}}')" == unix:///var/run/docker.sock ]]
work=$(mktemp -d)
export KUBECONFIG="$work/kube" HOME="$work"
name="lg-$(openssl rand -hex 4)"
kind(){ "$work/kind" "$@"; }
k3d(){ "$work/k3d" "$@"; }
kind_started=no
k3_started=no
cleanup(){
 if [[ "$kind_started" == yes ]];then kind delete cluster --name "$name" || true;fi
 if [[ "$k3_started" == yes ]];then k3d cluster delete "$name" || true;fi
 rm -rf "$work"
}
trap cleanup EXIT
get(){
 curl --retry 3 -fsSL "$2" -o "$work/$1"
 echo "$3  $work/$1" | sha256sum -c -
}
get kind https://github.com/kubernetes-sigs/kind/releases/download/v0.33.0/kind-linux-amd64 aee6151561422756b764a4ae28e7f44cda5af5a9eead3cc9985112b1de8d8e0d
get k3d https://github.com/k3d-io/k3d/releases/download/v5.9.0/k3d-linux-amd64 06d8f25bc3a971c4eb29e0ff08429b180402db0f4dec838c9eac427e296800a0
get argo.yaml https://raw.githubusercontent.com/argoproj/argo-cd/v3.6.7/manifests/install.yaml d66136c93d0bb5af563e5dc784dfdf1276e13a2e2dbcd559454c84ebebcfbb04
chmod 700 "$work/kind" "$work/k3d"
measure(){
 local deadline=$((SECONDS+180)) consecutive=0 probes=0
 kubectl wait --for=condition=Ready nodes --all --timeout=180s
 echo "cluster=$1 sample=$sample node_ready_seconds=$((SECONDS-start))"
 while ((SECONDS < deadline));do
   probes=$((probes+1))
   if kubectl --request-timeout=4s get --raw=/readyz 2>/dev/null | grep -qx ok;then
     consecutive=$((consecutive+1))
     docker stats --no-stream --format '{{.Name}} cpu={{.CPUPerc}} memory={{.MemUsage}}' "$2"
   else
     consecutive=0
     docker inspect --format 'state={{.State.Status}} restarts={{.RestartCount}} oom={{.State.OOMKilled}}' "$2"
   fi
   if ((consecutive==3));then
     echo "cluster=$1 sample=$sample ready_seconds=$((SECONDS-start)) probes=$probes"
     return 0
   fi
   sleep 2
 done
 echo "cluster=$1 readiness timeout probes=$probes"
 docker inspect --format 'exit={{.State.ExitCode}} oom={{.State.OOMKilled}} restarts={{.RestartCount}}' "$2"
 # Emit only allowlisted failure classes. Raw logs may contain credentials.
 docker logs --tail 500 "$2" 2>&1 | grep -Eio 'level=fatal|panic:|operation not permitted|permission denied|address already in use|no space left|failed to start [a-z-]+|cgroup|iptables|nftables|flannel|network policy|containerd|kubelet|failed to find [a-z-]+|certificate has expired|unknown authority|no such file|read-only file system|out of memory|invalid argument' | sort | uniq -c || true
 return 1
}
for sample in first warm;do
 export KUBECONFIG="$work/kindconfig-$sample"
 start=$SECONDS
 kind_started=yes
 kind create cluster --name "$name" --wait 180s --kubeconfig "$KUBECONFIG"
 measure kind "$name-control-plane"
 if [[ $sample == first ]];then
   kind delete cluster --name "$name"
   kind_started=no
 fi
done
[[ $(kubectl config current-context) == "kind-$name" ]]
kubectl create namespace argocd
kubectl create namespace ledger-demo
kubectl label namespace ledger-demo pod-security.kubernetes.io/enforce=restricted
if kubectl run prohibited -n ledger-demo --image=registry.k8s.io/pause:3.10 --overrides='{"spec":{"containers":[{"name":"prohibited","image":"registry.k8s.io/pause:3.10","securityContext":{"privileged":true}}]}}' --dry-run=server 2>"$work/denied";then exit 1;fi
grep -q 'violates PodSecurity' "$work/denied"
echo 'Pod Security denied privileged pod'
# Preload the exact Redis image from the checksum-verified upstream manifest.
# Host pull retries avoid transient node registry failures; no image substitution.
redis_image=$(awk '/^[[:space:]]+image: .*redis:/ {print $2}' "$work/argo.yaml" | sort -u)
[[ $(printf '%s\n' "$redis_image" | wc -l) == 1 && -n "$redis_image" ]]
for attempt in 1 2 3; do
 if docker pull "$redis_image" >"$work/redis-pull.log" 2>&1; then break; fi
 if [[ $attempt == 3 ]]; then
   grep -Eio 'toomanyrequests|rate limit|unauthorized|denied|manifest unknown|not found|timeout|connection reset|no such host|certificate|no space left' "$work/redis-pull.log" | sort | uniq -c || true
   exit 1
 fi
 sleep "$((attempt*5))"
done
kind load docker-image "$redis_image" --name "$name"
kubectl apply --server-side -n argocd -f "$work/argo.yaml" > /dev/null
kubectl rollout status -n argocd statefulset/argocd-application-controller --timeout=300s
kubectl rollout status -n argocd deployment/argocd-repo-server --timeout=300s
# A ready controller is not sufficient when its Redis dependency is unavailable.
# Fail before submitting the application if Redis cannot become ready.
if ! kubectl rollout status -n argocd deployment/argocd-redis --timeout=300s; then
 kubectl -n argocd get pods -l app.kubernetes.io/name=argocd-redis -o custom-columns=NAME:.metadata.name,PHASE:.status.phase,READY:.status.containerStatuses[*].ready,WAITING:.status.containerStatuses[*].state.waiting.reason || true
 kubectl -n argocd get events --field-selector involvedObject.kind=Pod -o custom-columns=REASON:.reason,TYPE:.type | sort | uniq -c || true
 exit 1
fi
echo 'Argo CD Redis rollout verified'
# Serve only two synthetic marker revisions on the repo-server loopback.
repo="$work/markers"
git init -q -b lab "$repo"
mkdir -p "$repo/infra/gitops/config"
marker=infra/gitops/config/marker.yaml
sed 's/version: "2"/version: "1"/' "$marker" >"$repo/$marker"
git -C "$repo" add .
git -C "$repo" -c user.name=lab -c user.email=lab@example.invalid commit -qm baseline
previous=$(git -C "$repo" rev-parse HEAD)
cp "$marker" "$repo/$marker"
git -C "$repo" -c user.name=lab -c user.email=lab@example.invalid commit -qam candidate
revision=$(git -C "$repo" rev-parse HEAD)
git -C "$repo" bundle create "$work/marker.bundle" --all
repo_exec(){
 kubectl -n argocd exec -i deployment/argocd-repo-server -c argocd-repo-server -- "$@"
}
repo_exec sh -ec 'cat >/tmp/marker.bundle
git clone --bare /tmp/marker.bundle /tmp/marker.git
git daemon --detach --listen=127.0.0.1 --base-path=/tmp --export-all /tmp/marker.git' <"$work/marker.bundle"
sleep 1
repo_exec git ls-remote git://127.0.0.1/marker.git HEAD </dev/null | grep -q "$revision"
kubectl apply -f - <<YAML
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: ledger
  namespace: argocd
spec:
  project: default
  source:
    repoURL: git://127.0.0.1/marker.git
    targetRevision: $revision
    path: infra/gitops/config
  destination:
    server: https://kubernetes.default.svc
    namespace: ledger-demo
  syncPolicy:
    automated:
      selfHeal: true
      prune: false
YAML
wait_for_marker(){
 for i in {1..45};do
  if [[ $(kubectl -n ledger-demo get configmap ledger-marker -o jsonpath='{.data.mode}:{.data.version}' 2>/dev/null) == "lab:$1" && $(kubectl -n argocd get application ledger -o jsonpath='{.status.sync.revision}:{.status.sync.status}' 2>/dev/null) == "$2:Synced" ]];then return;fi
  sleep 3
 done
 echo "Argo CD marker convergence timeout: expected version=$1 revision=$2"
 # Only allowlisted status fields; do not print raw manifests or logs.
 kubectl -n argocd get application ledger -o jsonpath='sync={.status.sync.status} revision={.status.sync.revision} health={.status.health.status} operation={.status.operationState.phase} reconciled={.status.reconciledAt}{"\n"}' || true
 kubectl -n ledger-demo get configmap ledger-marker -o jsonpath='marker_mode={.data.mode} marker_version={.data.version}{"\n"}' || true
 kubectl -n argocd get pods -o custom-columns=NAME:.metadata.name,PHASE:.status.phase,READY:.status.containerStatuses[*].ready,RESTARTS:.status.containerStatuses[*].restartCount || true
 kubectl -n argocd get application ledger -o jsonpath='{.status.conditions[*].type}{"\n"}' || true
 kubectl -n argocd get application ledger -o jsonpath='{.status.conditions[*].message}' | grep -Eio 'connection refused|no such host|unsupported protocol|authentication required|permission denied|not found|failed to fetch|failed to list refs|deadline exceeded|restricted|not permitted|unable to resolve|repository inaccessible|failed to generate manifest|certificate|redirect|unknown revision' || true
 return 1
}
echo 'Checking initial Argo CD sync'
wait_for_marker 2 "$revision"
echo 'Initial Argo CD sync verified; testing self-heal'
kubectl -n ledger-demo patch configmap ledger-marker --type merge -p '{"data":{"mode":"drill"}}'
wait_for_marker 2 "$revision"
echo 'Argo CD sync and self-healing verified'


kubectl -n argocd patch application ledger --type merge -p "{\"spec\":{\"source\":{\"targetRevision\":\"$previous\"}}}"
wait_for_marker 1 "$previous"
echo 'Argo CD reverted to prior Git revision'

kind delete cluster --name "$name"
kind_started=no
for sample in first warm;do
 name="lg-$(openssl rand -hex 4)"
 export KUBECONFIG="$work/kube-$sample"
 start=$SECONDS
 k3_started=yes
 k3d cluster create "$name" --no-lb --api-port 127.0.0.1:16443 --wait --timeout 180s \
   --k3s-arg '--disable=traefik,servicelb,metrics-server,local-storage@server:*' \
    --kubeconfig-update-default=false
 k3d kubeconfig get "$name" >"$KUBECONFIG"
 measure k3s "k3d-$name-server-0"
 k3d cluster delete "$name"
 k3_started=no
done
