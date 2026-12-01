#!/usr/bin/env bash
# Usage: ./gimme-my-input.sh [day] [year]
# Defaults to today's day and year when omitted.

source ./.env

DAY_SHORT=$((10#${1:-$(date +%-d)}))
YEAR=${2:-$(date +%Y)}
DAY_FULL=$(printf "%02d" "$DAY_SHORT")

curl -f "https://adventofcode.com/$YEAR/day/$DAY_SHORT/input" \
  -H "Cookie: session=$COOKIE" \
  -o ./inputs/day$DAY_FULL.txt
