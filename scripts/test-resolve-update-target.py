"""Offline regression fixtures for the exact-version release gate."""

import json
import os
import runpy
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path


SCRIPT = Path(__file__).with_name("resolve-update-target.py")
resolve = runpy.run_path(str(SCRIPT))["resolve"]


def release(tag, draft=False):
    return {"tag_name": tag, "draft": draft, "published_at": None if draft else "2026-12-29T00:00:00Z", "prerelease": True}


class GateTests(unittest.TestCase):
    def test_previous_public_release_does_not_verify_new_version(self):
        eligible, reason = resolve("0.0.32", "200", [release("0.0.31")], "200", release("0.0.1"))
        self.assertFalse(eligible)
        self.assertIn("0.0.31", reason)

    def test_draft_is_not_public(self):
        self.assertFalse(resolve("0.0.32", "200", [release("0.0.32", draft=True), release("0.0.31")], "200", release("0.0.1"))[0])

    def test_public_prerelease_matches_expected_even_with_newer_draft(self):
        self.assertTrue(resolve("0.0.32", "200", [release("0.0.33", draft=True), release("0.0.32")], "200", release("0.0.1"))[0])

    def test_newer_public_release_is_not_target(self):
        self.assertFalse(resolve("0.0.32", "200", [release("0.0.33"), release("0.0.32")], "200", release("0.0.1"))[0])

    def test_missing_or_draft_baseline(self):
        for status, baseline in (("404", None), ("200", release("0.0.1", draft=True))):
            with self.subTest(status=status):
                self.assertFalse(resolve("0.0.32", "200", [release("0.0.32")], status, baseline)[0])

    def test_empty_list_and_already_on_baseline(self):
        self.assertFalse(resolve("0.0.32", "200", [], "200", release("0.0.1"))[0])
        self.assertFalse(resolve("0.0.1", "200", [release("0.0.1")], "200", release("0.0.1"))[0])

    def test_fail_on_invalid_expected_and_metadata(self):
        with self.assertRaisesRegex(ValueError, "expected_version"):
            resolve("0.0.32\nnew_output=true", "200", [release("0.0.32")], "200", release("0.0.1"))
        with self.assertRaisesRegex(ValueError, "invalid release list"):
            resolve("0.0.32", "200", {}, "200", release("0.0.1"))
        with self.assertRaisesRegex(ValueError, "invalid published release"):
            resolve("0.0.32", "200", [release("untrusted\ntext")], "200", release("0.0.1"))
        with self.assertRaisesRegex(ValueError, "unexpected baseline"):
            resolve("0.0.32", "200", [release("0.0.32")], "200", release("0.0.2"))

    def test_http_errors_are_failures_not_holds(self):
        for status in ("403", "429", "500"):
            with self.subTest(status=status):
                with self.assertRaisesRegex(ValueError, f"release list request failed \\(HTTP {status}\\)"):
                    resolve("0.0.32", status, None, "200", release("0.0.1"))
                with self.assertRaisesRegex(ValueError, f"baseline release request failed \\(HTTP {status}\\)"):
                    resolve("0.0.32", "200", [release("0.0.32")], status, None)


class EntryPointTests(unittest.TestCase):
    def run_gate(self, mode, expected="0.0.32", latest="0.0.31", list_status="200", corrupt=False):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            releases, baseline = root / "list", root / "base"
            output, summary = root / "output", root / "summary"
            releases.write_text("private fixture marker" if corrupt else json.dumps([release(latest)]))
            baseline.write_text(json.dumps(release("0.0.1")))
            proc = subprocess.run(
                [sys.executable, str(SCRIPT), "--mode", mode, "--expected", expected,
                 "--releases-status", list_status, "--releases-file", str(releases),
                 "--baseline-status", "200", "--baseline-file", str(baseline)],
                env={**os.environ, "GITHUB_OUTPUT": str(output), "GITHUB_STEP_SUMMARY": str(summary)},
                capture_output=True, text=True, check=False,
            )
            return proc, output.read_text() if output.exists() else "", summary.read_text()

    def test_push_hold_skips_matrix(self):
        proc, output, summary = self.run_gate("push")
        self.assertEqual(proc.returncode, 0)
        self.assertEqual(output, "eligible=false\nexpected=0.0.32\n")
        self.assertIn("HOLD: expected 0.0.32", summary)
        self.assertIn("No upgrade was verified", summary)

    def test_manual_hold_fails(self):
        proc, output, summary = self.run_gate("workflow_dispatch")
        self.assertEqual(proc.returncode, 1)
        self.assertEqual(output, "")
        self.assertIn("HOLD: expected 0.0.32", summary)

    def test_ready_does_not_claim_upgrade(self):
        proc, output, summary = self.run_gate("workflow_dispatch", latest="0.0.32")
        self.assertEqual(proc.returncode, 0)
        self.assertEqual(output, "eligible=true\nexpected=0.0.32\n")
        self.assertIn("READY", summary)
        self.assertNotIn("PASS", summary)

    def test_malformed_or_http_error_never_discloses_body(self):
        for status in ("200", "403"):
            proc, output, summary = self.run_gate("push", list_status=status, corrupt=True)
            self.assertEqual(proc.returncode, 1)
            self.assertEqual(output, "")
            self.assertIn("FAIL", summary)
            self.assertNotIn("private fixture marker", proc.stdout + proc.stderr + summary)
            if status == "403":
                self.assertIn("HTTP 403", summary)


if __name__ == "__main__":
    unittest.main()
