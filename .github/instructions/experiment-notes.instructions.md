---
name: Experiment Notes

description: "Use when writing experiment notes under notes/. Covers dated folder and NOTE.md format."
applyTo: "notes/**"
---

# Experiment Notes

- One task = one folder `notes/YYYY-MM-DD-slug/` with a single `NOTE.md` copied from `notes/template.md`.
- Never append to a past `NOTE.md`; cut a new dated folder for follow-ups.
- Link the related raw log as `experiments/results/YYYY-MM-DD-slug.txt` with the same slug.
- `NOTE.md` has six sections only: 目的, 手順, 結果, 結論, 次, 参考資料.
- 結果 holds observed facts only; 結論 holds judgments and user-facing reports.
- Aggregate every user-facing report in `NOTE.md`; leave no chat-only information.
- Keep interpretation out of 結果; record Go version, CPU, OS, and bench flags when relevant.
