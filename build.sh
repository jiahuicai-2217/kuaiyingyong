#!/bin/bash

docker build -t mh_playlet_server_api --build-arg BUILD_PATH=/api .
docker build -t mh_playlet_server_cron --build-arg BUILD_PATH=/cron .
docker build -t mh_playlet_server_frontend --build-arg BUILD_PATH=/frontend .