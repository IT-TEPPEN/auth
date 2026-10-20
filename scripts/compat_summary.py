"""api-tester の JUnit XML から、互換テストの進み具合を Markdown で出力する。

使い方: python scripts/compat_summary.py report.xml >> "$GITHUB_STEP_SUMMARY"
"""

import sys
import xml.etree.ElementTree as ET
from collections import defaultdict


def main(path: str) -> None:
    root = ET.parse(path).getroot()
    by_area: dict[str, dict[str, int]] = defaultdict(lambda: defaultdict(int))

    for case in root.iter("testcase"):
        # classname は "tests.auth.test_サインイン" のような形
        parts = (case.get("classname") or "").split(".")
        area = parts[1] if len(parts) > 2 else "(other)"
        kinds = {child.tag for child in case}
        if "skipped" in kinds:
            result = "skipped"
        elif kinds & {"failure", "error"}:
            result = "failed"
        else:
            result = "passed"
        by_area[area][result] += 1

    total = defaultdict(int)
    for counts in by_area.values():
        for k, v in counts.items():
            total[k] += v
    target = total["passed"] + total["failed"]

    print("## 現行 API との互換テスト（api-tester）")
    print()
    print(f"**{total['passed']} / {target} 件が成功**（スキップ {total['skipped']} 件）")
    print()
    print("| 分野 | 成功 | 失敗 | スキップ |")
    print("| --- | ---: | ---: | ---: |")
    for area in sorted(by_area):
        c = by_area[area]
        print(f"| {area} | {c['passed']} | {c['failed']} | {c['skipped']} |")


if __name__ == "__main__":
    main(sys.argv[1])
