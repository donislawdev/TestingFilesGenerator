# This Source Code Form is subject to the terms of the Mozilla Public
# License, v. 2.0. If a copy of the MPL was not distributed with this
# file, You can obtain one at https://mozilla.org/MPL/2.0/.

"""Write the entry of a release for the official MCP Registry.

server.json in the root of the repository is that entry with no version in it,
so a release never has to remember one more file. pypi.yml calls this once the
wheels are on PyPI:

    python registry.py 1.2.3 server.json out.json

It refuses what the registry would refuse, or would take and get wrong. An
entry is there for good: a version of it can be hidden later, never changed.
"""

from __future__ import annotations

import json
import re
import sys
from pathlib import Path

from assemble import PACKAGE as HERE
from assemble import _project

# The Python version of a wheel can carry a release candidate. The registry
# takes only what PyPI has, and PyPI only gets stable releases.
STABLE = re.compile(r"\d+\.\d+\.\d+")
PLACEHOLDER = "0.0.0-development"
PACKAGE = "testing-files-generator"
# A longer description is refused by the registry's schema.
LONGEST = 100


def faults(server: dict, version: str, readme: str, scripts: dict) -> list[str]:
    """Every reason not to send this entry."""
    found = []
    if not STABLE.fullmatch(version):
        found.append(f"{version} is not a stable version, such as 1.2.3")
    name = server.get("name", "")
    owned = re.findall(r"mcp-name:\s*(\S+)", readme)
    if owned != [name]:
        found.append(f"the README of the package has to say mcp-name: {name} exactly once, and it says {owned}. "
                     "The registry reads that line to see that the package is ours")
    packages = server.get("packages", [])
    if [p.get("identifier") for p in packages] != [PACKAGE]:
        found.append(f"the entry has to name one package, {PACKAGE}")
    held = [server.get("version"), *(p.get("version") for p in packages)]
    if set(held) != {PLACEHOLDER}:
        found.append(f"server.json holds the versions {held}. It has to say {PLACEHOLDER}, because the release "
                     "writes its own")
    if not 0 < len(server.get("description", "")) <= LONGEST:
        found.append(f"the description has to be 1 to {LONGEST} characters long")
    if PACKAGE not in scripts:
        found.append(f"the package has no command {PACKAGE}, and an assistant app starts it as uvx {PACKAGE}")
    return found


def entry(server: dict, version: str) -> dict:
    """The entry with the version of the release in it."""
    return {**server, "version": version,
            "packages": [{**package, "version": version} for package in server["packages"]]}


def main(argv: list[str]) -> int:
    if len(argv) != 3:
        print("usage: registry.py VERSION SERVER_JSON OUT", file=sys.stderr)
        return 2
    version, source, out = argv
    server = json.loads(Path(source).read_text(encoding="utf-8"))
    readme = (HERE / "README.md").read_text(encoding="utf-8")
    found = faults(server, version, readme, _project(HERE)["scripts"])
    for fault in found:
        print(f"::error::{fault}.", file=sys.stderr)
    if found:
        return 1
    Path(out).write_text(json.dumps(entry(server, version), indent=2) + "\n", encoding="utf-8", newline="\n")
    print(f"{server['name']} {version}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
