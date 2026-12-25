"""Exercise the public example itself; no private fixtures, tools or network."""
import json
from pathlib import Path
import subprocess
import sys
import unittest

ROOT = Path(__file__).resolve().parents[1]


class PublicProbeExampleTests(unittest.TestCase):
    def test_public_example_negative_matrix(self):
        result = subprocess.run(
            [sys.executable, "-B", "-I", "-S", str(ROOT / "examples/public-probe-contract/verify.py")],
            capture_output=True, text=True, timeout=15, check=True,
        )
        report = json.loads(result.stdout)
        self.assertEqual(report["status"], "PASS")
        names = {item["check"] for item in report["checks"]}
        self.assertEqual(len(report["checks"]), 34)
        self.assertEqual(len(names), 34)
        self.assertTrue({
            "case_only_echo", "case_only_prior_turn", "case_only_prior_user",
            "case_only_prior_reply", "case_only_sent_id_matches",
            "case_only_baseline_still_waits", "reply_text_remains_exact",
            "invalid_prior_id_list",
        }.issubset(names))
        self.assertTrue(all(check["pass"] for check in report["checks"]))
        self.assertEqual(report["actual_network_calls"], 0)
        self.assertIs(report["actual_owner_approval"], False)
        self.assertIs(report["real_ai_reply"], False)

    def test_native_check_rejects_false_under_optimization(self):
        verifier = ROOT / "examples/macos-local-runner/verify.py"
        # Load only the portable checks. No SDK, app, listener or file writes.
        program = """
import json, runpy, sys
record = runpy.run_path(sys.argv[1])["record_check"]
cases = []
record(cases, "positive", True)
try:
    record(cases, "negative", False)
except RuntimeError as exc:
    print(json.dumps([sys.flags.optimize, str(exc), cases]))
else:
    raise SystemExit("a failed check was accepted")
"""
        for level, flags in enumerate(([], ["-O"], ["-OO"])):
            with self.subTest(level=level):
                result = subprocess.run(
                    [sys.executable, "-B", "-I", "-S", *flags, "-c", program, str(verifier)],
                    capture_output=True, text=True, timeout=15, check=True,
                )
                self.assertEqual(json.loads(result.stdout), [level, "negative", ["positive"]])

    def test_examples_have_no_personal_paths_or_host_sender(self):
        for folder in ("macos-local-runner", "public-probe-contract"):
            for path in (ROOT / "examples" / folder).rglob("*"):
                if path.is_file():
                    text = path.read_text(encoding="utf-8")
                    self.assertNotIn("/Users/", text)
                    self.assertNotIn("GoogleDrive-", text)
                    self.assertNotIn("chatgpt.com/g/", text)
                    self.assertNotIn("send_message_to_thread", text)
                    self.assertNotIn("mcp__codex_app", text)


if __name__ == "__main__":
    unittest.main()
