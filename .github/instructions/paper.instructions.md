---
name: Paper

description: "Use when writing the LaTeX draft under paper/. Covers main.tex, refs.bib, and fig/ handling."
applyTo: "paper/**"
---

# Paper Rules

- Body lives in `paper/main.tex`; every cited work lives in `paper/refs.bib`.
- Figures under `paper/fig/` come only from a script or a logged command; never hand-edit a figure without noting its source.
- Do not commit build artifacts (`.pdf`, `.aux`, `.log`, `.out`).
- Numbers cited in the text must trace to a file under `experiments/results/`.
