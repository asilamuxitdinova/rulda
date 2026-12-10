<script setup>
// The whole course as a road trip: each module is a stop, each lesson a card.
// Lessons with content are playable; the rest show their planned title.
import { modules, lessons } from "../../lessons/content.js";
import { lang, progress, t, u } from "../../lessons/state.js";

const STOP_COLORS = ["var(--sun)", "var(--coral)", "var(--sky)", "var(--mint)", "var(--grape)"];
</script>

<template>
  <div class="map">
    <div class="container">
      <header class="head">
        <div>
          <span class="kicker">{{ u("course") }}</span>
          <h1>{{ u("mapTitle") }}</h1>
          <p class="lead">{{ u("mapLead") }}</p>
        </div>
        <div class="lang" role="group" aria-label="Language / Til">
          <button :aria-pressed="lang === 'uz'" @click="lang = 'uz'">O'zbekcha</button>
          <button :aria-pressed="lang === 'en'" @click="lang = 'en'">English</button>
        </div>
      </header>

      <ol class="route">
        <li v-for="(m, i) in modules" :key="m.id" class="stop">
          <div class="pin" :style="{ background: STOP_COLORS[i % STOP_COLORS.length] }">{{ m.order }}</div>
          <div class="stop-body">
            <div class="stop-head">
              <h2>{{ t(m.title) }}</h2>
              <span class="week">{{ u("week") }} {{ m.week }}</span>
            </div>
            <p v-if="!m.lessons.length" class="mock">{{ u("mock") }}</p>
            <ul class="lessons">
              <li v-for="l in m.lessons" :key="l.id">
                <a v-if="l.ready" :href="`#/learn/${l.id}`" class="lesson ready">
                  <span class="id">{{ l.id }}</span>
                  <span class="name">{{ t(l.title) }}</span>
                  <span class="foot">
                    <span>{{ lessons[l.id].minutes }} {{ u("minutes") }}</span>
                    <span v-if="progress[l.id]" class="pill done">
                      ✓ {{ u("done") }} · {{ progress[l.id].best }}/{{ progress[l.id].total }}
                    </span>
                    <span v-else class="pill go">{{ u("ready") }} →</span>
                  </span>
                </a>
                <div v-else class="lesson">
                  <span class="id">{{ l.id }}</span>
                  <span class="name">{{ t(l.title) }}</span>
                  <span class="foot"><span class="pill soon">{{ u("soon") }}</span></span>
                </div>
              </li>
            </ul>
          </div>
        </li>
      </ol>
    </div>
  </div>
</template>

<style scoped>
.map { padding: 36px 0 100px; }
.head { display: flex; justify-content: space-between; align-items: flex-start; gap: 24px; flex-wrap: wrap; }
.head h1 { font-size: clamp(2.2rem, 5.4vw, 3.6rem); font-weight: 800; }
.kicker { color: var(--coral); }
.lead { margin-top: 14px; max-width: 56ch; font-size: 1.1rem; color: var(--ink-2); }
.lang { display: inline-flex; border: 2.5px solid var(--ink); border-radius: 999px; overflow: hidden; background: var(--white); }
.lang button { border: 0; background: none; padding: 6px 14px; font-weight: 800; font-size: .85rem; cursor: pointer; }
.lang button[aria-pressed="true"] { background: var(--ink); color: var(--sun); }

.route { list-style: none; padding: 0; margin: 48px 0 0; position: relative; display: grid; gap: 34px; }
.route::before {
  content: ""; position: absolute; left: 21px; top: 10px; bottom: 10px; width: 14px;
  background: var(--night); border-radius: 8px;
  box-shadow: inset 0 0 0 0 transparent;
}
.route::after {
  content: ""; position: absolute; left: 27px; top: 20px; bottom: 20px; width: 2px;
  background: repeating-linear-gradient(to bottom, rgba(255, 255, 255, .7) 0 10px, transparent 10px 20px);
}
.stop { display: grid; grid-template-columns: 56px minmax(0, 1fr); gap: 18px; position: relative; }
.pin {
  position: relative; z-index: 1; width: 56px; height: 56px; border-radius: 50%;
  display: grid; place-items: center; border: 3px solid var(--ink);
  font-family: var(--font-display); font-weight: 800; font-size: 1.3rem; box-shadow: 3px 3px 0 var(--ink);
}
.stop-head { display: flex; align-items: baseline; gap: 12px; flex-wrap: wrap; padding-top: 10px; }
.stop-head h2 { font-size: 1.5rem; }
.week { font-size: .78rem; font-weight: 800; letter-spacing: .08em; text-transform: uppercase; color: var(--ink-3); }
.mock { margin-top: 8px; color: var(--ink-2); font-weight: 600; }

.lessons {
  list-style: none; padding: 0; margin: 14px 0 0;
  display: grid; gap: 12px; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
}
.lesson {
  height: 100%; display: grid; gap: 6px; grid-template-rows: auto 1fr auto;
  padding: 14px 16px; border-radius: var(--radius); border: 2.5px dashed #cfc8b8; background: rgba(255, 255, 255, .5);
  color: var(--ink-3); text-decoration: none;
}
.lesson.ready {
  border: 2.5px solid var(--ink); background: var(--white); color: var(--ink); box-shadow: 5px 5px 0 var(--ink);
  transition: transform .15s ease, box-shadow .15s ease;
}
.lesson.ready:hover { transform: translate(-2px, -2px); box-shadow: 7px 7px 0 var(--ink); }
.id { font-size: .72rem; font-weight: 800; letter-spacing: .1em; text-transform: uppercase; }
.name { font-weight: 800; line-height: 1.3; }
.foot { display: flex; justify-content: space-between; align-items: center; gap: 8px; font-size: .82rem; font-weight: 700; }
.pill { padding: 3px 10px; border-radius: 999px; font-size: .78rem; font-weight: 800; }
.pill.go { background: var(--sun); }
.pill.done { background: var(--mint-soft); color: #0f7a5b; }
.pill.soon { background: #efe9dc; }
</style>
