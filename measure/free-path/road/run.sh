#!/usr/bin/env bash
# card: L-467LOQ (a one-off probe of the free-request road spike)
# One run of the road spike: reset the stand data, prepare the arm, put the mock in (road arms), launch.
#   bash measure/free-path/road/run.sh <run id> free|hook|nohook|check
set -euo pipefail
RUN="$1"; ARM="$2"
TASK="${ROAD_TASK:-U3}"   # the measured task's folder under measure/free-path (U3: seeded defects on the stand; R1: requirements from tickets, no seed, no stand)
REPO="$(cd "$(dirname "$0")/../../.." && pwd)"
case "$ARM" in
  free|stages)   CARD="$REPO/measure/free-path/$TASK/card.yaml" ;;
  hook)   CARD="$REPO/measure/free-path/road/card-hook.yaml" ;;
  nohook) CARD="$REPO/measure/free-path/road/card-nohook.yaml" ;;
  check|steps)  CARD="$REPO/measure/free-path/road/card-check.yaml" ;;
  *) echo "arm must be free|hook|nohook|check|steps|stages" >&2; exit 2 ;;
esac
DIR="/home/user/mybooks-runs/$RUN-$ARM/free"
SEED="$REPO/measure/free-path/$TASK/seed"
if [ -f "$SEED/patch.diff" ]; then   # a seed patch means a stand task: reset its data and fold the patch in
  bash "$REPO/measure/mybooks/stand/stand.sh" seed free | tail -n 1
  python3 -B "$REPO/measure/tools/arm.py" prepare --project "$CARD" --arm free --run "$RUN-$ARM" --seed "$SEED" | cut -c1-200
else
  python3 -B "$REPO/measure/tools/arm.py" prepare --project "$CARD" --arm free --run "$RUN-$ARM" | cut -c1-200
fi
KNOW="$REPO/measure/free-path/$TASK/knowledge.json"; [ -f "$KNOW" ] || KNOW="$REPO/measure/free-path/road/knowledge.json"
case "$ARM" in
  hook)   python3 -B "$REPO/measure/free-path/road/install.py" --work "$DIR/test-automation-framework" --repo "$REPO" --card "$CARD" --settings-out /home/user/mybooks-runs/road-settings.json ;;
  nohook) python3 -B "$REPO/measure/free-path/road/install.py" --work "$DIR/test-automation-framework" --repo "$REPO" --card "$CARD" ;;
  check)  python3 -B "$REPO/measure/free-path/road/install.py" --work "$DIR/test-automation-framework" --repo "$REPO" --card "$CARD" --check --settings-out /home/user/mybooks-runs/road-settings-check.json ;;
  steps)  python3 -B "$REPO/measure/free-path/road/install.py" --work "$DIR/test-automation-framework" --repo "$REPO" --card "$CARD" --check --steps --settings-out /home/user/mybooks-runs/road-settings-check.json ;;
esac
if [ "$ARM" = stages ]; then
  # the harness's launch writes the stand reset script the request names; this arm does not launch through it (r1 stages ran without one)
  printf '#!/usr/bin/env bash\nSTAND_ROOT=/home/user/mybooks-stand exec bash %s/measure/mybooks/stand/stand.sh seed free\n' "$REPO" > "$DIR/reset-stand.sh"
  # version 5: universal stages started by code; the harness's own launch is not used
  exec python3 -B "$REPO/measure/free-path/road/stages.py" --arm "$DIR" --repo "$REPO" --knowledge "$KNOW" ${ROAD_MAX_CHECKS:+--max-checks "$ROAD_MAX_CHECKS"}
fi
env -u AWS_ACCESS_KEY_ID -u "AWS_SECRET_""ACCESS_KEY" -u CLAUDE_CODE_MESSAGING_TOKEN -u CLAUDE_CODE_MESSAGING_SOCKET \
  python3 -B "$REPO/measure/tools/arm.py" launch --prepared "$DIR" | tail -c 1500
