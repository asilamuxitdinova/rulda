# Rulda course content

Lesson content for the app, following the lesson plan (9 modules, 31 lessons,
12-minute lessons in 6 steps). The Vue app bundles these files at build time.

```
content/
├── modules.json          modules in order, with the lesson ids each one holds
├── catalog.json          planned title of every lesson (shown on the course map until written)
├── lessons/<module>/<lesson id>.json
└── validate.mjs          format checker: run `make validate` from the repo root
```

Written so far: `m00-l01` (how the exam works), `m03-l03` (traffic light
signals), `m04-l01` (equal-priority intersections). Adding a lesson file is all
it takes for it to appear as playable on the course map.

## Lesson file

All learner-facing text is `{ "uz": "...", "en": "..." }`.

```jsonc
{
  "id": "m04-l01", "module": "m04", "order": 1, "minutes": 12,
  "title": { "uz": "...", "en": "..." },
  "ruleRefs": [{ "clause": null, "verified": false, "topic": { "uz": "...", "en": "..." } }],
  "steps": {
    "hook":      { "text": {…}, "scene"?: Scene },
    "teach":     [{ "heading": {…}, "body": {…}, "points"?: [{…}], "scene"?: Scene }],
    "example":   Question + { "walkthrough": {…} },
    "practice":  [Question],             // at least 7, target 9
    "memoryAid": { "phrase": {…}, "text": {…} },
    "recap":     [{…}]
  }
}
```

**Question:** `{ "id", "prompt": {…}, "scene"?: Scene, "options": [{ "text": {…}, "correct": bool, "why": {…} }] }`.
Exactly one option is correct, and every option explains itself in `why`. The
app shuffles option order, so don't write answers like "both of the above".
Each practice run shows 6 questions, preferring ones not shown last time.

**Scene** (drawn by `frontend/src/components/lesson/LessonScene.vue`):

- `{ "type": "light", "state": "red|redyellow|yellow|green|flashgreen|flashyellow|off", "arrow"?: "on|off" }`
- `{ "type": "crossroads", "vehicles": [{ "from": "south|north|east|west", "turn": "straight|left|right", "you"?: true, "label"?: "A", "kind"?: "tram" }], "tram"?: "ew|ns", "pedestrians"?: arm }`
  Right-hand traffic, no signs. Exactly one vehicle has `"you": true`; put it
  on `south` so "you" always drive up the screen.

## Before publishing

- **Rule references:** every `ruleRefs` entry has `"clause": null, "verified": false`.
  Fill in the real clause numbers from the official Traffic Rules (YHQ) text and
  set `verified` to true. `make validate` counts the ones still open.
- **Exam facts** in `m00-l01` (20 questions, 25 minutes, 18 to pass, about 1.6M
  so'm per retake, self-study since 1 Feb 2026) come from the pitch deck. The
  lesson plan lists the pass mark and duration as unconfirmed, so check them
  with the Traffic Safety Service.
- A native speaker should proofread the Uzbek text.
