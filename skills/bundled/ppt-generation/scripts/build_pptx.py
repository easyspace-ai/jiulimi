#!/usr/bin/env python3
"""Build a .pptx from a JSON plan. Dependency: pip install python-pptx"""
from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path


def main() -> int:
    try:
        from pptx import Presentation
    except ImportError:
        print(
            "Missing package 'python-pptx'. Run: python3 -m pip install python-pptx",
            file=sys.stderr,
        )
        return 2

    ap = argparse.ArgumentParser(description="Build PPTX from JSON plan")
    ap.add_argument("--plan", required=True, help="Path to presentation-plan.json")
    ap.add_argument("--out", required=True, help="Output .pptx path")
    args = ap.parse_args()

    plan_path = Path(args.plan)
    out_path = Path(args.out)
    if not plan_path.is_file():
        print(f"Plan not found: {plan_path}", file=sys.stderr)
        return 1

    plan = json.loads(plan_path.read_text(encoding="utf-8"))
    prs = Presentation()

    title = str(plan.get("title") or "Presentation")
    subtitle = str(plan.get("subtitle") or "")

    # Title slide
    layout0 = prs.slide_layouts[0]
    slide = prs.slides.add_slide(layout0)
    slide.shapes.title.text = title
    if subtitle and len(slide.placeholders) > 1:
        try:
            slide.placeholders[1].text = subtitle
        except Exception:
            pass

    # Content slides
    bullet_layout = prs.slide_layouts[1]
    for item in plan.get("slides") or []:
        slide = prs.slides.add_slide(bullet_layout)
        slide.shapes.title.text = str(item.get("title") or "")
        tf = slide.shapes.placeholders[1].text_frame
        tf.clear()
        bullets = item.get("bullets") or []
        if not bullets:
            tf.text = str(item.get("body") or "")
        else:
            tf.text = str(bullets[0])
            for b in bullets[1:]:
                p = tf.add_paragraph()
                p.text = str(b)
                p.level = 0
        notes = str(item.get("notes") or "").strip()
        if notes:
            try:
                slide.notes_slide.notes_text_frame.text = notes
            except Exception:
                pass

    out_path.parent.mkdir(parents=True, exist_ok=True)
    prs.save(str(out_path))
    print(f"OK: wrote {out_path}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
