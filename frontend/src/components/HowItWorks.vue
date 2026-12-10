<script setup>
import { onBeforeUnmount, onMounted, ref } from "vue";

// Learn → Practise → Prove, told as a traffic light: stop and learn,
// get ready, go. The light cycles on its own until the reader picks a step.
const steps = [
  { name: "Learn", signal: "Stop and learn", color: "var(--coral)", text: "Five-minute lessons build from road signs to intersections, with animated diagrams instead of walls of text." },
  { name: "Practise", signal: "Get ready", color: "var(--sun)", text: "Every question explains why the right answer is right, and why each wrong one is wrong. Mistakes come back until they stick." },
  { name: "Prove", signal: "Go", color: "var(--mint)", text: "A readiness score from new, unseen scenarios, so you know you understand the rules, and you know when to book the exam." },
];

const active = ref(0);
let timer;
const stopAuto = () => clearInterval(timer);
const select = (i) => { active.value = i; stopAuto(); };

onMounted(() => {
  if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
  timer = setInterval(() => (active.value = (active.value + 1) % steps.length), 3200);
});
onBeforeUnmount(stopAuto);
</script>

<template>
  <section id="how" class="section how">
    <div class="container">
      <p class="kicker reveal" style="color: var(--grape)">How it works</p>
      <h2 class="section-title reveal">A complete theory course in your pocket</h2>

      <div class="layout">
        <div class="light reveal" aria-hidden="true">
          <span v-for="(s, i) in steps" :key="s.name" class="lamp" :class="{ on: active === i }" :style="{ '--c': s.color }"></span>
          <span class="pole"></span>
        </div>

        <ol class="steps">
          <li v-for="(s, i) in steps" :key="s.name" class="reveal" :style="{ transitionDelay: `${i * 90}ms` }">
            <button class="step" :class="{ on: active === i }" :style="{ '--c': s.color }" :aria-pressed="active === i" @click="select(i)" @mouseenter="select(i)">
              <span class="num">{{ i + 1 }}</span>
              <span class="txt">
                <span class="signal">{{ s.signal }}</span>
                <span class="name">{{ s.name }}</span>
                <span class="desc">{{ s.text }}</span>
              </span>
            </button>
          </li>
        </ol>
      </div>
    </div>
  </section>
</template>

<style scoped>
.how {
  background:
    radial-gradient(600px 300px at 100% 0%, #ece6ff, transparent 70%),
    var(--paper);
}
.layout { display: grid; grid-template-columns: 200px 1fr; gap: 64px; margin-top: 56px; align-items: center; }

.light {
  position: relative; justify-self: center;
  display: grid; gap: 18px; padding: 22px;
  background: var(--night); border-radius: 40px; border: 3px solid var(--ink);
  box-shadow: 8px 8px 0 var(--ink);
}
.lamp {
  width: 100px; height: 100px; border-radius: 50%;
  background: color-mix(in srgb, var(--c) 18%, #1d2647);
  border: 3px solid #050a1b;
  transition: background .35s ease, box-shadow .35s ease;
}
.lamp.on { background: var(--c); box-shadow: 0 0 40px 6px color-mix(in srgb, var(--c) 70%, transparent), inset 0 -8px 0 rgba(0, 0, 0, .12); }
.pole { position: absolute; left: 50%; bottom: -80px; width: 18px; height: 80px; margin-left: -9px; background: var(--ink); z-index: -1; }

.steps { list-style: none; padding: 0; margin: 0; display: grid; gap: 16px; }
.step {
  width: 100%; display: flex; gap: 22px; align-items: flex-start; text-align: left;
  padding: 24px 26px; border-radius: var(--radius-lg);
  background: var(--white); border: 3px solid var(--line);
  cursor: pointer;
  transition: border-color .25s ease, box-shadow .25s ease, transform .25s ease;
}
.step.on { border-color: var(--ink); box-shadow: 8px 8px 0 var(--c); transform: translate(-4px, -4px); }
.num {
  display: grid; place-items: center; flex: none; width: 52px; height: 52px; border-radius: 50%;
  background: color-mix(in srgb, var(--c) 25%, white); border: 3px solid var(--ink);
  font-family: var(--font-display); font-weight: 800; font-size: 1.3rem;
  transition: background .25s ease;
}
.step.on .num { background: var(--c); }
.txt { display: grid; gap: 4px; }
.signal { font-size: .76rem; font-weight: 800; letter-spacing: .12em; text-transform: uppercase; color: var(--ink-3); }
.name { font-family: var(--font-display); font-weight: 800; font-size: 1.7rem; line-height: 1.1; }
.desc { color: var(--ink-2); max-width: 58ch; }

@media (max-width: 860px) {
  .layout { grid-template-columns: 1fr; gap: 40px; }
  .light { grid-auto-flow: column; padding: 16px; }
  .lamp { width: 64px; height: 64px; }
  .pole { display: none; }
}
</style>
