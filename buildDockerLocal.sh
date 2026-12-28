#!/bin/bash
IMAGE="go-study:local"
docker build -t "$IMAGE" -f Dockerfile .
echo "$IMAGE"
