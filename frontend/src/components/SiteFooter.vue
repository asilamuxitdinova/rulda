<script setup>
import BrandMark from "./BrandMark.vue";
</script>

<template>
  <footer class="footer">
    <div class="container inner">
      <div>
        <BrandMark light />
        <p class="tag">Learn the rules, not just the answers.</p>
      </div>
      <nav aria-label="Footer">
        <a href="#how">How it works</a>
        <a href="#pricing">Pricing</a>
        <a href="#schools">For schools</a>
        <a href="#join">Join the pilot</a>
      </nav>
      <p class="made">Made by Team 404 · Tashkent, 2026</p>
    </div>
  </footer>
</template>

<style scoped>
.footer { background: var(--night); color: #aab3d1; padding: 48px 0 40px; }
.inner { display: grid; grid-template-columns: 1fr auto; gap: 24px 48px; align-items: start; }
.tag { margin-top: 10px; }
nav { display: flex; flex-wrap: wrap; gap: 8px 24px; }
nav a { text-decoration: none; font-weight: 700; color: var(--white); }
nav a:hover { color: var(--sun); }
.made { grid-column: 1 / -1; padding-top: 24px; border-top: 1px solid var(--night-3); font-size: .88rem; }
@media (max-width: 700px) { .inner { grid-template-columns: 1fr; } }
</style>
