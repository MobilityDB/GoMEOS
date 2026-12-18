#!/usr/bin/env python3
#
# This MobilityDB code is provided under The PostgreSQL License.
# Copyright (c) 2020-2026, Université libre de Bruxelles and MobilityDB
# contributors
#
# Permission to use, copy, modify, and distribute this software and its
# documentation for any purpose, without fee, and without a written
# agreement is hereby granted, provided that the above copyright notice and
# this paragraph and the following two paragraphs appear in all copies.
#
# IN NO EVENT SHALL UNIVERSITE LIBRE DE BRUXELLES BE LIABLE TO ANY PARTY FOR
# DIRECT, INDIRECT, SPECIAL, INCIDENTAL, OR CONSEQUENTIAL DAMAGES, INCLUDING
# LOST PROFITS, ARISING OUT OF THE USE OF THIS SOFTWARE AND ITS DOCUMENTATION,
# EVEN IF UNIVERSITE LIBRE DE BRUXELLES HAS BEEN ADVISED OF THE POSSIBILITY
# OF SUCH DAMAGE.
#
# UNIVERSITE LIBRE DE BRUXELLES SPECIFICALLY DISCLAIMS ANY WARRANTIES,
# INCLUDING, BUT NOT LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY
# AND FITNESS FOR A PARTICULAR PURPOSE. THE SOFTWARE PROVIDED HEREUNDER IS ON
# AN "AS IS" BASIS, AND UNIVERSITE LIBRE DE BRUXELLES HAS NO OBLIGATIONS TO
# PROVIDE MAINTENANCE, SUPPORT, UPDATES, ENHANCEMENTS, OR MODIFICATIONS.
#

"""The licence banner of every source file of GoMEOS, read from the root LICENSE.

It mirrors tools/license/banner.py of MobilityDB (#body_lines, #style_of, #render,
#stamp, #tracked, #main), with the root LICENSE as the one source of the text: a Go
file carries the banner as a block comment, a Python or shell file as a hash comment,
each followed by one empty line. The generators (tools/codegen.py, tools/objectgen.py)
open every file they write with render("go").

    python3 tools/license_banner.py --check   list the source files without the banner
    python3 tools/license_banner.py --stamp   give the banner to every source file
"""

from __future__ import annotations

import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
STARS = "*" * 77


def body_lines() -> list[str]:
    """The lines of the root LICENSE, the text of the banner."""
    return (ROOT / "LICENSE").read_text(encoding="utf-8").rstrip("\n").split("\n")


def style_of(path: str) -> str | None:
    """The comment style of a source file: go, hash, or None for a file without a banner."""
    if path.endswith(".go"):
        return "go"
    if path.endswith((".py", ".sh")):
        return "hash"
    return None


def render(style: str) -> str:
    """The banner in a comment style, followed by one empty line."""
    if style == "go":
        body = "\n".join(" *" + (" " + line if line else "") for line in body_lines())
        return f"/{STARS}\n *\n{body}\n *\n {STARS}/\n\n"
    body = "\n".join("#" + (" " + line if line else "") for line in body_lines())
    return f"#\n{body}\n#\n\n"


def _after_shebang(text: str) -> tuple[str, str]:
    if text.startswith("#!"):
        shebang, _, rest = text.partition("\n")
        return shebang + "\n", rest
    return "", text


def stamp(text: str, banner: str) -> str | None:
    """The text with the banner at its top, after a shebang line; None when it carries it."""
    head, rest = _after_shebang(text)
    return None if rest.startswith(banner) else head + banner + rest


def tracked() -> list[str]:
    """The tracked files that carry a banner."""
    out = subprocess.run(["git", "-C", str(ROOT), "ls-files"], check=True,
                         capture_output=True, text=True).stdout
    return [p for p in out.split("\n") if p and style_of(p) is not None]


def main(argv: list[str]) -> int:
    if argv not in (["--check"], ["--stamp"]):
        print(__doc__, file=sys.stderr)
        return 2
    missing = []
    for path in tracked():
        file = ROOT / path
        stamped = stamp(file.read_text(encoding="utf-8"), render(style_of(path)))
        if stamped is None:
            continue
        missing.append(path)
        if argv == ["--stamp"]:
            file.write_text(stamped, encoding="utf-8")
    if argv == ["--check"]:
        for path in missing:
            print(f"no licence banner: {path}")
        return 1 if missing else 0
    print(f"stamped {len(missing)} files")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
