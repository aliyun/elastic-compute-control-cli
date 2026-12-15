import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


CHECK = Path(__file__).with_name("source_privacy.py").resolve()
DOMAIN = "alibaba" + "-inc.com"
KEY = "LTAI" + "Ab12" * 5


class SourcePrivacyTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
        self.env.update(GIT_CONFIG_GLOBAL=os.devnull, GIT_CONFIG_NOSYSTEM="1",
                        GIT_AUTHOR_NAME="Test", GIT_COMMITTER_NAME="Test",
                        GIT_AUTHOR_EMAIL="a@example.com", GIT_COMMITTER_EMAIL="c@example.com")
        self.git("init", "-q")
        self.base = self.commit("legacy@" + DOMAIN)

    def git(self, *args, **env):
        return subprocess.check_output(["git", *args], cwd=self.root,
                                       env={**self.env, **env}).decode().strip()

    def commit(self, content, message="update", **env):
        (self.root / "fixture").write_text(content + "\n", encoding="utf-8")
        self.git("add", "fixture")
        self.git("commit", "-qm", message, "--allow-empty", **env)
        return self.git("rev-parse", "HEAD")

    def check_range(self, expected_code, base=None):
        result = subprocess.run([sys.executable, "-B", str(CHECK), self.base if base is None else base,
                                 self.git("rev-parse", "HEAD")], cwd=self.root,
                                env=self.env, capture_output=True, text=True)
        log = result.stdout + result.stderr
        self.assertEqual(result.returncode, expected_code, log)
        for value in (DOMAIN, KEY, "8.8.8.8", "private-text"):
            self.assertNotIn(value, log)
        return log

    def test_ignore_old_history_removed_lines_and_examples(self):
        self.commit("LTAIExampleOnly123456789|source ip: 192.0.2.1\n"
                    "LTAIabcdefghijklmnop\nsource ip: 127.0.0.1\ngitlab.example.com")
        self.check_range(0)

    def test_detect_added_then_removed_values_without_printing_them(self):
        sha = self.commit("private-text\n++ https://gitlab." + DOMAIN.upper()
                          + "/private-text\n" + KEY + "|source ip: " + "8.8.8.8")
        self.commit("clean")
        log = self.check_range(1)
        for expected in (sha[:12], "fixture:2", "fixture:3", "internal domain",
                         "access key ID", "source IP"):
            self.assertIn(expected, log)

    def test_author_committer_and_message_including_co_author(self):
        email = "private-text@" + DOMAIN
        self.commit("safe", GIT_AUTHOR_EMAIL=email)
        self.commit("safe", GIT_COMMITTER_EMAIL=email)
        self.commit("safe", "change\n\nCo-authored-by: Test <" + email + ">")
        log = self.check_range(1)
        for field in ("author", "committer", "message"):
            self.assertIn(field, log)

    def test_missing_base_fails_closed(self):
        self.check_range(2, "1" * 40)

    def test_manual_run_and_initial_push(self):
        self.commit("safe")
        self.check_range(0, "")
        self.assertIn("internal domain", self.check_range(1, "0" * 40))

    def test_merge_resolution(self):
        self.git("checkout", "-qb", "topic")
        self.commit("topic")
        self.git("checkout", "-qb", "target", self.base)
        (self.root / "other").write_text("ok\n")
        self.git("add", "other")
        self.git("commit", "-qm", "target")
        self.git("merge", "--no-commit", "--no-ff", "topic")
        self.commit("private-text@" + DOMAIN)
        self.assertIn("fixture:1", self.check_range(1))
