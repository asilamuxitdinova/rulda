<script setup>
import { onBeforeUnmount, onMounted, ref } from "vue";
import BrandMark from "./BrandMark.vue";

const links = [
  { href: "#/learn", label: "Lessons" },
  { href: "#how", label: "How it works" },
  { href: "#compare", label: "Why Rulda" },
  { href: "#pricing", label: "Pricing" },
  { href: "#schools", label: "For schools" },
];

const scrolled = ref(false);
const open = ref(false);
const onScroll = () => (scrolled.value = window.scrollY > 12);
onMounted(() => window.addEventListener("scroll", onScroll, { passive: true }));
onBeforeUnmount(() => window.removeEventListener("scroll", onScroll));
</script>

<template>
  <header class="nav" :class="{ scrolled, open }">
    <div class="container nav-inner">
      <a href="#top" class="brand" aria-label="Rulda home"><BrandMark /></a>

      <nav class="links" aria-label="Main">
        <a v-for="l in links" :key="l.href" :href="l.href" @click="open = false">{{ l.label }}</a>
      </nav>

      <a href="#join" class="btn btn-sun btn-small cta">Join the pilot</a>

      <button class="burger" :aria-expanded="open" aria-controls="mobile-menu" @click="open = !open">
        <span class="visually-hidden">Menu</span>
        <span></span><span></span>
      </button>
    </div>
    <nav id="mobile-menu" class="mobile" aria-label="Mobile" :hidden="!open">
      <a v-for="l in links" :key="l.href" :href="l.href" @click="open = false">{{ l.label }}</a>
      <a href="#join" class="btn btn-sun" @click="open = false">Join the pilot</a>
    </nav>
  </header>
</template>

<style scoped>
.nav {
  position: sticky; top: 20px; z-index: 50;
  transition: background .25s ease, box-shadow .25s ease;
}
.nav.scrolled, .nav.open {
  background: rgba(255, 250, 241, .9);
  backdrop-filter: blur(14px);
  box-shadow: 0 1px 0 var(--line);
}
.nav-inner { display: flex; align-items: center; gap: 36px; height: 72px; }
.brand { text-decoration: none; }
.links { display: flex; gap: 6px; margin-left: auto; }
.links a {
  padding: 8px 14px; border-radius: 999px;
  text-decoration: none; font-weight: 700; font-size: .95rem; color: var(--ink-2);
  transition: background .15s ease, color .15s ease;
}
.links a:hover { background: var(--sun-soft); color: var(--ink); }
.burger { display: none; }
.mobile { display: none; }

@media (max-width: 860px) {
  .links, .cta { display: none; }
  .burger {
    display: grid; gap: 6px; place-content: center;
    margin-left: auto; width: 46px; height: 46px;
    border: 2.5px solid var(--ink); border-radius: 50%;
    background: var(--sun); cursor: pointer;
  }
  .burger span:not(.visually-hidden) { display: block; width: 18px; height: 2.5px; background: var(--ink); border-radius: 2px; transition: transform .2s ease; }
  .open .burger span:nth-of-type(2) { transform: translateY(4px) rotate(45deg); }
  .open .burger span:nth-of-type(3) { transform: translateY(-4.5px) rotate(-45deg); }
  .mobile {
    display: grid; gap: 4px; padding: 8px 20px 20px;
  }
  .mobile a:not(.btn) { padding: 12px 4px; font-weight: 700; text-decoration: none; border-bottom: 1px solid var(--line); }
  .mobile .btn { margin-top: 12px; }
}
</style>
