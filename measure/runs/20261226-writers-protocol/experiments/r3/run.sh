#!/bin/bash
# card: L-677NVY
# One TLC run of the model spec draft's text, as extract.py wrote it into $WP_SCRATCH/m.
# usage: WP_SCRATCH=<folder> FORGE_TLA_JAR=<tla2tools.jar> run.sh <run> <module> [cap seconds]; the output goes to $WP_SCRATCH/<run>.out
cd "$WP_SCRATCH/m" || exit 2
timeout "${3:-120}" java -XX:+UseParallelGC -cp "$FORGE_TLA_JAR" tlc2.TLC -deadlock -coverage 1 -workers 2 -metadir "$WP_SCRATCH/meta-$1" -config "$1.cfg" "$2" > "../$1.out" 2>&1
echo "$1 exit $? | $(grep -E 'states generated, .* distinct' "../$1.out" | tail -1) | $(grep -m1 -E '^Finished in' "../$1.out") | $(grep -E 'Invariant .* is violated' "../$1.out" | tr '\n' ' ')"
