import base64
import unittest
from pathlib import Path
from unittest.mock import patch

import cask_pr


ROOT = Path(__file__).resolve().parents[2]
TEMPLATE = (ROOT / "internal/releaseartifact/testdata/cask_v2.rb").read_bytes()
BASE = TEMPLATE.split(b"\n", 1)[1]
ARM = "c" * 64
INTEL = "d" * 64
CANDIDATE = (BASE.replace(b'1.2.3', b'1.3.0', 1)
             .replace(b'b' * 64, ARM.encode()).replace(b'a' * 64, INTEL.encode()))
REPO = "aliyun/elastic-compute-control-cli"
BASE_SHA = "1" * 40
HEAD_SHA = "2" * 40


def pull(**changes):
    return {
        "number": 42, "state": "open", "draft": False,
        "body": "Publish the verified Homebrew Cask.\n\n" + cask_pr.MARKER,
        "user": {"login": "github-actions[bot]", "id": 41898282},
        "base": {"ref": "main", "sha": BASE_SHA, "repo": {"full_name": REPO, "id": 99}},
        "head": {"ref": "automation/homebrew-1.3.0", "sha": HEAD_SHA,
                 "repo": {"full_name": REPO, "id": 99}},
        **changes,
    }


def asset_release(**changes):
    return {
        "tag_name": "v1.3.0", "immutable": True, "draft": False, "prerelease": False,
        "published_at": "2026-12-07T05:46:29Z",
        "assets": [
            {"name": "ecctl_1.3.0_darwin_arm64.tar.gz", "digest": "sha256:" + ARM},
            {"name": "ecctl_1.3.0_darwin_amd64.tar.gz", "digest": "sha256:" + INTEL},
        ],
        **changes,
    }


def run(**changes):
    return {
        "id": 91, "event": "pull_request", "name": "CI", "path": ".github/workflows/ci.yml",
        "head_sha": HEAD_SHA, "head_branch": "automation/homebrew-1.3.0",
        "head_repository": {"full_name": REPO, "id": 99},
        "pull_requests": [{"number": 42, "head": {"sha": HEAD_SHA, "repo": {"id": 99}}}],
        "status": "completed", "conclusion": "action_required",
        **changes,
    }


class CaskPRTest(unittest.TestCase):
    def test_scope_diff_is_bound_to_both_candidate_commits(self):
        path = f"/repos/{REPO}/compare/{BASE_SHA}...{HEAD_SHA}?per_page=1"
        calls = []

        def github(method, endpoint):
            calls.append((method, endpoint))
            return {"files": [{"filename": cask_pr.CASK, "status": "modified"},
                              {"filename": "version.txt", "status": "modified"}]}

        self.assertIsNone(cask_pr.cask_pair(github, REPO, pull()))
        self.assertEqual(calls, [("GET", path)])

    def test_qualification_is_byte_exact_except_version_and_two_checksums(self):
        self.assertTrue(cask_pr.metadata_only(BASE, CANDIDATE, "v1.3.0"))
        self.assertTrue(cask_pr.metadata_only(BASE, CANDIDATE.replace(b'1.3.0', b'1.2.3'), "v1.2.3"))
        for modified in (
            CANDIDATE.replace(b'1.3.0', b'1.1.0'), CANDIDATE + b"\n",
            CANDIDATE.replace(b"oss-cn-beijing", b"oss-cn-hangzhou"),
            CANDIDATE.replace(b'    end', b'    system "false"\n    end', 1),
            CANDIDATE.replace(ARM.encode(), b'g' * 64),
            CANDIDATE.replace(b'  version', b'   version'),
        ):
            with self.subTest(modified=modified[:90]):
                self.assertFalse(cask_pr.metadata_only(BASE, modified, "v1.3.0"))
        self.assertFalse(cask_pr.metadata_only(BASE, BASE, "v1.2.3"))

    def test_immutable_release_renders_both_arch_digests_in_the_trusted_profile(self):
        self.assertEqual(cask_pr.expected_cask(TEMPLATE, asset_release(), "v1.3.0"), CANDIDATE)
        for invalid in (
            asset_release(immutable=False), asset_release(draft=True), asset_release(prerelease=True),
            asset_release(tag_name="v1.3.1"), asset_release(assets=[]),
            asset_release(assets=asset_release()["assets"] * 2),
        ):
            with self.subTest(invalid=invalid), self.assertRaises(ValueError):
                cask_pr.expected_cask(TEMPLATE, invalid, "v1.3.0")

    def test_only_the_release_bot_same_repository_and_marked_branch_qualifies(self):
        self.assertEqual(cask_pr.release_pr_tag(pull(), REPO), "v1.3.0")
        for other in (
            pull(user={"login": "github-actions[bot]", "id": 1}), pull(body="Manual update"),
            pull(draft=True), pull(state="closed"),
            pull(head={**pull()["head"], "repo": {"full_name": "other/fork", "id": 100}}),
            pull(head={**pull()["head"], "ref": "automation/homebrew-1.3.0-rc.1"}),
            pull(base={**pull()["base"], "ref": "other"}),
        ):
            with self.subTest(other=other):
                self.assertIsNone(cask_pr.release_pr_tag(other, REPO))

    def test_ci_run_must_belong_to_current_candidate_and_exact_pr(self):
        self.assertTrue(cask_pr.ci_run_matches(run(), pull(), REPO))
        for other in (
            run(head_sha="3" * 40), run(path=".github/workflows/other.yml"),
            run(event="workflow_dispatch"), run(pull_requests=[]),
            run(pull_requests=[{"number": 7, "head": run()["pull_requests"][0]["head"]}]),
        ):
            with self.subTest(other=other):
                self.assertFalse(cask_pr.ci_run_matches(other, pull(), REPO))

    def test_ci_install_and_required_test_must_actually_succeed(self):
        jobs = [
            {"name": "cask-install", "head_sha": HEAD_SHA, "status": "completed", "conclusion": "success"},
            {"name": "test", "head_sha": HEAD_SHA, "status": "completed", "conclusion": "success"},
            {"name": "windows-updater", "head_sha": HEAD_SHA, "status": "completed", "conclusion": "skipped"},
            {"name": "credential-filesystem-macos", "head_sha": HEAD_SHA, "status": "completed", "conclusion": "skipped"},
        ]
        self.assertTrue(cask_pr.cask_jobs_passed(jobs, HEAD_SHA))
        for other in (jobs[1:], [{**jobs[0], "conclusion": "skipped"}, *jobs[1:]],
                      [{**jobs[0], "head_sha": BASE_SHA}, *jobs[1:]],
                      [{**jobs[0], "conclusion": "failure"}, *jobs[1:]],
                      [*jobs[:-1], {**jobs[-1], "conclusion": "failure"}]):
            with self.subTest(other=other):
                self.assertFalse(cask_pr.cask_jobs_passed(other, HEAD_SHA))

    def test_auto_merge_checks_cask_and_fixture_on_current_main(self):
        current_main = "3" * 40

        def github(method, path):
            if path.endswith("/releases/latest"):
                return asset_release()
            if path.endswith("/git/ref/heads/main"):
                return {"object": {"sha": current_main}}
            raise AssertionError(path)

        def read_file(_github, _repo, ref, path):
            if path == "version.txt":
                return "4" * 40, b"1.3.0\n"
            return ("5" if ref == BASE_SHA else "6") * 40, b"cask"

        with patch.object(cask_pr, "repository_file", side_effect=read_file), self.assertRaises(ValueError):
            cask_pr.verify_merge_base(github, REPO, BASE_SHA, "v1.3.0")

    def test_merge_targets_only_the_verified_head_after_ci(self):
        ci = run(status="completed", conclusion="success", html_url="https://github.com/run")
        jobs = [{"name": name, "status": "completed", "head_sha": HEAD_SHA, "conclusion": conclusion}
                for name, conclusion in cask_pr.REQUIRED_JOBS.items()]
        with (patch.object(cask_pr, "current_pull", return_value=pull()),
              patch.object(cask_pr, "latest_ci", return_value=ci),
              patch.object(cask_pr, "gh", return_value={"jobs": jobs}),
              patch.object(cask_pr, "verify_merge_base") as check_base,
              patch.object(cask_pr.subprocess, "run") as merge):
            cask_pr.merge_after_install(REPO, 42, HEAD_SHA, "v1.3.0")
            check_base.assert_called_once_with(cask_pr.gh, REPO, BASE_SHA, "v1.3.0")
            merge.assert_called_once_with(["gh", "pr", "merge", "42", "--repo", REPO,
                                           "--squash", "--delete-branch", "--match-head-commit", HEAD_SHA],
                                          check=True)

    def test_approves_only_the_current_immutable_release_pr_run(self):
        candidate = pull()
        waiting = run()
        release = asset_release()
        prefix = "/repos/" + REPO
        calls = []

        def github(method, path):
            calls.append((method, path))
            if method == "POST":
                return {}
            if path.startswith(prefix + "/pulls?"):
                return [candidate]
            if path == prefix + "/pulls/42":
                return candidate
            if path == prefix + "/releases/latest":
                return release
            if path.startswith(prefix + "/actions/workflows/ci.yml/runs?"):
                return {"workflow_runs": [waiting]}
            if path == prefix + "/git/ref/heads/main":
                return {"object": {"sha": BASE_SHA}}
            for file, data in (("version.txt", b"1.3.0\n"), (cask_pr.TEMPLATE, TEMPLATE)):
                if path == f"{prefix}/contents/{file}?ref={BASE_SHA}":
                    return {"type": "file", "encoding": "base64", "size": len(data),
                            "sha": "3" * 40, "content": base64.b64encode(data).decode()}
            raise AssertionError(path)

        with patch.object(cask_pr, "cask_pair", return_value=(BASE, CANDIDATE)):
            receipt = cask_pr.approve_waiting_cask(github)
        self.assertEqual(receipt["runId"], 91)
        self.assertEqual(calls[-1], ("POST", prefix + "/actions/runs/91/approve"))
        for invalid in (CANDIDATE.replace(ARM.encode(), b'9' * 64), None):
            calls.clear()
            pair = (BASE, invalid) if invalid else None
            with patch.object(cask_pr, "cask_pair", return_value=pair), self.assertRaises(ValueError):
                cask_pr.approve_waiting_cask(github)
            self.assertTrue(all(method == "GET" for method, _ in calls))


if __name__ == "__main__":
    unittest.main()
