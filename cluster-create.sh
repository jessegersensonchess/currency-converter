#!/bin/bash
if [[ "$1" == "delete" ]]
then
 kind delete cluster --name dev
 kind get clusters
fi

kind create cluster --name dev --config kind-config.yaml
kubectl cluster-info --context kind-dev
kubectl get nodes
kubectl get pods -A
kind load docker-image currency-converter:208c896 --name dev
kubectl create namespace local-services
kubectl apply -f currency-converter.yaml
# kubectl get pods -n local-services -w
kubectl wait \
  --namespace local-services \
  --for=condition=Available \
  deployment/currency-converter \
  --timeout=120s

kubectl get svc -n local-services
kubectl get endpointslice -n local-services
docker port dev-control-plane

URL='http://localhost:31880/convert/usd/czk/1?format=text'

echo "Waiting for currency-converter..."

for i in {1..60}; do
    if curl --fail --silent --show-error "$URL"; then
        echo
echo ""
        echo "SUCCESS: currency-converter is ready"
		echo ""
        exit 0
    fi

    sleep 1
done

echo "currency-converter did not become ready" >&2
exit 1
