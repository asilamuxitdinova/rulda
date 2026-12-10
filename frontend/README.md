# Rulda frontend

The landing page, built with Vue 3 and Vite. No UI framework: the design is
plain CSS (tokens in `src/styles/main.css`, scoped styles in each component).

```
src/
├── App.vue                 page layout: one component per section
├── components/
│   ├── QuizCard.vue        3-question "try it" quiz in the hero
│   ├── IntersectionScene.vue  animated SVG intersection for question 1
│   ├── RoadSign.vue        SVG road signs (main road, give way, no entry…)
│   ├── JoinSection.vue     pilot sign-up form → POST /api/signups
│   └── …                   the other page sections
├── composables/useReveal.js  scroll-in animations and scroll progress
└── styles/main.css         colours, fonts, buttons
```

## Develop

Requires Node 20.19+ or 22.12+.

```bash
npm install
npm run dev
```

Opens http://127.0.0.1:5173. API calls (`/api/*`) are proxied to the Go
backend at http://127.0.0.1:8090, so start it too (`make run` in `../backend`)
or the sign-up form will show "Couldn't reach the server". Point the proxy
elsewhere with `RULDA_BACKEND_URL`.

## Build

```bash
npm run build
```

Writes static files to `dist/`. The Go backend serves that folder when
`RULDA_FRONTEND_DIR` points at it.
