# card: L-643HJZ
"""expected from: the dispatch's edge K1 -- with log.showSignature=true a signed commit's message equals the setting off."""
import test_log_signature as sig
from test_hooks import pp

repo = sig.repo  # pytest finds the fixture as a module attribute; an import of the name reads as unused to lint


def test_prepush_message_ignores_signature(repo):
    d, _ = repo
    seen = []
    for value in ("false", "true"):
        sig.g(d, "config", "log.showSignature", value)
        seen.append(pp.message(d, "HEAD~1"))  # the fixture's signed commit
    assert sig.PRINTED in sig.g(d, "log", "--format=%B")  # control: with the setting on git does print the verifier's lines
    assert seen[0] == seen[1] and "signed" in seen[0]
