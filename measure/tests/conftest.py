# card: L-705ZSB
import os
import sys

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))), "forge", "tests"))
import helpers

helpers.quiet_git(os.environ)


@pytest.fixture(autouse=True)
def no_real_home(tmp_path_factory, monkeypatch):
    """No test sees the real home folder: the setting there sends to the owner's repository."""
    home = str(tmp_path_factory.mktemp("home"))
    monkeypatch.setenv("HOME", home)
    monkeypatch.setenv("USERPROFILE", home)
    monkeypatch.delenv("XDG_CONFIG_HOME", raising=False)  # git reads it before HOME
