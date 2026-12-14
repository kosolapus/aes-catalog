#!/usr/bin/env python3
"""
Convert .xlsx sheets to GitHub-flavored Markdown tables.
Requires: pip install openpyxl
"""
from __future__ import annotations

import argparse
import re
import sys
from datetime import datetime, timezone
from pathlib import Path


def _cell_text(value: object) -> str:
    if value is None:
        return ""
    s = str(value).strip()
    return s


def _escape_md_table_cell(text: str) -> str:
    s = text.replace("\r\n", "\n").replace("\r", "\n")
    s = s.replace("\n", "<br>")
    s = s.replace("|", "\\|")
    return s


def sheet_to_markdown(ws) -> str:
    lines: list[str] = []
    rows = list(ws.iter_rows(values_only=True))
    if not rows:
        return "_пустой лист_\n"

    header = [_escape_md_table_cell(_cell_text(c)) for c in rows[0]]
    lines.append("| " + " | ".join(header) + " |")
    lines.append("| " + " | ".join("---" for _ in header) + " |")
    for row in rows[1:]:
        cells = [_escape_md_table_cell(_cell_text(c)) for c in row]
        while len(cells) < len(header):
            cells.append("")
        if len(cells) > len(header):
            cells = cells[: len(header)]
        lines.append("| " + " | ".join(cells) + " |")
    return "\n".join(lines) + "\n"


def workbook_to_markdown(path: Path, sheet_name: str | None) -> str:
    try:
        from openpyxl import load_workbook
    except ImportError:
        print("Missing dependency: pip install openpyxl", file=sys.stderr)
        sys.exit(1)

    wb = load_workbook(path, read_only=True, data_only=True)
    parts: list[str] = []
    meta = (
        f"<!-- source: {path.as_posix()} "
        f"converted_at: {datetime.now(timezone.utc).isoformat()} tool: xlsx_to_markdown.py -->\n\n"
    )
    parts.append(meta)

    names = [sheet_name] if sheet_name else wb.sheetnames
    for name in names:
        if name not in wb.sheetnames:
            print(f"Unknown sheet: {name}", file=sys.stderr)
            sys.exit(2)
        ws = wb[name]
        parts.append(f"## Лист: {name}\n\n")
        parts.append(sheet_to_markdown(ws))
        parts.append("\n")

    wb.close()
    return "".join(parts)


def main() -> None:
    p = argparse.ArgumentParser(description="XLSX to Markdown (GFM tables per sheet)")
    p.add_argument("input", type=Path, help="Path to .xlsx")
    p.add_argument("-o", "--output", type=Path, help="Write to this file (UTF-8)")
    p.add_argument("--sheet", help="Only this sheet name")
    p.add_argument("--stdout", action="store_true", help="Print to stdout instead of -o")
    args = p.parse_args()

    inp = args.input
    if not inp.is_file():
        print(f"Not a file: {inp}", file=sys.stderr)
        sys.exit(1)
    if inp.suffix.lower() != ".xlsx":
        print("Expected .xlsx extension", file=sys.stderr)
        sys.exit(1)

    md = workbook_to_markdown(inp, args.sheet)

    if args.stdout:
        sys.stdout.write(md)
        return

    out = args.output
    if not out:
        stem = re.sub(r"\.xlsx$", "", inp.name, flags=re.I)
        out = inp.with_name(f"{stem}.from-xlsx.md")

    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(md, encoding="utf-8")


if __name__ == "__main__":
    main()
