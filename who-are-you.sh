#!/usr/bin/env bash

# Fetch all superheroes JSON and extract the name for id 70
curl -s "https://01.tomorrow-school.ai/assets/superhero/all.json" \
  | jq -r '.[] | select(.id == 70) | .name'
