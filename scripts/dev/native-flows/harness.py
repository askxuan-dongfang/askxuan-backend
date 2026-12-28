"""Opt-in preview integration. Never display the temporary service DSN in a command."""
import json
import os
from pathlib import Path
import subprocess

from run import ROOT


if __name__ == "__main__":
    work = Path(os.environ["NATIVE_FLOW_LAB"])
    config = json.loads((work / "ai.json").read_text())
    if config["Host"] != "127.0.0.1" or config["Port"] != 28098 or not (work / "run.id").is_file():
        raise SystemExit("Requires the isolated local environment")
    env = {**os.environ, "GOPROXY": "off", "GOMAXPROCS": "2",
           "NATIVE_PREVIEW_TEST_DSN": config["MySQL"]["DataSource"]}
    subprocess.run(["go", "test", "-v", "-count=1", "-p", "1",
                    "-run", "^TestNativeHarnessPreview$", "./services/infrastructure/ai-service/internal/agentops"],
                   cwd=ROOT, env=env, check=True)
