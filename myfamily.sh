#!/bin/bash
curl -s https://01.tomorrow-school.ai/assets/superhero/all.json | jq ".[] | select(.id | tostring == \"$HERO_ID\") | .connections.relatives" | sed 's/^"//;s/"$//'w
