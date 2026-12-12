"""Run one scenario with the VedAstro Python SDK."""
import json
import os
from pathlib import Path
import sys

os.environ["VEDASTRO_DISABLE_AUTO_UPDATE"] = "1"
from vedastro import Calculate

config = json.loads(Path(__file__).with_name("scenarios.json").read_text(encoding="utf-8"))
scenarios = config["scenarios"]
if len(sys.argv) != 2 or sys.argv[1] not in scenarios:
    raise SystemExit("Choose a scenario: " + ", ".join(scenarios))

scenario = scenarios[sys.argv[1]]
Calculate.SetTimeout(30)
result = Calculate.call(config["method"], scenario["parameters"])
print(json.dumps({field: result[field] for field in scenario["show"] if field in result}, indent=2))
