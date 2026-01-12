#!/bin/sh
curl -s https://01.tomorrow-school.ai/assets/superhero/all.json |
jq -r '.[]
  | select(.id == (env.HERO_ID | tonumber))
  | .connections.relatives'
