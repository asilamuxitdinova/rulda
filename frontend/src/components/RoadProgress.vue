<script setup>
import { ref } from "vue";
import { useScrollProgress } from "../composables/useReveal.js";

// A thin road along the top of the window; the little car drives along it as
// you scroll, and reaches the end at the sign-up form.
const progress = ref(0);
useScrollProgress(progress);
</script>

<template>
  <div class="road" aria-hidden="true">
    <div class="lane"></div>
    <div class="car" :style="{ left: `calc(${progress * 100}% - ${progress * 34}px)` }">
      <svg viewBox="0 0 34 16" width="34" height="16">
        <rect x="1" y="1" width="32" height="14" rx="5" fill="var(--sun)" stroke="var(--ink)" stroke-width="1.5" />
        <rect x="20" y="3.5" width="7" height="9" rx="2" fill="var(--night)" opacity=".75" />
        <rect x="6" y="3.5" width="5" height="9" rx="1.5" fill="var(--night)" opacity=".45" />
      </svg>
    </div>
  </div>
</template>

<style scoped>
.road {
  position: fixed; inset: 0 0 auto 0; z-index: 60;
  height: 20px;
  background: var(--night);
  pointer-events: none;
}
.lane {
  position: absolute; left: 0; right: 0; top: 9px; height: 2px;
  background: repeating-linear-gradient(90deg, rgba(255, 255, 255, .55) 0 14px, transparent 14px 26px);
}
.car { position: absolute; top: 2px; transition: left .12s linear; }
</style>
