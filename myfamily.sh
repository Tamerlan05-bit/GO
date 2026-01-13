#!/bin/bash

# Проверяем, что HERO_ID задан
if [ -z "$HERO_ID" ]; then
    echo "Please set HERO_ID"
    exit 1
fi

# Получаем relatives из JSON
curl -s https://01.tomorrow-school.ai/assets/superhero/all.json \
| jq -r --arg id "$HERO_ID" '.[] | select(.id == ($id|tonumber)) | .connections.relatives' \
| paste -sd '\\n' -

echo

