#!/bin/bash

SERVICE_NAME=$1
COUNT=$2

if [ -z "$SERVICE_NAME" ] || [ -z "$COUNT" ]; then
    echo "Usage: bash scale.sh <service_name> <number_of_instances>"
    exit 1
fi

echo "Scaling $SERVICE_NAME to $COUNT instances..."
docker compose up -d --scale "$SERVICE_NAME"="$COUNT"

echo "Reloading Nginx to refresh DNS/Upstream list..."
# SIGHUP tells Nginx to reload config and DNS without dropping connections
docker compose exec nginx nginx -s reload

echo "Done. Traffic is now being balanced across $COUNT instances."