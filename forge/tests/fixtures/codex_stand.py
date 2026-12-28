# card: L-705ZSB
"""The pinned catalog of the Codex stand-in and the adapter wrapped around it, shared by both test folders."""
import hashlib
import json
from pathlib import Path

# spec G3: the fake's bundled catalog with every entry in direct tool mode, by json.dumps with default separators, no extra key
DIRECT = json.dumps({"models": [{"slug": "m-1", "tool_mode": "direct", "supports_search_tool": False, "apply_patch_tool_type": None,
                                 "multi_agent_version": None, "experimental_supported_tools": []}]})
SHA = hashlib.sha256(DIRECT.encode("ascii")).hexdigest()
FAKE = str(Path(__file__).parent / "fake_codex.py")


def wrap(tools):
    """The adapter as a real process with the stand-in's catalog pinned: the one value a child cannot take by patch."""
    return ("import sys; sys.path.insert(0, %r); import codex_arm; codex_arm.CATALOG_SHA256 = %r; "
            "sys.exit(codex_arm.main(sys.argv[1:]))" % (str(tools), SHA))
