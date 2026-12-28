# card: L-705ZSB
import os
import sys

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))), "forge", "tests"))
import helpers

helpers.quiet_git(os.environ)
