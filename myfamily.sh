#!/bin/bash

# Проверка HERO_ID
if [ -z "$HERO_ID" ]; then
    echo "Please set HERO_ID"
    exit 1
fi

# Получаем relatives и выводим в одну строку
curl -s https://01.tomorrow-school.ai/assets/superhero/all.json \
| jq -r --arg id "$HERO_ID" '.[] | select(.id == ($id|tonumber)) | .connections.relatives' \
| tr -d '\n'

echo

