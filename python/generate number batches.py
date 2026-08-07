#!/usr/bin/env python3
"""
generate_number_batches.py

Generates batches of zero-padded numbers for 8-, 9-, and 10-digit categories,
writes them into a Word (DOCX) file, and stores progress in state.json so you
can continue from where you left off.
"""

import json
import argparse
from datetime import datetime
from docx import Document
from docx.shared import Pt
import os
import sys

# Limits
LIMITS = {
    "8": 10**8,   # 100,000,000 (0 .. 99,999,999)
    "9": 10**9,   # 1,000,000,000
    "10": 10**10  # 10,000,000,000
}

STATE_FILE = "state.json"

def load_state():
    if os.path.exists(STATE_FILE):
        try:
            with open(STATE_FILE, "r") as f:
                return json.load(f)
        except Exception:
            pass
    # default starts at 0 for each category
    return {"8": 0, "9": 0, "10": 0, "doc_index": 0}

def save_state(state):
    with open(STATE_FILE, "w") as f:
        json.dump(state, f)

def create_doc(filename):
    doc = Document()
    # optional basic styling
    style = doc.styles['Normal']
    style.font.name = 'Calibri'
    style.font.size = Pt(11)
    return doc

def append_numbers_to_doc(doc, nums, header):
    doc.add_heading(header, level=2)
    # Put numbers in a single paragraph each on its own line
    p = doc.add_paragraph()
    for i, n in enumerate(nums):
        # write each number followed by newline
        p.add_run(n)
        if i != len(nums) - 1:
            p.add_run("\n")

def generate_batch(start, count, width, max_limit):
    end = min(start + count, max_limit)
    # zero-padded strings
    return [str(i).zfill(width) for i in range(start, end)], end

def main():
    parser = argparse.ArgumentParser(description="Generate batches of zero-padded numbers into a DOCX.")
    parser.add_argument("--batch", type=int, default=1000, help="Numbers per category per batch (default 1000)")
    parser.add_argument("--no-prompt", action="store_true", help="Run one batch and exit without prompting to continue")
    parser.add_argument("--outfile", type=str, default=None, help="Output DOCX filename (default uses timestamp)")
    args = parser.parse_args()

    state = load_state()
    batch = args.batch

    # prepare output filename
    if args.outfile:
        outname = args.outfile
    else:
        ts = datetime.utcnow().strftime("%Y%m%dT%H%M%SZ")
        outname = f"numbers_batch_{state.get('doc_index',0)}_{ts}.docx"

    # Create doc and append current batch
    doc = create_doc(outname)

    print(f"Starting batch generation (batch size per category = {batch})")
    for width in ("8", "9", "10"):
        start = int(state.get(width, 0))
        max_limit = LIMITS[width]
        if start >= max_limit:
            print(f"Category {width}-digit already completed (start {start} >= max {max_limit}). Skipping.")
            append_numbers_to_doc(doc, ["<CATEGORY COMPLETED>"], f"{width}-digit numbers")
            continue

        nums, new_end = generate_batch(start, batch, int(width), max_limit)
        append_numbers_to_doc(doc, nums, f"{width}-digit numbers (from {str(start).zfill(int(width))} to {str(new_end-1).zfill(int(width))})")
        state[width] = new_end
        print(f" - Wrote {len(nums)} entries for {width}-digit: {start} → {new_end-1}")

    # save doc
    doc.save(outname)
    print(f"\nSaved: {outname}")

    # increment doc index so future runs default to new filename if using timestamped names
    state["doc_index"] = state.get("doc_index", 0) + 1
    save_state(state)
    print(f"State saved to {STATE_FILE}. Next starts: 8={state['8']}, 9={state['9']}, 10={state['10']}")

    # interactive continuation unless suppressed
    if args.no_prompt:
        print("Done (no prompt).")
        return

    # If any category is completed, indicate that.
    all_done = all(int(state[w]) >= LIMITS[w] for w in ("8","9","10"))
    if all_done:
        print("All categories have been fully generated. Nothing left to do.")
        return

    # prompt loop
    while True:
        ans = input("Generate next batch? (y/n): ").strip().lower()
        if ans in ("y", "yes"):
            # Re-run script: we'll create a new doc with next doc_index
            os.execv(sys.executable, [sys.executable] + [__file__] + ["--batch", str(batch)])
            # os.execv replaces current process; in case it fails, break
            break
        elif ans in ("n", "no"):
            print("Stopped. You can re-run the script later to continue.")
            break
        else:
            print("Please answer 'y' or 'n'.")

if __name__ == "__main__":
    main()
