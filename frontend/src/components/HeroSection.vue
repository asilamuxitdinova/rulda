<script setup>
import QuizCard from "./QuizCard.vue";
import RoadSign from "./RoadSign.vue";
</script>

<template>
  <section id="top" class="hero">
    <!-- Decorative background: soft colour blobs and drifting road signs -->
    <div class="bg" aria-hidden="true">
      <span class="blob blob-sun"></span>
      <span class="blob blob-sky"></span>
      <span class="blob blob-coral"></span>
      <RoadSign type="give-way" :size="54" class="float f1" />
      <RoadSign type="main-road" :size="62" class="float f2" />
      <RoadSign type="no-entry" :size="44" class="float f3" />
      <RoadSign type="stop" :size="48" class="float f4" />
    </div>

    <div class="container hero-inner">
      <div class="copy">
        <p class="pill">
          <span class="dot"></span>
          New rules since 1 February 2026: theory is self-study now
        </p>
        <h1>
          Learn the <span class="nowrap"><span class="marker">rules</span>,</span><br />
          not just the <span class="scribble">answers.</span>
        </h1>
        <p class="lead">
          Rulda is the driving theory course in your pocket. Five-minute lessons, an explanation for
          every answer, and a readiness score that tells you when to book the exam.
        </p>
        <div class="actions">
          <a href="#join" class="btn btn-sun">Join the free pilot →</a>
          <a href="#quiz" class="btn btn-ghost">Try 3 questions</a>
        </div>
        <ul class="chips">
          <li><strong>A</strong> &amp; <strong>B</strong> categories</li>
          <li>O‘zbek · Ўзбек · Русский</li>
          <li>Real 18-of-20 mock exams</li>
        </ul>
      </div>

      <div class="quiz-wrap" id="quiz">
        <QuizCard />
      </div>
    </div>
  </section>
</template>

<style scoped>
.hero { position: relative; padding: 48px 0 96px; overflow: hidden; }

.bg { position: absolute; inset: 0; pointer-events: none; }
.blob { position: absolute; border-radius: 50%; filter: blur(60px); opacity: .55; }
.blob-sun { width: 520px; height: 520px; background: var(--sun); top: -180px; right: -120px; }
.blob-sky { width: 380px; height: 380px; background: #b9d8ff; bottom: -160px; right: 28%; }
.blob-coral { width: 300px; height: 300px; background: #ffc2b9; top: 30%; left: -160px; }

.float { position: absolute; animation: bob 6s ease-in-out infinite; }
.f1 { top: 9%; left: 46%; transform: rotate(-12deg); animation-delay: -1s; }
.f2 { bottom: 3%; right: 3%; animation-delay: -3s; }
.f3 { top: 4%; left: 3%; animation-delay: -2s; }
.f4 { top: 3%; left: 36%; animation-delay: -4s; }
@keyframes bob {
  0%, 100% { translate: 0 0; rotate: -6deg; }
  50% { translate: 0 -14px; rotate: 6deg; }
}

.hero-inner {
  position: relative;
  display: grid; grid-template-columns: 1.05fr 1fr; gap: 64px; align-items: center;
  padding-top: 32px;
}

.pill {
  display: inline-flex; align-items: center; gap: 10px;
  padding: 8px 16px 8px 12px; border-radius: 999px;
  background: var(--white); border: 2px solid var(--ink);
  font-size: .85rem; font-weight: 700;
  box-shadow: 3px 3px 0 var(--ink);
  margin-bottom: 28px;
}
.dot {
  width: 10px; height: 10px; border-radius: 50%; background: var(--mint);
  box-shadow: 0 0 0 0 rgba(31, 201, 154, .6);
  animation: ping 1.8s ease-out infinite;
}
@keyframes ping { to { box-shadow: 0 0 0 10px rgba(31, 201, 154, 0); } }

h1 { font-size: clamp(2.8rem, 6.6vw, 5.4rem); font-weight: 800; margin-bottom: 26px; }
.nowrap { white-space: nowrap; }
.marker {
  position: relative; display: inline-block; padding: 0 .12em; z-index: 0;
}
.marker::before {
  content: ""; position: absolute; inset: .12em -.04em .02em; z-index: -1;
  background: var(--sun); border-radius: 10px; transform: rotate(-2deg);
  border: 3px solid var(--ink); box-shadow: 4px 4px 0 var(--ink);
}
.scribble {
  background: linear-gradient(90deg, var(--coral) 0 18px, transparent 18px 30px) 0 92% / 30px 6px repeat-x;
  padding-bottom: .08em;
}

.lead { font-size: 1.15rem; color: var(--ink-2); max-width: 46ch; }
.actions { display: flex; flex-wrap: wrap; gap: 14px; margin: 34px 0 28px; }

.chips { list-style: none; padding: 0; margin: 0; display: flex; flex-wrap: wrap; gap: 10px; }
.chips li {
  padding: 6px 14px; border-radius: 999px; font-size: .88rem; font-weight: 600;
  background: rgba(255, 255, 255, .7); border: 1.5px solid var(--line);
}

.quiz-wrap { position: relative; scroll-margin-top: 110px; }

@media (max-width: 960px) {
  .hero-inner { grid-template-columns: 1fr; gap: 48px; }
  .quiz-wrap { max-width: 520px; }
  .f1, .f4 { display: none; }
}
</style>
