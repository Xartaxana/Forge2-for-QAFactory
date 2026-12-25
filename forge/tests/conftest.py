# card: L-662XHI
import os

# A test's `git commit` started detached maintenance, whose lock changed .git under a copytree (L-662XHI, CI run 51744802536).
_count = os.environ.get("GIT_CONFIG_COUNT") or "0"
if _count.isdecimal():  # else left as it is: git names a bogus count itself
    for _i, (_key, _value) in enumerate((("maintenance.auto", "false"), ("gc.auto", "0")), int(_count)):
        os.environ["GIT_CONFIG_KEY_%d" % _i], os.environ["GIT_CONFIG_VALUE_%d" % _i] = _key, _value
    os.environ["GIT_CONFIG_COUNT"] = str(int(_count) + 2)
