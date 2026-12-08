#!/bin/bash
# Paint a real blue primary screen (spaces, so BCE is not required), print a
# marker, run the given command, then stay up so the restore can be read.
tty > "$1"
shift
s=$(printf '%120s' '')
printf '\033[44m'
i=0
while [ "$i" -lt 50 ]; do
  printf '%s\n' "$s"
  i=$((i + 1))
done
printf '\033[HPRIMARY_MARKER\n'
"$@"
sleep 6
