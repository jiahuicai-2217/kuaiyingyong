#!/bin/bash
echo "Please enter a new package name:"
read name

grep -rl "mh_playlet_server" | xargs -I {} sed -i "" "s|mh_playlet_server|${name}|g" {}

nameForK8s=`echo ${name} | sed "s|_|-|g"`
grep -rl "mh-playlet-server" | xargs -I {} sed -i "" "s|mh-playlet-server|${nameForK8s}|g" {}