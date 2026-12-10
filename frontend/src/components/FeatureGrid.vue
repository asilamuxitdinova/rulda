<script setup>
const features = [
  { icon: "🛣️", title: "Topic by topic", text: "Signs, markings, priority, overtaking and safety, each building on the last.", bg: "var(--sun-soft)", accent: "var(--sun)" },
  { icon: "🚦", title: "Interactive intersections", text: "Pick who goes first, then watch the traffic move and see why.", bg: "var(--mint-soft)", accent: "var(--mint)" },
  { icon: "🔁", title: "Mistake review", text: "Wrong answers come back with new pictures until you get them right.", bg: "var(--coral-soft)", accent: "var(--coral)" },
  { icon: "📈", title: "Readiness score", text: "Built from scenarios you haven't seen. It tells you when to book the exam.", bg: "var(--sky-soft)", accent: "var(--sky)" },
  { icon: "⏱️", title: "Exam-day mock test", text: "20 questions, 25 minutes, the real 18-of-20 pass mark. No surprises.", bg: "#ece6ff", accent: "var(--grape)" },
  { icon: "🗣️", title: "Your language", text: "Uzbek in Latin and Cyrillic script, and Russian.", bg: "#ffe9d6", accent: "#ff9a3d" },
];
</script>

<template>
  <section class="section features">
    <div class="container">
      <div class="head">
        <h2 class="section-title reveal">Everything you need to actually understand the road</h2>
        <p class="reveal">Shaped by interviews with learners preparing for the theory exam in Tashkent.</p>
      </div>
      <div class="grid">
        <article v-for="(f, i) in features" :key="f.title" class="feature reveal"
          :style="{ '--bg': f.bg, '--accent': f.accent, transitionDelay: `${(i % 3) * 80}ms` }">
          <span class="icon" aria-hidden="true">{{ f.icon }}</span>
          <h3>{{ f.title }}</h3>
          <p>{{ f.text }}</p>
        </article>
      </div>
    </div>
  </section>
</template>

<style scoped>
.features { padding-top: 0; }
.head { display: flex; justify-content: space-between; align-items: flex-end; gap: 40px; margin-bottom: 48px; }
.head p { max-width: 34ch; color: var(--ink-2); font-weight: 600; }
.grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 20px; }
.feature {
  position: relative; padding: 28px; border-radius: var(--radius-lg);
  background: var(--bg); border: 3px solid var(--ink);
  transition: transform .25s ease, box-shadow .25s ease, opacity .7s ease;
}
.feature.is-visible:hover { transform: translate(-4px, -4px) rotate(-.6deg); box-shadow: 8px 8px 0 var(--ink); }
.icon {
  display: grid; place-items: center; width: 58px; height: 58px; margin-bottom: 20px;
  border-radius: 16px; background: var(--accent); border: 3px solid var(--ink);
  font-size: 1.7rem; transform: rotate(-6deg);
}
.feature h3 { font-size: 1.35rem; margin-bottom: 8px; }
.feature p { color: var(--ink-2); }

@media (max-width: 960px) {
  .grid { grid-template-columns: repeat(2, 1fr); }
  .head { flex-direction: column; align-items: flex-start; gap: 16px; }
}
@media (max-width: 600px) { .grid { grid-template-columns: 1fr; } }
</style>
