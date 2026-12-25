import shutil
import subprocess
import tomllib
import unittest
from pathlib import Path


class AppSpecTest(unittest.TestCase):
    def test_script_prints_greeting(self):
        data = tomllib.loads(Path("pyproject.toml").read_text(encoding="utf-8"))
        script = next(iter(data["project"]["scripts"]))
        executable = shutil.which(script)
        self.assertIsNotNone(executable)
        result = subprocess.run([executable], capture_output=True, text=True, check=False)
        self.assertEqual(result.returncode, 0)
        self.assertIn("Hello from", result.stdout)
