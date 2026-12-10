<script setup>
import { nextTick, watch } from "vue";
import { route } from "./lessons/route.js";
import RoadProgress from "./components/RoadProgress.vue";
import SiteNav from "./components/SiteNav.vue";
import LandingPage from "./components/LandingPage.vue";
import CourseMap from "./components/lesson/CourseMap.vue";
import LessonPlayer from "./components/lesson/LessonPlayer.vue";
import SiteFooter from "./components/SiteFooter.vue";

// Switching pages starts at the top; landing anchors (#pricing, …) scroll to
// their section once the landing page is back in the DOM.
watch(route, async (to, from) => {
  await nextTick();
  if (to.view === "landing" && to.anchor) {
    document.getElementById(to.anchor)?.scrollIntoView();
  } else if (to.view !== from.view || to.id !== from.id) {
    window.scrollTo({ top: 0, behavior: "instant" });
  }
});
</script>

<template>
  <RoadProgress />
  <SiteNav />
  <main>
    <LessonPlayer v-if="route.view === 'lesson'" :key="route.id" :lesson-id="route.id" />
    <CourseMap v-else-if="route.view === 'map'" />
    <LandingPage v-else />
  </main>
  <SiteFooter />
</template>
