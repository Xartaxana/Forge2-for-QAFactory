#!/usr/bin/env bash
# card: L-432ROH..L-435ROH -- series S of forge/specs/20261219-free-request-quality-draft.md (ruling R4: one card per arm)
# order mirrored: before, after, free, after, before, free, before, after
set -u
cd /home/user/Forge2-for-QAFactory
D=/tmp/claude-0/s/381213511738/scratchpad/t-series-1/runs
U=measure/free-path/U3
run() { # id arm card
  local id=$1 arm=$2 card=$3 fa=free+factory
  [ "$arm" = free ] && fa=free
  echo "== $id $arm $(date -u +%H:%M:%S)"
  bash measure/mybooks/stand/stand.sh seed free > $D/$id-seed.log 2>&1 || { echo "seed failed $id"; return 1; }
  ANTHROPIC_MODEL=claude-sonnet-5-5 python3 -B measure/tools/arm.py prepare --project $U/$card --arm $fa --run $id --seed $U/seed > $D/$id-prepare.log 2>&1 || { echo "prepare failed $id"; tail -5 $D/$id-prepare.log; return 1; }
  env -u AWS_ACCESS_KEY_ID -u "AWS_SECRET_""ACCESS_KEY" -u CLAUDE_CODE_MESSAGING_TOKEN -u CLAUDE_CODE_MESSAGING_SOCKET ANTHROPIC_MODEL=claude-sonnet-5-5 python3 -B measure/tools/arm.py launch --prepared /home/user/mybooks-runs/$id/$fa > $D/$id.out 2>&1
  echo "launch exit $? $(date -u +%H:%M:%S)"
}
run sq-1 before card-S-before.yaml
run sq-2 after card-S-after.yaml
run sq-3 free card-n7.yaml
run sq-4 after card-S-after.yaml
run sq-5 before card-S-before.yaml
run sq-6 free card-n7.yaml
run sq-7 before card-S-before.yaml
run sq-8 after card-S-after.yaml
echo done
