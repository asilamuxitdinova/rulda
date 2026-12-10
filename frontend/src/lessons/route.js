import { computed, ref } from "vue";
import { lessons } from "./content.js";

// Tiny hash router. "#/learn" is the course map and "#/learn/<lesson id>" a
// lesson; any other hash (such as "#pricing") is an anchor on the landing page.
const hash = ref(window.location.hash);
window.addEventListener("hashchange", () => (hash.value = window.location.hash));

export const route = computed(() => {
  const m = hash.value.match(/^#\/learn(?:\/([\w-]+))?\/?$/);
  if (!m) return { view: "landing", anchor: hash.value.slice(1) };
  if (m[1] && lessons[m[1]]) return { view: "lesson", id: m[1] };
  return { view: "map" };
});
