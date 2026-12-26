"""Check the Fabric walkthroughs without starting peers or orderers."""
import json
import os
from pathlib import Path
import re
import shlex
import shutil
import subprocess
import sys
import tempfile
import unittest


ROOT = Path(__file__).resolve().parents[1]
EDITIONS = (ROOT, ROOT / "en")


def example(page, needle):
    blocks = re.findall(r"^```bash\n(.*?)^```", page.read_text(), re.M | re.S)
    block, = [block for block in blocks if needle in block]
    return block


def run_shell(script, **env):
    # Only shell builtins, local substitutes, and this interpreter are available.
    prefix = f'python3() {{ {shlex.quote(sys.executable)} -B "$@"; }}\n'
    with tempfile.TemporaryDirectory() as work:
        return subprocess.run(
            ["/bin/bash", "-c", prefix + script], cwd=work, timeout=8,
            capture_output=True, text=True, env={"PATH": "/nonexistent", **env},
        )


class FabricExamplesTest(unittest.TestCase):
    def test_join_requires_all_three_orderers(self):
        stubs = """
curl() { echo "$port" >&2; [[ "$port" != "$FAIL_PORT" ]] || return 22; }
make() { echo "$*"; }
sleep() { :; }
"""
        for root in EDITIONS:
            script = example(root / "09_fabric_deploy/start_docker.md", "--retry 12")
            with self.subTest(root=root):
                success = run_shell(stubs + script)
                self.assertEqual(0, success.returncode, success.stderr)
                ports = ["9443", "10443", "11443"]
                self.assertEqual(ports, success.stderr.splitlines()[:3])
                self.assertIn("channel_test", success.stdout)
                for port in ports:
                    result = run_shell(stubs + script, FAIL_PORT=port)
                    self.assertNotEqual(0, result.returncode, port)
                    self.assertIn(port, result.stderr)
                    self.assertNotIn("channel_test", result.stdout)

    def test_exp02_approvals_before_commit(self):
        stubs = """
make() { echo "$*"; }
docker() { echo "$READINESS"; return "$STATUS"; }
"""
        for root in EDITIONS:
            page = root / "10_fabric_op/chaincode_v2.md"
            script = example(page, "chaincode checkcommitreadiness")
            with self.subTest(root=root):
                self.assertNotIn("make -j1 cc_test", page.read_text())
                check = script.split("chaincode checkcommitreadiness", 1)[1].split("\nFABRIC")[0]
                self.assertIn('--version "$CC_INIT_VERSION" --sequence 1 --init-required', check)
                self.assertIn("OR ('Org1MSP.member','Org2MSP.member')", check)
                self.assertIn("--output json", check)
            approved = {"Org1MSP": True, "Org2MSP": True}
            for approvals, status, ok in (
                (approved, 0, True),
                (approved, 1, False),
                ({**approved, "Org1MSP": False}, 0, False),
                ({**approved, "Org2MSP": False}, 0, False),
                ({"Org1MSP": True}, 0, False),
                ({**approved, "Org2MSP": "true"}, 0, False),
            ):
                with self.subTest(root=root, approvals=approvals, status=status):
                    result = run_shell(stubs + script, READINESS=json.dumps({"approvals": approvals}), STATUS=str(status))
                    self.assertEqual(ok, result.returncode == 0, result.stderr)

    def test_initialization_depends_on_version(self):
        for root in EDITIONS:
            for name in ("chaincode_v2.md", "best_practice.md"):
                text = (root / "10_fabric_op" / name).read_text()
                with self.subTest(root=root, page=name):
                    self.assertIn("--init-required", text)
                    self.assertIn("--isInit", text)
                    self.assertRegex(text, r"(?i)(同一版本|版本不变|same version|version is unchanged)")
                    self.assertRegex(text, r"(?i)(不能再|不要再|不得再|do not .*again|must not .*again)")

    @unittest.skipUnless(shutil.which("go"), "Go toolchain required")
    def test_startup_failures_are_visible_to_the_caller(self):
        examples = sorted((ROOT / "11_app_dev/examples").glob("example*/main.go"))
        self.assertEqual(6, len(examples))
        snippets = [root / "11_app_dev" / f for root in EDITIONS
                    for f in ("chaincode.md", "chaincode_example01.md")]
        entries = set()
        for path in examples + snippets:
            entry, = re.findall(r"^func main\(\) \{.*?^\}", path.read_text(), re.M | re.S)
            entries.add(entry)
        self.assertEqual(1, len(entries))
        main = entries.pop().replace("contractapi.NewChaincode(&SmartContract{})", "construct()")
        stubs = """
package main
import ("fmt"; "os")
type chaincode struct{}
func construct() (chaincode, error) {
    if os.Args[1] == "construct" { return chaincode{}, fmt.Errorf("construct failed") }
    return chaincode{}, nil
}
func (chaincode) Start() error {
    if os.Args[1] == "start" { return fmt.Errorf("start failed") }
    return nil
}
"""
        if "log." in main:
            stubs = stubs.replace('import (', 'import ("log"; ')
        with tempfile.TemporaryDirectory() as work:
            env = dict(os.environ, GOPROXY="off", GOWORK="off", GOTOOLCHAIN="local")
            (Path(work) / "main.go").write_text(stubs + main)
            subprocess.run(["go", "build", "-o", "app", "main.go"], cwd=work, env=env, check=True)
            for stage in ("construct", "start", "ok"):
                with self.subTest(stage=stage):
                    p = subprocess.run(["./app", stage], cwd=work, capture_output=True, text=True)
                    self.assertEqual(stage == "ok", p.returncode == 0)
                    if stage != "ok":
                        self.assertIn(stage + " failed", p.stderr)
