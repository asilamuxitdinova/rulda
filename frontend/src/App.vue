<script setup>
import { useReveal } from "./composables/useReveal.js";
import RoadProgress from "./components/RoadProgress.vue";
import SiteNav from "./components/SiteNav.vue";
import HeroSection from "./components/HeroSection.vue";
import TopicTape from "./components/TopicTape.vue";
import ProblemSection from "./components/ProblemSection.vue";
import HowItWorks from "./components/HowItWorks.vue";
import FeatureGrid from "./components/FeatureGrid.vue";
import CompareSection from "./components/CompareSection.vue";
import PricingSection from "./components/PricingSection.vue";
import SchoolsSection from "./components/SchoolsSection.vue";
import JoinSection from "./components/JoinSection.vue";
import SiteFooter from "./components/SiteFooter.vue";

useReveal();
</script>

<template>
  <RoadProgress />
  <SiteNav />
  <main>
    <HeroSection />
    <TopicTape />
    <ProblemSection />
    <HowItWorks />
    <FeatureGrid />
    <CompareSection />
    <PricingSection />
    <SchoolsSection />
    <JoinSection />
  </main>
  <SiteFooter />
</template>
