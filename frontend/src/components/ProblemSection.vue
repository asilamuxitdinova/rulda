<script setup>
const stats = [
  { value: "18/20", label: "correct answers to pass, in 25 minutes. A 90% bar.", color: "var(--sun)", shape: "diamond" },
  { value: "1.6M", unit: "so‘m", label: "for every retake stage since January 2026. The first try is 1.5M.", color: "var(--coral)", shape: "circle" },
  { value: "10–15", unit: "min", label: "to find an explanation for one confusing question, learners told us.", color: "var(--sky)", shape: "triangle" },
];
</script>

<template>
  <section class="section problem">
    <div class="headlights" aria-hidden="true"></div>
    <div class="container">
      <p class="kicker reveal" style="color: var(--coral)">The problem</p>
      <h2 class="section-title reveal">Today's free apps test you. <span>They don't teach you.</span></h2>

      <div class="grid">
        <figure class="quote reveal">
          <svg class="qmark" viewBox="0 0 60 48" aria-hidden="true">
            <path d="M0 48V28C0 12 8 2 24 0l2 8C16 11 13 17 13 24h11v24H0Zm34 0V28C34 12 42 2 58 0l2 8c-10 3-13 9-13 16h11v24H34Z" fill="var(--sun)" />
          </svg>
          <blockquote>The app showed me the correct answer, but it didn't explain why that car had priority.</blockquote>
          <figcaption>
            <span class="avatar" aria-hidden="true">A</span>
            <span><strong>Aziz, 19</strong><br />College student. Failed his first theory exam.</span>
          </figcaption>
        </figure>

        <ul class="stats">
          <li v-for="(s, i) in stats" :key="s.value" class="stat reveal" :style="{ '--c': s.color, transitionDelay: `${i * 90}ms` }">
            <span class="shape" :class="s.shape" aria-hidden="true"></span>
            <strong>{{ s.value }}<small v-if="s.unit"> {{ s.unit }}</small></strong>
            <span class="label">{{ s.label }}</span>
          </li>
        </ul>
      </div>

      <p class="source reveal">
        Plus travel, a new exam date and a delayed practical exam, because theory must be passed first.
        <br />Sources: Unified Exam Center fees via Spot.uz (6 Jan 2026); exam format via UzNews.uz and osonprava.uz; time estimate from our 6 learner interviews.
      </p>
    </div>
  </section>
</template>

<style scoped>
.problem { background: var(--night); color: var(--white); overflow: hidden; padding-top: clamp(110px, 13vw, 160px); }
.headlights {
  position: absolute; top: -120px; right: 8%; width: 520px; height: 520px; pointer-events: none;
  background: radial-gradient(closest-side, rgba(255, 201, 60, .22), transparent);
}
.section-title { max-width: 20ch; }
.section-title span { color: var(--sun); }

.grid { display: grid; grid-template-columns: 1fr 1.15fr; gap: 56px; margin-top: 56px; align-items: start; }

.quote { margin: 0; position: relative; padding: 36px 32px 30px; border-radius: var(--radius-lg); background: var(--night-2); border: 2px solid var(--night-3); }
.qmark { width: 48px; margin-bottom: 18px; }
blockquote { margin: 0; font-family: var(--font-display); font-size: clamp(1.4rem, 2.4vw, 1.85rem); font-weight: 600; line-height: 1.3; }
figcaption { display: flex; gap: 14px; align-items: center; margin-top: 26px; color: #b9c1db; font-size: .95rem; }
figcaption strong { color: var(--white); }
.avatar {
  display: grid; place-items: center; flex: none; width: 46px; height: 46px; border-radius: 50%;
  background: var(--coral); color: var(--white); font-family: var(--font-display); font-weight: 800; font-size: 1.2rem;
}

.stats { list-style: none; padding: 0; margin: 0; display: grid; gap: 16px; }
.stat {
  display: grid; grid-template-columns: 44px 170px 1fr; gap: 18px; align-items: center;
  padding: 22px 24px; border-radius: var(--radius);
  background: rgba(255, 255, 255, .05); border: 2px solid rgba(255, 255, 255, .08);
  transition: border-color .2s ease, background .2s ease, opacity .7s ease, transform .7s cubic-bezier(.2, .7, .2, 1);
}
.stat:hover { border-color: var(--c); background: rgba(255, 255, 255, .08); }
.stat strong { font-family: var(--font-display); font-size: 2.2rem; font-weight: 800; color: var(--c); line-height: 1; white-space: nowrap; }
.stat small { font-size: .95rem; font-weight: 700; }
.label { color: #d3d8e8; }
.shape { width: 32px; height: 32px; background: var(--c); }
.shape.diamond { transform: rotate(45deg) scale(.82); border-radius: 5px; }
.shape.circle { border-radius: 50%; }
.shape.triangle { clip-path: polygon(50% 6%, 100% 94%, 0 94%); }

.source { margin-top: 36px; font-size: .82rem; color: #8e97b5; max-width: 90ch; }

@media (max-width: 960px) {
  .grid { grid-template-columns: 1fr; }
}
@media (max-width: 560px) {
  .stat { grid-template-columns: 36px 1fr; }
  .stat .label { grid-column: 1 / -1; }
}
</style>
