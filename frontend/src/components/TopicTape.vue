<script setup>
const topics = ["Road signs", "Markings", "Priority", "Intersections", "Overtaking", "Safety", "Mock exams", "Readiness"];
</script>

<template>
  <div class="tape-wrap">
    <div class="tape" aria-label="Topics covered: road signs, markings, priority, intersections, overtaking, safety, mock exams, readiness">
      <div class="track" aria-hidden="true">
        <template v-for="n in 2" :key="n">
          <span v-for="t in topics" :key="`${n}-${t}`" class="item">{{ t }}<i class="sep"></i></span>
        </template>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* The tilted tape is wider than the screen; clip it sideways only, so its
   shadow still shows below. */
.tape-wrap { overflow-x: clip; position: relative; z-index: 1; }
.tape {
  position: relative; z-index: 1;
  background: var(--sun);
  border-block: 3px solid var(--ink);
  transform: rotate(-1.6deg);
  margin: -24px -20px 0;
  overflow: hidden;
  box-shadow: 0 8px 0 var(--ink);
}
.track { display: flex; width: max-content; animation: slide 34s linear infinite; }
.item {
  display: inline-flex; align-items: center; gap: 26px; padding: 14px 0 14px 26px;
  font-family: var(--font-display); font-weight: 800; font-size: 1.35rem; text-transform: uppercase; letter-spacing: .02em;
  white-space: nowrap;
}
.sep { width: 14px; height: 14px; background: var(--ink); transform: rotate(45deg); border-radius: 2px; }
@keyframes slide { to { transform: translateX(-50%); } }
</style>
