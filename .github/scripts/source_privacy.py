"""Check each incoming commit without echoing sensitive lines or identities.

Run locally with python3 .github/scripts/source_privacy.py $(git rev-parse origin/main HEAD)
"""

import ipaddress
from itertools import chain
import re
import subprocess
import sys


INTERNAL = re.compile(rb"ali(?:baba|yun)-inc\b", re.I)
ACCESS_KEY = re.compile(rb"(?<![a-zA-Z0-9])LTAI[a-zA-Z0-9]{12,28}(?![a-zA-Z0-9])")
EXAMPLES = {b"LTAIExampleOnly123456789", b"LTAIabcdefghijklmnop"}
SOURCE_IP = re.compile(rb"\bsource[ _-]?ip[\"']?\s*[:=]\s*[\"']?(\d{1,3}(?:\.\d{1,3}){3})\b", re.I)
HUNK = re.compile(rb"^(@@+) (?:-\d+(?:,\d+)? )+\+(\d+)")


def findings(data):
    if INTERNAL.search(data):
        yield "internal domain"
    if any(key not in EXAMPLES for key in ACCESS_KEY.findall(data)):
        yield "access key ID"
    for address in SOURCE_IP.findall(data):
        try:
            ip = ipaddress.IPv4Address(address.decode("ascii"))
        except ValueError:
            continue
        if ip.is_global:
            yield "public source IP"
            break


def git(*args):
    return subprocess.check_output(["git", *args], stderr=subprocess.PIPE)


def added_lines(sha):
    # Combined diffs show merge resolutions. Each parent has a prefix column.
    patch = git("show", "--format=", "--cc", "--no-color", "--no-renames", "--text",
                "--no-ext-diff", "--no-textconv", "--unified=0", sha)
    columns = 0
    for line in patch.split(b"\n"):
        if line.startswith(b"diff "):
            columns = 0
        elif not columns and line.startswith(b"+++ "):
            path = line[4:].removeprefix(b"b/").rstrip(b"\t")
            yield "filename", path
            if re.fullmatch(rb"[\w./-]+", path) and not any(findings(path)):
                filename = path.decode("ascii")
            else:
                filename = "<file>"
        elif hunk := HUNK.match(line):
            columns = len(hunk[1]) - 1
            number = int(hunk[2])
        elif columns and line and not line.startswith(b"\\"):
            prefix = line[:columns]
            if prefix == b"+" * columns:
                yield f"{filename}:{number}", line[columns:]
            if b"-" not in prefix:
                number += 1


def scan(base, head):
    if not re.fullmatch("[0-9a-f]{40}", head):
        raise ValueError
    # Manual runs have no push range. Inspect the selected commit in that case.
    if not base:
        commits = [head]
    else:
        if not re.fullmatch("[0-9a-f]{40}", base):
            raise ValueError
        commits = git("rev-list", head if base == "0" * 40 else f"{base}..{head}").decode().splitlines()
    failed = False
    for sha in commits:
        identity = git("show", "-s", "--format=%an <%ae>%x00%cn <%ce>%x00%B", sha)
        author, committer, message = identity.split(b"\0", 2)
        fields = (("author", author), ("committer", committer), ("message", message))
        for location, data in chain(fields, added_lines(sha)):
            for reason in findings(data):
                print(f"{sha[:12]} {location}: {reason}")
                failed = True
    if failed:
        print("Use synthetic examples and a private commit email. Correct each flagged commit.")
    return int(failed)


if __name__ == "__main__":
    try:
        sys.exit(scan(*sys.argv[1:]))
    except (ValueError, subprocess.CalledProcessError):
        print("Unable to inspect the requested Git history.", file=sys.stderr)
        sys.exit(2)
