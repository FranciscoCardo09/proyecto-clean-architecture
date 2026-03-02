#!/bin/bash

trap 'kill 0' EXIT

cd back && go run main.go -repo memory &
cd front && npm run dev &

wait
