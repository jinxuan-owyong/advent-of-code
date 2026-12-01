#!/usr/bin/sh
set -e
if [ -z "$2" ]
then
    year=$(date '+%Y')
else
    year="$2"
fi
if [ -z "$1" ]
then
    day=$(TZ=':US/Eastern' date '+%-d')
else
    day="$1"
fi

session_path="$(dirname $0)/session"
session=$(cat "$session_path")
year_path=$(dirname $0)/$year
day_path=$year_path/$(printf %02d $day)

mkdir -p $day_path
set -x
curl -H "Cookie: session=$session" "https://adventofcode.com/${year}/day/${day}/input" > $day_path/puzzle.in
touch $day_path/1.in
cp $year/template.go $day_path/main.go

echo "| $day |   |   |   |" >> $year_path/README.md
