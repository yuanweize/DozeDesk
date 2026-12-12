#!/usr/bin/env python3
"""Check repository-local Markdown/HTML link targets and Markdown heading anchors.

Developer-only check; no network, external libraries, application state or
runtime dependencies. This is not a full CommonMark parser or external URL checker.
"""
import argparse
from pathlib import Path
import re
import sys
from urllib.parse import unquote, urlsplit

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parents[1],
                    help="repository or extracted distribution root")
ROOT = parser.parse_args().root.resolve()
if not (ROOT / "README.md").is_file():
    parser.error("root must contain README.md")
DOCS = sorted([*ROOT.glob("*.md"), *ROOT.glob("docs/**/*.md"),
               *ROOT.glob(".github/**/*.md")])
LINK = re.compile(r'\]\(([^\s)]+)(?:\s+"[^"]*")?\)|\b(?:href|src)="([^"]+)"')
HEADING = re.compile(r"^#{1,6}\s+(.+?)\s*#*\s*$")

def lines_outside_fences(path):
    fence = None
    for line in path.read_text(encoding="utf-8").splitlines():
        stripped = line.lstrip()
        match = re.match(r"^(`{3,}|~{3,})", stripped)
        if match:
            marker = match.group(1)
            if fence is None:
                fence = marker
            elif marker[0] == fence[0] and len(marker) >= len(fence):
                fence = None
            continue
        if fence is None:
            yield line

def anchors(path):
    result = set()
    counts = {}
    for line in lines_outside_fences(path):
        match = HEADING.match(line)
        if not match:
            continue
        slug = re.sub(r"[^\w\s-]", "", match.group(1).lower()).replace(" ", "-")
        n = counts.get(slug, 0)
        counts[slug] = n + 1
        result.add(slug if n == 0 else f"{slug}-{n}")
    return result

errors = []
checked = 0
for doc in DOCS:
    for line in lines_outside_fences(doc):
        for match in LINK.finditer(line):
            link = match.group(1) or match.group(2)
            url = urlsplit(link.strip("<>"))
            if url.scheme or url.netloc:
                continue
            target = (doc.parent / unquote(url.path)).resolve() if url.path else doc
            # All repository documentation links must resolve inside the checkout.
            if not target.is_relative_to(ROOT) or not target.exists():
                errors.append(f"{doc.relative_to(ROOT)}: missing local target {link}")
            elif url.fragment and target.is_file() and target.suffix == ".md":
                if unquote(url.fragment) not in anchors(target):
                    errors.append(f"{doc.relative_to(ROOT)}: missing heading {link}")
            checked += 1
if errors:
    print("\n".join(errors), file=sys.stderr)
    sys.exit(1)
print(f"PASS: {len(DOCS)} Markdown files; {checked} local link/image targets and Markdown anchors checked.")
