# card: L-705ZSB
"""The calibration row of forge/tests/test_log_signature.py, in the folder of the measuring tools. expected from: the same edge E2."""
import os
import sys
from types import SimpleNamespace

import test_log_signature as signature

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))
import calibration

repo = signature.repo


def test_show_signature_moves_no_calibration(repo, monkeypatch, capsys):
    signature.moves_nothing(repo, lambda d, base: calibration.git_part(SimpleNamespace(root=d, since="2000-01-01")), monkeypatch, capsys)
