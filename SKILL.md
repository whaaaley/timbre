---
name: rubric
description: "Draws code in color as an SVG from rubric.json, for a README whose page can't color the language. Use when such a picture is old or missing, when `rubric check` fails, or when code in a language GitHub doesn't know should have color."
---

# rubric

- Change the code where it stands, then run `rubric draw`. Never edit an SVG, since the next run writes over it.
- `rubric check` exits 1 for an SVG that isn't what its code draws.
- A language is a TextMate grammar. Add the project's own under `grammars` in `rubric.json`, and change its words there.
- Keep the code as text in the README too, folded away under the picture.
- Lines of up to 45 characters stay readable on a phone.
- Exit 2 prints a reason and a `next:` line. Fix what it names.
