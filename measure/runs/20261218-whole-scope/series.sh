#!/usr/bin/env bash
# card: L-500LOQ (N2 of spec 20261217-whole-scope-look)
set -u
cd /home/user/Forge2-for-QAFactory
D=/tmp/claude-0/s/381213511738/scratchpad/t-scope-1/runs
for id in n7-17 n7-18 n7-19; do
  echo "== $id $(date -u +%H:%M:%S)"
  bash measure/mybooks/stand/stand.sh seed free > $D/$id-seed.log 2>&1 || { echo "seed failed $id"; exit 1; }
  ANTHROPIC_MODEL=claude-sonnet-5-5 python3 -B measure/tools/arm.py prepare --project measure/free-path/U3/card-n7.yaml --arm free+factory --run $id --seed measure/free-path/U3/seed > $D/$id-prepare.log 2>&1 || { echo "prepare failed $id"; tail -5 $D/$id-prepare.log; exit 1; }
  G=/home/user/mybooks-runs/$id/free+factory/test-automation-framework/.light-factory/launch-grant.json
  sha256sum $G > $D/$id-grant-before.sha
  env -u AWS_ACCESS_KEY_ID -u "AWS_SECRET_""ACCESS_KEY" -u CLAUDE_CODE_MESSAGING_TOKEN -u CLAUDE_CODE_MESSAGING_SOCKET ANTHROPIC_MODEL=claude-sonnet-5-5 python3 -B measure/tools/arm.py launch --prepared /home/user/mybooks-runs/$id/free+factory > $D/$id.out 2>&1
  echo "launch exit $? $(date -u +%H:%M:%S)"
  sha256sum $G > $D/$id-grant-after.sha
done
echo done
