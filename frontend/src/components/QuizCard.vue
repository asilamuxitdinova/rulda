<script setup>
import { computed, ref } from "vue";
import IntersectionScene from "./IntersectionScene.vue";
import RoadSign from "./RoadSign.vue";

// Three sample questions, each with an explanation for every option:
// that is the core of what Rulda does differently.
const questions = [
  {
    kind: "scene",
    tag: "Lesson 4 · Priority",
    prompt: "Which car goes first?",
    options: [
      { id: "blue", label: "The blue car" },
      { id: "orange", label: "The orange car" },
    ],
    answer: "blue",
    why: {
      blue: "The blue car is on the main road, marked by the yellow diamond sign, so it goes first.",
      orange:
        "The orange car faces a give-way sign, so it waits. “Car on the right goes first” applies only at intersections of equal roads.",
    },
  },
  {
    kind: "sign",
    sign: "give-way",
    tag: "Lesson 1 · Signs",
    prompt: "What does this sign mean?",
    options: [
      { id: "give", label: "Give way" },
      { id: "danger", label: "Danger ahead" },
      { id: "noentry", label: "No entry" },
    ],
    answer: "give",
    why: {
      give: "An upside-down triangle means give way to traffic on the road you're joining.",
      danger: "Warning signs like “danger ahead” are triangles pointing up. This one points down.",
      noentry: "“No entry” is a red circle with a white bar, not a triangle.",
    },
  },
  {
    kind: "sign",
    sign: "no-entry",
    tag: "Lesson 2 · Signs",
    prompt: "And this one?",
    options: [
      { id: "noentry", label: "No entry" },
      { id: "nostop", label: "No stopping" },
      { id: "endmain", label: "End of main road" },
    ],
    answer: "noentry",
    why: {
      noentry: "A red disc with a white bar means no entry for any vehicle from this side.",
      nostop: "“No stopping” is a blue disc with a red ring and a red cross.",
      endmain: "“End of main road” is the yellow diamond crossed out with black lines.",
    },
  },
];

const index = ref(0);
const picked = ref("");
const results = ref([]); // true/false per answered question
const finished = ref(false);

const q = computed(() => questions[index.value]);
const answered = computed(() => picked.value !== "");
const correct = computed(() => picked.value === q.value.answer);
const score = computed(() => results.value.filter(Boolean).length);

function pick(id) {
  if (answered.value) return;
  picked.value = id;
  results.value.push(id === q.value.answer);
}

function next() {
  if (index.value === questions.length - 1) {
    finished.value = true;
    return;
  }
  index.value++;
  picked.value = "";
}

function restart() {
  index.value = 0;
  picked.value = "";
  results.value = [];
  finished.value = false;
}

function optionState(id) {
  if (!answered.value) return "";
  if (id === q.value.answer) return "is-right";
  if (id === picked.value) return "is-wrong";
  return "is-dim";
}
</script>

<template>
  <div class="card">
    <div class="tilt-tab" aria-hidden="true">Try it</div>

    <header class="head">
      <span class="tag">{{ finished ? "Your result" : q.tag }}</span>
      <ol class="lights" aria-label="Progress">
        <li v-for="(qq, i) in questions" :key="i"
          :class="{ on: results[i] === true, off: results[i] === false, now: i === index && !finished }">
          <span class="visually-hidden">
            Question {{ i + 1 }}: {{ results[i] === undefined ? "not answered" : results[i] ? "correct" : "wrong" }}
          </span>
        </li>
      </ol>
    </header>

    <!-- Finished -->
    <div v-if="finished" class="done">
      <div class="score" :class="score === 3 ? 'great' : 'ok'">
        <strong>{{ score }}/3</strong>
        <span>{{ score === 3 ? "Ready to roll!" : "Almost there" }}</span>
      </div>
      <p v-if="score === 3">
        Nice. In Rulda your readiness score is built from new, unseen scenarios like these, so you
        know you understand the rules, not just remember the answers.
      </p>
      <p v-else>
        In Rulda, the questions you miss come back later with new pictures until you get them right.
        That's how a mistake turns into understanding.
      </p>
      <div class="row">
        <a href="#/learn/m04-l01" class="btn btn-sun btn-small">Try the full lesson →</a>
        <a href="#join" class="btn btn-ghost btn-small">Join the pilot</a>
        <button class="btn btn-ghost btn-small" @click="restart">Start over</button>
      </div>
    </div>

    <!-- Question -->
    <template v-else>
      <div class="stage" :class="q.kind">
        <Transition name="swap" mode="out-in">
          <IntersectionScene v-if="q.kind === 'scene'" key="scene" :moving="answered" :disabled="answered"
            :picked="picked" @pick="pick" />
          <div v-else :key="q.sign" class="sign-stage">
            <RoadSign :type="q.sign" :size="128" />
          </div>
        </Transition>
      </div>

      <div class="body">
        <p class="prompt">
          {{ q.prompt }}
          <span v-if="q.kind === 'scene' && !answered" class="hint">Tap a car or an answer.</span>
        </p>

        <div class="options">
          <button v-for="o in q.options" :key="o.id" class="option" :class="optionState(o.id)"
            :disabled="answered" @click="pick(o.id)">
            <span class="mark" aria-hidden="true">
              {{ optionState(o.id) === "is-right" ? "✓" : optionState(o.id) === "is-wrong" ? "✕" : "" }}
            </span>
            {{ o.label }}
          </button>
        </div>

        <Transition name="pop">
          <div v-if="answered" class="explain" :class="correct ? 'good' : 'bad'" aria-live="polite">
            <strong>{{ correct ? "Correct!" : "Not quite." }}</strong>
            <p>{{ q.why[picked] }}</p>
            <p v-if="!correct" class="also">{{ q.why[q.answer] }}</p>
            <button class="btn btn-small next" @click="next">
              {{ index === questions.length - 1 ? "See my result" : "Next question →" }}
            </button>
          </div>
        </Transition>
      </div>
    </template>
  </div>
</template>

<style scoped>
.card {
  position: relative;
  background: var(--white);
  border: 3px solid var(--ink);
  border-radius: var(--radius-lg);
  box-shadow: 10px 10px 0 var(--ink);
  overflow: hidden;
}
.tilt-tab {
  position: absolute; top: 18px; right: -34px; z-index: 2;
  transform: rotate(35deg);
  background: var(--coral); color: var(--white);
  font-weight: 800; font-size: .75rem; letter-spacing: .12em; text-transform: uppercase;
  padding: 4px 44px;
}

.head {
  display: flex; align-items: center; justify-content: space-between; gap: 12px;
  padding: 14px 18px; border-bottom: 3px solid var(--ink);
  background: var(--sun-soft);
}
.tag { font-weight: 800; font-size: .85rem; }
.lights {
  list-style: none; margin: 0 58px 0 0; padding: 5px 8px; display: flex; gap: 6px;
  background: var(--night); border-radius: 999px;
}
.lights li {
  width: 14px; height: 14px; border-radius: 50%; background: #39446a;
  transition: background .3s ease, box-shadow .3s ease;
}
.lights li.now { background: var(--sun); box-shadow: 0 0 10px var(--sun); }
.lights li.on { background: var(--mint); box-shadow: 0 0 10px var(--mint); }
.lights li.off { background: var(--coral); box-shadow: 0 0 10px var(--coral); }

.stage { border-bottom: 3px solid var(--ink); background: #bfe6b4; }
.stage.sign {
  background:
    radial-gradient(circle at 50% 50%, rgba(255, 255, 255, .9), transparent 60%),
    repeating-linear-gradient(-45deg, var(--sky-soft) 0 14px, #d4e6ff 14px 28px);
}
.sign-stage { display: grid; place-items: center; aspect-ratio: 4 / 3; }

.body { padding: 18px 20px 22px; display: grid; gap: 14px; }
.prompt { font-family: var(--font-display); font-size: 1.35rem; font-weight: 800; }
.hint { display: block; font-family: var(--font-body); font-size: .88rem; font-weight: 600; color: var(--ink-3); margin-top: 2px; }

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
  width: 24px; height: 24px; border-radius: 50%; border: 2.5px solid var(--ink);
  font-size: .8rem; font-weight: 900;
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
.next { justify-self: start; margin-top: 6px; }

.done { padding: 26px 22px 24px; display: grid; gap: 16px; }
.score { display: flex; align-items: baseline; gap: 14px; }
.score strong { font-family: var(--font-display); font-size: 3.6rem; line-height: 1; }
.score span { font-weight: 800; font-size: 1.1rem; }
.score.great strong { color: var(--mint); }
.score.ok strong { color: var(--coral); }
.done p { color: var(--ink-2); }
.row { display: flex; flex-wrap: wrap; gap: 10px; }

.swap-enter-active, .swap-leave-active { transition: opacity .25s ease, transform .25s ease; }
.swap-enter-from { opacity: 0; transform: scale(.94); }
.swap-leave-to { opacity: 0; transform: scale(1.04); }
.pop-enter-active { transition: opacity .3s ease, transform .3s cubic-bezier(.3, 1.5, .5, 1); }
.pop-enter-from { opacity: 0; transform: translateY(8px) scale(.97); }
</style>
