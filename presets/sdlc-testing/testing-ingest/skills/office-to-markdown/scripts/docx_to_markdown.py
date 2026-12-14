#!/usr/bin/env python3
"""
Convert .docx documents to GitHub-flavored Markdown.
Requires: pip install python-docx
"""
from __future__ import annotations

import argparse
import re
import sys
from datetime import datetime, timezone
from pathlib import Path


def _get_heading_level(style_name: str) -> int | None:
    """Extract heading level from style name like 'Heading 1', 'Heading 2', etc."""
    match = re.match(r'Heading\s*(\d+)', style_name, re.IGNORECASE)
    if match:
        level = int(match.group(1))
        return min(level, 6)
    return None


def _cell_text(run) -> str:
    """Extract text from a run, handling basic formatting."""
    if run.text is None:
        return ""
    return run.text.strip()


def _paragraph_to_markdown(paragraph) -> str:
    """Convert a paragraph to markdown."""
    text = paragraph.text.strip()
    if not text:
        return ""
    
    # Check for heading styles
    style_name = paragraph.style.name if paragraph.style else ""
    heading_level = _get_heading_level(style_name)
    
    if heading_level:
        prefix = "#" * heading_level
        return f"{prefix} {text}"
    
    # Check for list styles
    num_id = paragraph._element.xpath('./w:numPr/w:numId[@w:val]')
    if num_id:
        return f"- {text}"
    
    # Regular paragraph
    return text


def _table_to_markdown(table) -> str:
    """Convert a table to markdown."""
    lines = []
    rows = list(table.rows)
    if not rows:
        return ""
    
    # Get header row
    header_cells = rows[0].cells
    header = [cell.text.strip().replace("|", "\\|").replace("\n", "<br>") for cell in header_cells]
    lines.append("| " + " | ".join(header) + " |")
    lines.append("| " + " | ".join("---" for _ in header) + " |")
    
    # Data rows
    for row in rows[1:]:
        cells = [cell.text.strip().replace("|", "\\|").replace("\n", "<br>") for cell in row.cells]
        while len(cells) < len(header):
            cells.append("")
        if len(cells) > len(header):
            cells = cells[:len(header)]
        lines.append("| " + " | ".join(cells) + " |")
    
    return "\n".join(lines)


def docx_to_markdown(docx_path: Path) -> str:
    """Convert a DOCX file to markdown."""
    try:
        from docx import Document
    except ImportError:
        print("Missing dependency: pip install python-docx", file=sys.stderr)
        sys.exit(1)
    
    doc = Document(docx_path)
    parts = []
    
    meta = (
        f"<!-- source: {docx_path.as_posix()} "
        f"converted_at: {datetime.now(timezone.utc).isoformat()} tool: docx_to_markdown.py -->\n\n"
    )
    parts.append(meta)
    
    # Process paragraphs and tables
    for element in doc.element.body:
        if element.tag.endswith('p'):
            # Paragraph
            para = None
            for p in doc.paragraphs:
                if p._element == element:
                    para = p
                    break
            if para:
                md_text = _paragraph_to_markdown(para)
                if md_text:
                    parts.append(md_text + "\n")
        
        elif element.tag.endswith('tbl'):
            # Table
            table = None
            for t in doc.tables:
                if t._element == element:
                    table = t
                    break
            if table:
                md_table = _table_to_markdown(table)
                if md_table:
                    parts.append(md_table + "\n")
    
    return "".join(parts)


def main() -> None:
    p = argparse.ArgumentParser(description="DOCX to Markdown converter")
    p.add_argument("input", type=Path, help="Path to .docx")
    p.add_argument("-o", "--output", type=Path, help="Write to this file (UTF-8)")
    p.add_argument("--stdout", action="store_true", help="Print to stdout instead of file")
    args = p.parse_args()
    
    inp = args.input
    if not inp.is_file():
        print(f"Not a file: {inp}", file=sys.stderr)
        sys.exit(1)
    if inp.suffix.lower() != ".docx":
        print("Expected .docx extension", file=sys.stderr)
        sys.exit(1)
    
    md = docx_to_markdown(inp)
    
    if args.stdout:
        sys.stdout.write(md)
        return
    
    out = args.output
    if not out:
        stem = re.sub(r"\.docx$", "", inp.name, flags=re.I)
        out = inp.with_name(f"{stem}.from-docx.md")
    
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(md, encoding="utf-8")


if __name__ == "__main__":
    main()
