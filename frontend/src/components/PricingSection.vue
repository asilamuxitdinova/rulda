<script setup>
const RETAKE = 1_600_000;
const PASS_PACK = 99_000;
const packsPerRetake = Math.floor(RETAKE / PASS_PACK); // 16

const plans = [
  {
    name: "Free",
    price: "0",
    blurb: "Enough to see the difference.",
    items: ["Full question bank", "First three lessons", "One mock exam a day"],
    cta: "Start free",
    style: "plain",
  },
  {
    name: "Pass Pack",
    price: "99,000",
    blurb: "Everything, until you pass.",
    items: ["Every lesson and explanation", "All interactive scenes", "Readiness score", "Unlimited mock exams"],
    cta: "Get the Pass Pack",
    style: "featured",
  },
];
</script>

<template>
  <section id="pricing" class="section pricing">
    <div class="container">
      <p class="kicker reveal" style="color: #d2422f">Pricing</p>
      <h2 class="section-title reveal">Free to start, paid to pass</h2>

      <div class="layout">
        <div class="plans">
          <article v-for="(p, i) in plans" :key="p.name" class="plan reveal" :class="p.style"
            :style="{ transitionDelay: `${i * 100}ms` }">
            <span v-if="p.style === 'featured'" class="ribbon">Recommended</span>
            <h3>{{ p.name }}</h3>
            <p class="blurb">{{ p.blurb }}</p>
            <p class="price">{{ p.price }}<small> so‘m</small></p>
            <ul>
              <li v-for="item in p.items" :key="item">{{ item }}</li>
            </ul>
            <a href="#join" class="btn" :class="p.style === 'featured' ? 'btn-sun' : 'btn-ghost'">{{ p.cta }}</a>
          </article>
        </div>

        <aside class="math reveal">
          <p class="math-kicker">The maths</p>
          <p class="math-big">1 retake <span>=</span> {{ packsPerRetake }} Pass Packs</p>
          <div class="tickets" aria-hidden="true">
            <span v-for="n in packsPerRetake" :key="n" class="ticket" :style="{ animationDelay: `${n * 60}ms` }"></span>
          </div>
          <p class="math-text">
            Each retake stage costs 1.6M so‘m. If Rulda saves you from failing once, it pays for itself
            many times over.
          </p>
        </aside>
      </div>
    </div>
  </section>
</template>

<style scoped>
.pricing {
  background:
    radial-gradient(500px 300px at 0% 100%, var(--coral-soft), transparent 70%),
    var(--paper);
}
.layout { display: grid; grid-template-columns: 1.6fr 1fr; gap: 28px; margin-top: 52px; align-items: stretch; }
.plans { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; }

.plan {
  position: relative; display: flex; flex-direction: column; gap: 10px;
  padding: 30px 28px; border-radius: var(--radius-lg);
  background: var(--white); border: 3px solid var(--ink);
}
.plan.featured { background: var(--night); color: var(--white); box-shadow: 10px 10px 0 var(--sun); }
.ribbon {
  position: absolute; top: -15px; right: 22px;
  padding: 5px 14px; border-radius: 999px;
  background: var(--sun); color: var(--ink); border: 2.5px solid var(--ink);
  font-size: .75rem; font-weight: 800;
}
.plan h3 { font-size: 1.5rem; }
.blurb { color: var(--ink-3); font-weight: 600; }
.featured .blurb { color: #aab3d1; }
.price { font-family: var(--font-display); font-size: 3rem; font-weight: 800; letter-spacing: -0.03em; margin: 8px 0 6px; }
.price small { font-size: 1rem; font-weight: 700; color: var(--ink-3); letter-spacing: 0; }
.featured .price { color: var(--sun); }
.featured .price small { color: #aab3d1; }
ul { list-style: none; padding: 0; margin: 0 0 18px; display: grid; gap: 10px; flex: 1; }
li { display: flex; gap: 10px; align-items: baseline; font-weight: 600; }
li::before {
  content: "✓"; display: inline-grid; place-items: center; flex: none;
  width: 20px; height: 20px; border-radius: 50%;
  background: var(--mint); color: var(--white); font-size: .7rem; font-weight: 900;
}
.featured .btn { border-color: var(--sun); }

.math {
  padding: 30px 28px; border-radius: var(--radius-lg);
  background: var(--sun); border: 3px solid var(--ink);
  display: flex; flex-direction: column; gap: 16px;
}
.math-kicker { font-size: .78rem; font-weight: 800; letter-spacing: .14em; text-transform: uppercase; }
.math-big { font-family: var(--font-display); font-size: 2rem; font-weight: 800; line-height: 1.1; }
.math-big span { color: var(--coral); }
.tickets { display: grid; grid-template-columns: repeat(8, 1fr); gap: 6px; }
.ticket {
  aspect-ratio: 3 / 4; border-radius: 5px;
  background: var(--night); border: 2px solid var(--ink);
  position: relative;
}
.ticket::after { content: ""; position: absolute; inset: 30% 25%; border-radius: 2px; background: var(--sun); transform: rotate(45deg) scale(.7); }
.math.is-visible .ticket { animation: drop .5s cubic-bezier(.3, 1.6, .5, 1) both; }
@keyframes drop { from { opacity: 0; transform: translateY(-14px) rotate(-12deg); } }
.math-text { font-weight: 600; }

@media (max-width: 1000px) { .layout { grid-template-columns: 1fr; } }
@media (max-width: 640px) { .plans { grid-template-columns: 1fr; } }
</style>
