#!/bin/bash

minikube start --driver=docker
minikube addons enable metrics-server
minikube addons enable dashboard
minikube addons enable ingress
minikube addons enable ingress-dns

## configure local dns
# sudo ln -sf /run/systemd/resolve/stub-resolv.conf /etc/resolv.conf
# ip route get $(minikube ip) | grep dev | awk '{print $3}'
# sudo resolvectl dns <interface> $(minikube ip)
# sudo resolvectl domain <interface> "~test"

helm install redis oci://registry-1.docker.io/bitnamicharts/redis -f redis.yaml

minikube image load vitdevelop/distributed_websocket:latest
helm install chat ./chart
