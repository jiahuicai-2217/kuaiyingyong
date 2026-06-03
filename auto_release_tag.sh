#!/bin/bash
echo "Please enter the module name(api|cron|frontend):"
read name

# 如果用户输入为空，则默认设置为 "api"
if [ -z "$name" ]; then
  name="api"
  # cp -f ./configs/app_online.json ./configs/app.json
fi

currentTime=$(date  "+%Y%m%d%H%M")

tagNanme="release-"$currentTime"-"$name

git tag $tagNanme
git push origin $tagNanme