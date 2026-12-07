"""Scope the release Cask checks to the exact bot PR and immutable release."""

import argparse
import base64
import json
import os
from pathlib import Path
import re
import subprocess
import time
from urllib.parse import urlencode


REPOSITORY = "aliyun/elastic-compute-control-cli"
CASK = "Casks/ecctl.rb"
TEMPLATE = "internal/releaseartifact/testdata/cask_v2.rb"
MARKER = "<!-- ecctl-release-cask-ci:v1 -->"
BRANCH = "automation/homebrew-"
STABLE = r"(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)"
SHA = re.compile(r"[a-f0-9]{40}")
DIGEST = re.compile(r"sha256:([a-f0-9]{64})")
VERSION_LINE = re.compile(rb'^([ \t]*version ")(' + STABLE.encode() + rb')(")$', re.M)
SHA_LINE = re.compile(rb'^([ \t]*sha256 ")([a-f0-9]{64})(")$', re.M)
REQUIRED_JOBS = {
    "test": "success",
    "cask-install": "success",
    "windows-updater": "skipped",
    "credential-filesystem-macos": "skipped",
}


def require(condition, message):
    if not condition:
        raise ValueError(message)


def version(tag):
    require(isinstance(tag, str) and len(tag) <= 48 and re.fullmatch("v" + STABLE, tag),
            "A stable release tag is required")
    return tag[1:]


def metadata(data):
    versions, checksums = VERSION_LINE.findall(data), SHA_LINE.findall(data)
    require(len(versions) == 1 and len(checksums) == 2 and b"\r" not in data and b"\x00" not in data,
            "Cask must contain one version and two SHA-256 lines")
    return tuple(map(int, versions[0][1].split(b".")))


def mask_metadata(data):
    data = VERSION_LINE.sub(rb"\1<version>\3", data)
    return SHA_LINE.sub(rb"\1<checksum>\3", data)


def metadata_only(base, candidate, tag):
    if base is None:
        return False
    try:
        target = tuple(map(int, version(tag).split(".")))
        return (base != candidate and metadata(base) <= metadata(candidate) == target
                and mask_metadata(base) == mask_metadata(candidate))
    except ValueError:
        return False


def expected_cask(template, release, tag):
    stable = version(tag)
    require(release.get("tag_name") == tag and release.get("immutable") is True
            and release.get("draft") is False and release.get("prerelease") is False
            and release.get("published_at"), "Expected an immutable published stable GitHub Release")

    def archive_digest(arch):
        name = f"ecctl_{stable}_darwin_{arch}.tar.gz"
        assets = [asset for asset in release["assets"] if asset["name"] == name]
        match = DIGEST.fullmatch(assets[0].get("digest") or "") if len(assets) == 1 else None
        require(match, f"GitHub Release must have one SHA-256 for {name}")
        return match[1].encode()

    metadata(template)
    lines = template.splitlines(keepends=True)
    require(lines[0].startswith(b"# ecctl Homebrew Cask v2")
            and b"    on_arm do\n" in lines and b"    on_intel do\n" in lines
            and lines.index(b"    on_arm do\n") < lines.index(b"    on_intel do\n"),
            "Unexpected trusted Cask fixture")
    # The fixture uses the same arm-then-intel order as releaseartifact.ConvertCask.
    checksums = iter((archive_digest("arm64"), archive_digest("amd64")))
    rendered = VERSION_LINE.sub(lambda m: m[1] + stable.encode() + m[3], b"".join(lines[1:]))
    return SHA_LINE.sub(lambda m: m[1] + next(checksums) + m[3], rendered)


def release_pr_tag(pull, repository):
    head, base = pull["head"], pull["base"]
    user = pull.get("user") or {}
    branch = head["ref"]
    if (repository != REPOSITORY or pull.get("state") != "open" or pull.get("draft")
            or type(pull["number"]) is not int or pull["number"] <= 0
            or user.get("id") != 41898282 or user.get("login") != "github-actions[bot]"
            or MARKER not in (pull.get("body") or "").splitlines()
            or base["ref"] != "main" or not branch.startswith(BRANCH)
            or any((ref.get("repo") or {}).get("full_name") != repository
                   or not SHA.fullmatch(ref.get("sha") or "") for ref in (head, base))
            or head["repo"]["id"] != base["repo"]["id"]):
        return None
    tag = "v" + branch.removeprefix(BRANCH)
    try:
        version(tag)
    except ValueError:
        return None
    return tag


def ci_run_matches(run, pull, repository):
    head = pull["head"]
    repo = run.get("head_repository") or {}
    return (type(run.get("id")) is int and run["id"] > 0
            and run.get("event") == "pull_request" and run.get("name") == "CI"
            and run.get("path") == ".github/workflows/ci.yml"
            and run.get("head_sha") == head["sha"] and run.get("head_branch") == head["ref"]
            and repo.get("full_name") == repository and repo.get("id") == head["repo"]["id"]
            and any(ref["number"] == pull["number"] and ref["head"]["sha"] == head["sha"]
                    and ref["head"]["repo"]["id"] == head["repo"]["id"]
                    for ref in run.get("pull_requests") or []))


def cask_jobs_passed(jobs, head_sha):
    results = [(job["name"], job["conclusion"]) for job in jobs
               if job["name"] in REQUIRED_JOBS and job.get("head_sha") == head_sha
               and job.get("status") == "completed"]
    return sorted(results) == sorted(REQUIRED_JOBS.items())


def latest_ci(github, repository, pull):
    query = urlencode({"event": "pull_request", "head_sha": pull["head"]["sha"], "per_page": 30})
    runs = github("GET", f"/repos/{repository}/actions/workflows/ci.yml/runs?{query}")["workflow_runs"]
    return max((run for run in runs if ci_run_matches(run, pull, repository)),
               key=lambda run: run["id"], default=None)


def repository_file(github, repository, ref, path):
    blob = github("GET", f"/repos/{repository}/contents/{path}?ref={ref}")
    require(blob.get("type") == "file" and blob.get("encoding") == "base64"
            and 0 < blob["size"] <= 65536 and SHA.fullmatch(blob["sha"]), f"Invalid {path} blob")
    data = base64.b64decode(blob["content"])
    require(len(data) == blob["size"], f"Incomplete {path} blob")
    return blob["sha"], data


def cask_pair(github, repository, pull):
    base, head = pull["base"]["sha"], pull["head"]["sha"]
    require(SHA.fullmatch(base) and SHA.fullmatch(head), "Invalid Cask comparison commits")
    comparison = github("GET", f"/repos/{repository}/compare/{base}...{head}?per_page=1")
    files = comparison["files"]
    if len(files) != 1 or files[0]["filename"] != CASK or files[0]["status"] not in ("modified", "added"):
        return None
    before = repository_file(github, repository, base, CASK)[1] if files[0]["status"] == "modified" else None
    after_sha, after = repository_file(github, repository, head, CASK)
    require(files[0].get("sha") == after_sha, "Cask PR file changed during verification")

    # A GitHub contents read can resolve a symlink. Check both Git tree modes.
    for ref in (base, head) if before is not None else (head,):
        tree = github("GET", f"/repos/{repository}/git/commits/{ref}")["tree"]["sha"]
        require(SHA.fullmatch(tree), "Invalid Cask commit tree")
        directory = next((entry for entry in github("GET", f"/repos/{repository}/git/trees/{tree}")["tree"]
                          if entry["path"] == "Casks"), None)
        require(directory and directory["mode"] == "040000" and SHA.fullmatch(directory["sha"]),
                "Invalid Casks tree")
        entries = github("GET", f"/repos/{repository}/git/trees/{directory['sha']}")["tree"]
        if not any(entry["path"] == "ecctl.rb" and entry["mode"] == "100644" for entry in entries):
            return None
    return before, after


def verified_cask(github, repository, pull, tag, after, release=None):
    stable = version(tag)
    base = pull["base"]["sha"]
    require(repository_file(github, repository, base, "version.txt")[1] == (stable + "\n").encode(),
            "Version on the target branch no longer matches the Cask release")
    if release is None:
        release = github("GET", f"/repos/{repository}/releases/tags/{tag}")
    template = repository_file(github, repository, base, TEMPLATE)[1]
    require(after == expected_cask(template, release, tag),
            "Cask differs from the trusted profile or immutable release SHA-256 values")
    return after


def gh(method, path):
    response = subprocess.check_output(["gh", "api", "--method", method, path.removeprefix("/")])
    return json.loads(response)


def current_pull(github, repository, number, head_sha):
    require(type(number) is int and number > 0 and SHA.fullmatch(head_sha), "Invalid Cask PR candidate")
    pull = github("GET", f"/repos/{repository}/pulls/{number}")
    require(pull["number"] == number and pull["head"]["sha"] == head_sha, "Cask PR head changed")
    return pull


def approve_waiting_cask(github):
    """Approve one authenticated release Cask run with ARUN's GitHub credential."""
    repository = REPOSITORY
    path = f"/repos/{repository}"
    pulls = github("GET", f"{path}/pulls?state=open&base=main&per_page=100")
    candidates = [(pull, tag) for pull in pulls if (tag := release_pr_tag(pull, repository))]
    if not candidates:
        return {"status": "idle"}
    release = github("GET", f"{path}/releases/latest")
    candidates = [(pull, tag) for pull, tag in candidates if tag == release["tag_name"]]
    require(len(candidates) <= 1, "Multiple PRs for the latest Cask release")
    if not candidates:
        return {"status": "idle"}

    pull, tag = candidates[0]
    run = latest_ci(github, repository, pull)
    if not run or "action_required" not in (run["status"], run.get("conclusion")):
        return {"status": "idle"}
    pair = cask_pair(github, repository, pull)
    require(pair is not None, "Cask automation PR contains changes outside its regular Cask file")
    verified_cask(github, repository, pull, tag, pair[1], release)
    main_sha = github("GET", f"{path}/git/ref/heads/main")["object"]["sha"]
    require(repository_file(github, repository, main_sha, "version.txt")[1] == (version(tag) + "\n").encode(),
            "Cask approval no longer matches the released version on main")
    live = current_pull(github, repository, pull["number"], pull["head"]["sha"])
    require(release_pr_tag(live, repository) == tag and live["base"]["sha"] == pull["base"]["sha"],
            "Cask PR changed during approval")
    current = latest_ci(github, repository, live)
    if not current or current["id"] != run["id"] or "action_required" not in (current["status"], current.get("conclusion")):
        return {"status": "idle"}
    github("POST", f"{path}/actions/runs/{run['id']}/approve")
    return {"status": "approved", "prNumber": pull["number"], "runId": run["id"], "tag": tag}


def verify_merge_base(github, repository, base, tag):
    path = f"/repos/{repository}"
    latest = github("GET", f"{path}/releases/latest")
    main_ref = f"{path}/git/ref/heads/main"
    main_sha = github("GET", main_ref)["object"]["sha"]
    require(SHA.fullmatch(main_sha) and latest["tag_name"] == tag
            and repository_file(github, repository, main_sha, "version.txt")[1] == (version(tag) + "\n").encode(),
            "Cask merge candidate no longer matches the latest release on main")
    if main_sha != base:
        for file in (CASK, TEMPLATE):
            require(repository_file(github, repository, main_sha, file)[0]
                    == repository_file(github, repository, base, file)[0],
                    f"{file} on main changed after the Cask was verified")
    require(github("GET", main_ref)["object"]["sha"] == main_sha, "main changed during Cask merge preflight")


def merge_after_install(repository, number, head_sha, tag):
    require(repository == REPOSITORY and SHA.fullmatch(head_sha), "Invalid Cask merge candidate")
    deadline = time.monotonic() + 20 * 60
    previous = None
    while time.monotonic() < deadline:
        pull = current_pull(gh, repository, number, head_sha)
        if pull.get("merged") is True:
            print(f"Cask PR #{number} is already merged", flush=True)
            return
        require(release_pr_tag(pull, repository) == tag, "Cask PR is no longer the expected release candidate")
        run = latest_ci(gh, repository, pull)
        state = (run["status"], run.get("conclusion")) if run else ("missing", None)
        if state != previous:
            print(f"Cask CI for PR #{number}: {state[0]} {state[1] or ''}", flush=True)
            previous = state
        if run and run["status"] == "completed" and run.get("conclusion") != "action_required":
            require(run["conclusion"] == "success", f"Cask CI failed: {run['html_url']}")
            jobs = gh("GET", f"/repos/{repository}/actions/runs/{run['id']}/jobs?filter=latest")["jobs"]
            require(cask_jobs_passed(jobs, head_sha), "Cask install and all required checks did not pass")
            verify_merge_base(gh, repository, pull["base"]["sha"], tag)
            subprocess.run(["gh", "pr", "merge", str(number), "--repo", repository, "--squash",
                            "--delete-branch", "--match-head-commit", head_sha], check=True)
            return
        time.sleep(15)
    raise ValueError(f"Cask CI for PR #{number} did not finish in 20 minutes")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)
    diff = sub.add_parser("metadata-only")
    diff.add_argument("base", type=Path)
    diff.add_argument("candidate", type=Path)
    diff.add_argument("tag")
    for name in ("scope", "verify"):
        command = sub.add_parser(name)
        command.add_argument("--event", type=Path, required=True)
        command.add_argument("--output", type=Path, required=True)
    merge = sub.add_parser("merge")
    merge.add_argument("--pull", type=int, required=True)
    merge.add_argument("--head", required=True)
    merge.add_argument("--tag", required=True)
    args = parser.parse_args()

    if args.command == "metadata-only":
        print("true" if metadata_only(args.base.read_bytes(), args.candidate.read_bytes(), args.tag) else "false")
        return
    repository = os.environ["GITHUB_REPOSITORY"]
    if args.command == "merge":
        merge_after_install(repository, args.pull, args.head, args.tag)
        return

    event_pull = json.loads(args.event.read_text())["pull_request"]
    pull = current_pull(gh, repository, event_pull["number"], event_pull["head"]["sha"])
    tag = release_pr_tag(pull, repository)
    pair = cask_pair(gh, repository, pull) if tag else None
    fast = pair is not None and metadata_only(*pair, tag)
    if args.command == "scope":
        with args.output.open("a") as output:
            output.write(f"fast={'true' if fast else 'false'}\n")
        return
    require(fast, "PR no longer qualifies for release Cask validation")
    args.output.write_bytes(verified_cask(gh, repository, pull, tag, pair[1]))
    print(version(tag))


if __name__ == "__main__":
    try:
        main()
    except (ValueError, subprocess.CalledProcessError) as error:
        raise SystemExit(str(error)) from error
