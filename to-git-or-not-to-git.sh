#!/usr/bin/env bash

curl -s "https://01.tomorrow-school.ai/assets/superhero/all.json" \
| jq '.[] | select(.id == 170) | .name'
| jq '.[] | select(.id == 170) | .power'
| jq '.[] | select(.id == 170) | .gender'