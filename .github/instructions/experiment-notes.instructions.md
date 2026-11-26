---
name: Experiment Notes

description: "Use when writing experiment notes under notes/. Covers dated folder and NOTE.md format."
applyTo: "notes/**"
---

# Experiment Notes

- One task = one folder `notes/YYYY-MM-DD-slug/` with a single `NOTE.md` copied from `notes/template.md`.
- Never append to a past `NOTE.md`; cut a new dated folder for follow-ups.
- Link the related raw log as `experiments/results/YYYY-MM-DD-slug.txt` with the same slug.
- `NOTE.md` has four sections only: 目的, 手順, 結果 (observed facts), 次.
- Keep interpretation out of 結果; record Go version, CPU, OS, and bench flags when relevant.
