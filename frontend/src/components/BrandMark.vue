<script setup>
defineProps({ light: { type: Boolean, default: false } });
</script>

<template>
  <span class="brand-mark" :class="{ light }">
    <svg viewBox="0 0 100 100" width="30" height="30" aria-hidden="true">
      <rect x="15" y="15" width="70" height="70" rx="10" transform="rotate(45 50 50)" fill="#fff" stroke="var(--ink)" stroke-width="5" />
      <rect x="29" y="29" width="42" height="42" rx="6" transform="rotate(45 50 50)" fill="var(--sun)" />
    </svg>
    Rulda
  </span>
</template>

<style scoped>
.brand-mark {
  display: inline-flex; align-items: center; gap: 10px;
  font-family: var(--font-display); font-weight: 800; font-size: 1.5rem; letter-spacing: -0.03em;
  color: var(--ink);
}
.brand-mark svg { transition: transform .4s cubic-bezier(.3, 1.6, .5, 1); }
.brand-mark:hover svg { transform: rotate(90deg); }
.light { color: var(--white); }
</style>
