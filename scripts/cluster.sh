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
 kubectl wait --for=condition=Ready nodes --all --timeout=180s
 echo "cluster=$1 startup_seconds=$((SECONDS-start))"
 for _ in 1 2 3;do
   kubectl get --raw=/readyz | grep -q ok
   docker stats --no-stream --format '{{.Name}} cpu={{.CPUPerc}} memory={{.MemUsage}}' "$2"
   sleep 2
 done
 echo "cluster=$1 readiness=3/3"
}
start=$SECONDS
k3_started=yes
k3d cluster create "$name" --no-lb --api-port 127.0.0.1:16443 --wait --timeout 180s --kubeconfig-update-default=false
k3d kubeconfig get "$name" >"$KUBECONFIG"
measure k3s "k3d-$name-server-0"
k3d cluster delete "$name"
k3_started=no
export KUBECONFIG="$work/kindconfig"
start=$SECONDS
kind_started=yes
kind create cluster --name "$name" --wait 180s --kubeconfig "$KUBECONFIG"
measure kind "$name-control-plane"
[[ $(kubectl config current-context) == "kind-$name" ]]
kubectl create namespace argocd
kubectl create namespace ledger-demo
kubectl apply --server-side -n argocd -f "$work/argo.yaml" > /dev/null
kubectl rollout status -n argocd statefulset/argocd-application-controller --timeout=300s
kubectl rollout status -n argocd deployment/argocd-repo-server --timeout=300s
revision=$(git rev-parse HEAD)
kubectl apply -f - <<YAML
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: ledger
  namespace: argocd
spec:
  project: default
  source:
    repoURL: https://github.com/SteveKO00/ledger-guard.git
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
 for i in {1..80};do
  if [[ $(kubectl -n ledger-demo get configmap ledger-marker -o jsonpath='{.data.mode}' 2>/dev/null) == lab ]];then return;fi
  sleep 3
 done
 kubectl -n argocd get application ledger -o jsonpath='{.status.conditions}'
 return 1
}
wait_for_marker
kubectl -n ledger-demo patch configmap ledger-marker --type merge -p '{"data":{"mode":"drill"}}'
wait_for_marker
echo 'Argo CD sync and self-healing verified'
