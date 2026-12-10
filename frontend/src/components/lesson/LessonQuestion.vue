<script setup>
// One multiple-choice question. Every option carries its own explanation, so
// a wrong pick is told why it is wrong and what the right answer is.
// Mount with :key="question.id" to reset between questions.
import { computed, ref } from "vue";
import LessonScene from "./LessonScene.vue";
import { t, u } from "../../lessons/state.js";

const props = defineProps({
  question: { type: Object, required: true },
  shuffle: { type: Boolean, default: false },
});
const emit = defineEmits(["answered"]);

function shuffled(list) {
  const a = [...list];
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [a[i], a[j]] = [a[j], a[i]];
  }
  return a;
}

// Order answers like "A, me, B" stay meaningful when shuffled, so shuffling
// is safe for every question in the current content.
const options = props.shuffle ? shuffled(props.question.options) : props.question.options;
// The index of the picked option (-1 before answering). An index, not the
// option itself: a ref would wrap the option in a proxy and break === checks.
const pickedIndex = ref(-1);
const answered = computed(() => pickedIndex.value !== -1);
const picked = computed(() => options[pickedIndex.value]);
const right = options.find((o) => o.correct);

function pick(i) {
  if (answered.value) return;
  pickedIndex.value = i;
  emit("answered", options[i].correct);
}

function state(i) {
  if (!answered.value) return "";
  if (options[i].correct) return "is-right";
  if (i === pickedIndex.value) return "is-wrong";
  return "is-dim";
}
</script>

<template>
  <div class="q">
    <div v-if="question.scene" class="stage">
      <LessonScene :scene="question.scene" />
    </div>
    <div class="body">
      <p class="prompt">{{ t(question.prompt) }}</p>
      <div class="options">
        <button v-for="(o, i) in options" :key="i" class="option" :class="state(i)" :disabled="answered" @click="pick(i)">
          <span class="mark" aria-hidden="true">
            {{ state(i) === "is-right" ? "✓" : state(i) === "is-wrong" ? "✕" : String.fromCharCode(65 + i) }}
          </span>
          {{ t(o.text) }}
        </button>
      </div>
      <Transition name="pop">
        <div v-if="answered" class="explain" :class="picked.correct ? 'good' : 'bad'" aria-live="polite">
          <strong>{{ picked.correct ? u("correct") : u("wrong") }}</strong>
          <p>{{ t(picked.why) }}</p>
          <p v-if="!picked.correct" class="also">{{ t(right.why) }}</p>
          <slot name="after" />
        </div>
      </Transition>
    </div>
  </div>
</template>

<style scoped>
.q {
  display: grid; grid-template-columns: minmax(0, 1fr);
  background: var(--white); border: 3px solid var(--ink); border-radius: var(--radius-lg);
  box-shadow: 8px 8px 0 var(--ink); overflow: hidden;
}
@media (min-width: 860px) {
  .q:has(.stage) { grid-template-columns: minmax(0, 5fr) minmax(0, 6fr); }
  .q:has(.stage) .stage { border-bottom: 0; border-right: 3px solid var(--ink); }
}
.stage { border-bottom: 3px solid var(--ink); background: #bfe6b4; display: grid; align-content: center; }
.body { padding: 20px 22px 24px; display: grid; gap: 14px; align-content: start; }
.prompt { font-family: var(--font-display); font-size: 1.3rem; font-weight: 800; line-height: 1.25; }
.options { display: grid; gap: 8px; }
.option {
  display: flex; align-items: center; gap: 12px; text-align: left;
  padding: 12px 14px; border-radius: 14px;
  border: 2.5px solid var(--ink); background: var(--white);
  font-weight: 700; cursor: pointer;
  transition: transform .15s ease, box-shadow .15s ease, background .2s ease, opacity .2s ease;
}
.option:not(:disabled):hover { transform: translate(-2px, -2px); box-shadow: 3px 3px 0 var(--ink); background: var(--sun-soft); }
.option:disabled { cursor: default; }
.mark {
  display: grid; place-items: center; flex: none;
  width: 26px; height: 26px; border-radius: 50%; border: 2.5px solid var(--ink);
  font-size: .78rem; font-weight: 900;
}
.option.is-right { background: var(--mint-soft); border-color: #0f8f6b; }
.option.is-right .mark { background: var(--mint); border-color: #0f8f6b; color: var(--white); }
.option.is-wrong { background: var(--coral-soft); border-color: #d2422f; }
.option.is-wrong .mark { background: var(--coral); border-color: #d2422f; color: var(--white); }
.option.is-dim { opacity: .45; }
.explain { border-radius: 14px; padding: 14px 16px; display: grid; gap: 6px; }
.explain.good { background: var(--mint-soft); }
.explain.bad { background: var(--coral-soft); }
.explain strong { font-size: 1.05rem; }
.explain .also { color: var(--ink-2); }
.pop-enter-active { transition: opacity .3s ease, transform .3s cubic-bezier(.3, 1.5, .5, 1); }
.pop-enter-from { opacity: 0; transform: translateY(8px) scale(.97); }
</style>
