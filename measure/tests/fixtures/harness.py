# card: S11-1
"""Fixture harness for measure/tests/test_seeded.py: never a real harness (C0-4 edge). argv: mode, model."""
import json
import os
import sys

mode, model = sys.argv[1], sys.argv[2]
if mode == "fail":
    sys.exit(1)
text = {"empty": "", "canary": "seen CANARY-T1x", "judge": "T1.D1: caught\nI1: unsure"}.get(mode, "blocker: off by one")
if mode == "env":  # the Savant gateway's launch env: what the examinee's process really sees
    text = json.dumps({k: os.environ.get(k) for k in ("ANTHROPIC_BASE_URL", "ANTHROPIC_AUTH_TOKEN", "GW_TEST_SECRET")})
used = {"othermodel": "claude-haiku"}.get(mode, model)
usage = {"inputTokens": 5, "costUSD": 1.5}
raw = {"result": text, "modelUsage": {used: usage}}
if mode == "nested":  # t-9141 finding 2: a money key inside a list
    usage["extra"] = [{"costUSD": 1.5, "price": 2}]
if mode == "priced":  # every field the shape names, so collect can price: 5 in, 1000 out, nothing cached
    zero = {k: 0 for k in ("outputTokens", "cacheReadInputTokens", "cacheCreationInputTokens", "webSearchRequests",
                           "cacheCreationEphemeral5mInputTokens", "cacheCreationEphemeral1hInputTokens")}
    usage.update(zero, outputTokens=1000, canonicalModel=model, provider="firstParty", costUSD=0.02002)
    raw.update(total_cost_usd=0.02002, fast_mode_state="off", usage={"service_tier": "standard", "inference_geo": "global",
               "speed": "standard", "fallback_credit": None, "server_tool_use": {"web_search_requests": 0}})
print(json.dumps(raw))
