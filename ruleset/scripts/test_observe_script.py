#!/usr/bin/env python3
"""The local telemetry stack (OPS_S12_05): scripts/observe.sh and app.sh --observe.

Run with:
    python -m unittest ruleset/scripts/test_observe_script.py
"""

import re
import subprocess
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent.parent
OBSERVE = ROOT / "scripts" / "observe.sh"
APP = ROOT / "scripts" / "app.sh"


def text(path):
    return path.read_text() if path.exists() else ""


class TestObserveScript(unittest.TestCase):
    def test_the_script_exists_and_is_valid_bash(self):
        self.assertTrue(OBSERVE.exists())
        self.assertEqual(subprocess.run(["bash", "-n", str(OBSERVE)]).returncode, 0)

    def test_the_image_is_pinned_by_digest(self):
        self.assertRegex(text(OBSERVE), r"grafana/otel-lgtm(:[\w.-]+)?@sha256:[0-9a-f]{64}")

    def test_it_picks_docker_or_podman_like_the_other_scripts(self):
        body = text(OBSERVE)
        self.assertIn("RIFTWEAVE_ENGINE", body)
        self.assertIn("docker", body)
        self.assertIn("podman", body)

    def test_it_prints_the_otlp_endpoint_and_the_grafana_url(self):
        body = text(OBSERVE)
        self.assertIn("http://localhost:4318", body)
        self.assertIn("http://localhost:3000", body)
        self.assertIn("OTEL_EXPORTER_OTLP_ENDPOINT", body)

    def test_it_publishes_the_otlp_http_and_grafana_ports(self):
        body = text(OBSERVE)
        for port in ("4318", "3000"):
            self.assertRegex(body, rf"-p\s+\S*{port}:{port}")

    def test_app_sh_can_run_with_the_endpoint_set(self):
        body = text(APP)
        self.assertIn("--observe", body)
        self.assertIn("OTEL_EXPORTER_OTLP_ENDPOINT", body)

    def test_nothing_in_ci_or_the_release_depends_on_it(self):
        for path in (ROOT / ".github").rglob("*.yml"):
            self.assertNotIn("observe.sh", path.read_text(), path.name)


if __name__ == "__main__":
    unittest.main()
