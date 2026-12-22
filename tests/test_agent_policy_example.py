"""Run the signing-policy example printed in the AI agents section."""

import re
import unittest
from decimal import Decimal
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
SECTIONS = [
    ROOT / "15_frontiers" / "ai_agents_blockchain.md",
    ROOT / "en" / "15_frontiers" / "ai_agents_blockchain.md",
]


def load_example(path):
    blocks = re.findall(r"^```python\n(.*?)^```$", path.read_text(encoding="utf-8"), re.M | re.S)
    source = next(block for block in blocks if "class Policy:" in block)
    namespace = {"__name__": "policy_example"}
    exec(compile(source, str(path), "exec"), namespace)
    return namespace


class AgentPolicyExampleTests(unittest.TestCase):
    def test_policy_checks_and_returns_the_same_plan(self):
        for path in SECTIONS:
            with self.subTest(section=path):
                example = load_example(path)
                plan_type, violation = example["Plan"], example["PolicyViolation"]
                policy = example["Policy"](
                    chain_id=1,
                    allowed_calls=frozenset({("0xrouter", "swap")}),
                    per_tx_limit=Decimal(10),
                    daily_limit=Decimal(15),
                )
                plan = plan_type(1, "0xrouter", "swap", Decimal(10))
                self.assertIs(policy.authorize(plan), plan)

                rejected = [
                    plan_type(2, "0xrouter", "swap", Decimal(1)),
                    plan_type(1, "0xattacker", "swap", Decimal(1)),
                    plan_type(1, "0xrouter", "approve", Decimal(1)),
                    plan_type(1, "0xrouter", "swap", Decimal(-1)),
                    plan_type(1, "0xrouter", "swap", Decimal("NaN")),
                    plan_type(1, "0xrouter", "swap", Decimal(11)),
                    plan_type(1, "0xrouter", "swap", Decimal(6)),
                ]
                for bad in rejected:
                    with self.subTest(plan=bad), self.assertRaises(violation):
                        policy.authorize(bad)
                self.assertEqual(policy.spent_today, Decimal(10))

                policy.authorize(plan_type(1, "0xrouter", "swap", Decimal(5)))
                self.assertEqual(policy.spent_today, Decimal(15))


if __name__ == "__main__":
    unittest.main()
