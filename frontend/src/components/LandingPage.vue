<script setup>
import { useReveal } from "../composables/useReveal.js";
import HeroSection from "./HeroSection.vue";
import TopicTape from "./TopicTape.vue";
import ProblemSection from "./ProblemSection.vue";
import HowItWorks from "./HowItWorks.vue";
import FeatureGrid from "./FeatureGrid.vue";
import CompareSection from "./CompareSection.vue";
import PricingSection from "./PricingSection.vue";
import SchoolsSection from "./SchoolsSection.vue";
import JoinSection from "./JoinSection.vue";

// Called here rather than in App so sections are observed again whenever the
// learner comes back from a lesson.
useReveal();
</script>

<template>
  <HeroSection />
  <TopicTape />
  <ProblemSection />
  <HowItWorks />
  <FeatureGrid />
  <CompareSection />
  <PricingSection />
  <SchoolsSection />
  <JoinSection />
</template>
