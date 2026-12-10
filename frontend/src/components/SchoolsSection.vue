<template>
  <section id="schools" class="section schools">
    <div class="container">
      <div class="panel reveal">
        <div class="copy">
          <p class="kicker" style="color: var(--sun)">For driving schools</p>
          <h2>Teaching practical only? <span>Let Rulda handle theory.</span></h2>
          <p class="text">
            Since theory classes became optional, some schools now teach practical only. Bundle Rulda
            into your course and see each student's progress and readiness before they sit the theory exam.
          </p>
          <a href="#join" class="btn btn-sun">Partner with us →</a>
        </div>

        <div class="dash" aria-hidden="true">
          <p class="dash-title">Your students</p>
          <div v-for="s in [['Dilnoza', 92, 'var(--mint)'], ['Jasur', 71, 'var(--sun)'], ['Malika', 48, 'var(--coral)']]"
            :key="s[0]" class="student">
            <span class="name">{{ s[0] }}</span>
            <span class="bar"><span class="fill" :style="{ width: `${s[1]}%`, background: s[2] }"></span></span>
            <span class="pct">{{ s[1] }}%</span>
          </div>
          <p class="dash-note">Readiness score · sample data</p>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.schools { padding-top: 0; background: var(--paper); }
.panel {
  display: grid; grid-template-columns: 1.2fr 1fr; gap: 48px; align-items: center;
  padding: clamp(32px, 5vw, 56px); border-radius: 36px;
  background: var(--night); color: var(--white);
  border: 3px solid var(--ink); box-shadow: 12px 12px 0 var(--sky);
}
h2 { font-size: clamp(1.9rem, 3.6vw, 2.8rem); font-weight: 800; margin-bottom: 18px; }
h2 span { color: var(--sky); }
.text { color: #c4cbe2; margin-bottom: 28px; max-width: 52ch; }

.dash {
  background: var(--white); color: var(--ink);
  border-radius: var(--radius-lg); padding: 24px; display: grid; gap: 16px;
  transform: rotate(2deg);
  box-shadow: 0 30px 60px -20px rgba(0, 0, 0, .5);
}
.dash-title { font-family: var(--font-display); font-weight: 800; font-size: 1.2rem; }
.student { display: grid; grid-template-columns: 70px 1fr 44px; gap: 12px; align-items: center; font-weight: 700; font-size: .92rem; }
.bar { height: 12px; border-radius: 999px; background: #eef0f6; overflow: hidden; }
.fill { display: block; height: 100%; border-radius: inherit; transform-origin: left; transition: transform 1.2s cubic-bezier(.2, .7, .2, 1); transform: scaleX(0); }
.panel.is-visible .fill { transform: scaleX(1); }
.pct { text-align: right; color: var(--ink-2); }
.dash-note { font-size: .78rem; color: var(--ink-3); }

@media (max-width: 900px) { .panel { grid-template-columns: 1fr; } .dash { transform: none; } }
</style>
