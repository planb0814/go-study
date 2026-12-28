#!/bin/bash
tag=$(date +"%Y%m%d%H%M%S")
IMAGE="go-study:${tag}"
docker build -t "$IMAGE" -f Dockerfile .
echo "$IMAGE"
