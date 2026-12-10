<script setup>
// Plays one lesson in the 6-step format: hook, teach, example, practice,
// memory aid, recap. Practice draws a fresh set from the lesson's question
// pool on every run, preferring questions the learner did not see last time.
import { computed, nextTick, ref, watch } from "vue";
import LessonScene from "./LessonScene.vue";
import LessonQuestion from "./LessonQuestion.vue";
import { lessons, moduleOf, readyOrder } from "../../lessons/content.js";
import { lang, saveResult, stepName, t, u } from "../../lessons/state.js";

const props = defineProps({ lessonId: { type: String, required: true } });

const STEPS = ["hook", "teach", "example", "practice", "memoryAid", "recap"];
const PRACTICE_PER_RUN = 6;
const PASS_SHARE = 5 / 6;

const lesson = computed(() => lessons[props.lessonId]);
const mod = computed(() => moduleOf(props.lessonId));
const s = computed(() => lesson.value.steps);
const nextId = computed(() => readyOrder[readyOrder.indexOf(props.lessonId) + 1]);

const step = ref(0);
const reached = ref(0);
const teachIndex = ref(0);
const exampleDone = ref(false);
const practice = ref([]);
const practiceIndex = ref(0);
const results = ref([]);
let lastShown = [];

const key = computed(() => STEPS[step.value]);
const section = computed(() => s.value.teach[teachIndex.value]);
const currentQ = computed(() => practice.value[practiceIndex.value]);
const currentAnswered = computed(() => results.value[practiceIndex.value] !== undefined);
const score = computed(() => results.value.filter(Boolean).length);
const passed = computed(() => score.value / practice.value.length >= PASS_SHARE);

function shuffled(list) {
  const a = [...list];
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [a[i], a[j]] = [a[j], a[i]];
  }
  return a;
}

function drawPractice() {
  const pool = s.value.practice;
  const fresh = shuffled(pool.filter((q) => !lastShown.includes(q.id)));
  const seen = shuffled(pool.filter((q) => lastShown.includes(q.id)));
  practice.value = [...fresh, ...seen].slice(0, Math.min(PRACTICE_PER_RUN, pool.length));
  lastShown = practice.value.map((q) => q.id);
  practiceIndex.value = 0;
  results.value = [];
}

function reset() {
  step.value = 0;
  reached.value = 0;
  teachIndex.value = 0;
  exampleDone.value = false;
  lastShown = [];
  drawPractice();
}
watch(() => props.lessonId, reset, { immediate: true });

// After any move, bring the step bar back into view if it has scrolled off.
const road = ref(null);
function scrollUp() {
  nextTick(() => {
    if (road.value && road.value.getBoundingClientRect().top < 100) {
      road.value.scrollIntoView({ behavior: "smooth", block: "start" });
    }
  });
}

function go(i) {
  step.value = i;
  reached.value = Math.max(reached.value, i);
  scrollUp();
}

const canNext = computed(() => {
  if (key.value === "example") return exampleDone.value;
  if (key.value === "practice") return currentAnswered.value;
  return key.value !== "recap";
});

function next() {
  if (!canNext.value) return;
  if (key.value === "teach" && teachIndex.value < s.value.teach.length - 1) {
    teachIndex.value++;
    scrollUp();
    return;
  }
  if (key.value === "practice" && practiceIndex.value < practice.value.length - 1) {
    practiceIndex.value++;
    scrollUp();
    return;
  }
  if (key.value === "practice") saveResult(props.lessonId, score.value, practice.value.length);
  go(step.value + 1);
}

function back() {
  if (key.value === "teach" && teachIndex.value > 0) {
    teachIndex.value--;
    scrollUp();
    return;
  }
  if (step.value > 0) go(step.value - 1);
}

function retry() {
  drawPractice();
  go(STEPS.indexOf("practice"));
}

function record(correct) {
  results.value[practiceIndex.value] = correct;
}

const nextLabel = computed(() => {
  if (key.value === "hook") return u("start");
  if (key.value === "practice" && practiceIndex.value === practice.value.length - 1) return u("finishPractice");
  return u("next");
});
</script>

<template>
  <div class="player">
    <div class="container">
      <header class="bar">
        <a href="#/learn" class="crumb">← {{ u("course") }}</a>
        <div class="lang" role="group" aria-label="Language / Til">
          <button :aria-pressed="lang === 'uz'" @click="lang = 'uz'">O'zbekcha</button>
          <button :aria-pressed="lang === 'en'" @click="lang = 'en'">English</button>
        </div>
      </header>

      <div class="title-row">
        <span class="badge">{{ lesson.id.toUpperCase() }}</span>
        <span class="meta">{{ t(mod.title) }} · {{ lesson.minutes }} {{ u("minutes") }}</span>
      </div>
      <h1 class="title">{{ t(lesson.title) }}</h1>

      <!-- Step road: the car drives along the six steps -->
      <ol ref="road" class="road" aria-label="Steps">
        <li v-for="(k, i) in STEPS" :key="k" :class="{ now: i === step, past: i < step }">
          <button :disabled="i > reached" :aria-current="i === step ? 'step' : undefined" @click="go(i)">
            <span class="dot">{{ i < step ? "✓" : i + 1 }}</span>
            <span class="name">{{ stepName(k) }}</span>
          </button>
        </li>
      </ol>

      <Transition name="slide" mode="out-in">
        <!-- 1. Hook -->
        <section v-if="key === 'hook'" key="hook" class="panel hook">
          <div v-if="s.hook.scene" class="hook-scene"><LessonScene :scene="s.hook.scene" /></div>
          <div class="hook-text">
            <span class="kicker">{{ stepName("hook") }}</span>
            <p>{{ t(s.hook.text) }}</p>
          </div>
        </section>

        <!-- 2. Teach, one section at a time -->
        <section v-else-if="key === 'teach'" :key="`teach${teachIndex}`" class="panel teach"
          :class="{ 'has-scene': section.scene }">
          <div class="teach-text">
            <span class="kicker">{{ u("section") }} {{ teachIndex + 1 }}/{{ s.teach.length }}</span>
            <h2>{{ t(section.heading) }}</h2>
            <p>{{ t(section.body) }}</p>
            <ul v-if="section.points" class="points">
              <li v-for="(p, i) in section.points" :key="i">{{ t(p) }}</li>
            </ul>
          </div>
          <div v-if="section.scene" class="teach-scene"><LessonScene :scene="section.scene" /></div>
        </section>

        <!-- 3. Worked example -->
        <section v-else-if="key === 'example'" key="example" class="stack">
          <div>
            <span class="kicker">{{ u("workedExample") }}</span>
            <p class="hint">{{ u("tryFirst") }}</p>
          </div>
          <LessonQuestion :key="s.example.id" :question="s.example" @answered="exampleDone = true" />
          <Transition name="pop">
            <div v-if="exampleDone" class="walk">
              <strong>{{ u("walkthrough") }}</strong>
              <p>{{ t(s.example.walkthrough) }}</p>
            </div>
          </Transition>
        </section>

        <!-- 4. Practice -->
        <section v-else-if="key === 'practice'" key="practice" class="stack">
          <div class="practice-head">
            <span class="kicker">{{ u("question") }} {{ practiceIndex + 1 }} {{ u("of") }} {{ practice.length }}</span>
            <ol class="lights" aria-hidden="true">
              <li v-for="(q, i) in practice" :key="q.id"
                :class="{ on: results[i] === true, off: results[i] === false, cur: i === practiceIndex }" />
            </ol>
          </div>
          <Transition name="swap" mode="out-in">
            <LessonQuestion :key="currentQ.id" :question="currentQ" shuffle
              @answered="record" />
          </Transition>
        </section>

        <!-- 5. Memory aid -->
        <section v-else-if="key === 'memoryAid'" key="memory" class="panel memory">
          <span class="kicker">{{ u("remember") }}</span>
          <div class="plate">
            <p class="phrase">{{ t(s.memoryAid.phrase) }}</p>
          </div>
          <p class="memory-text">{{ t(s.memoryAid.text) }}</p>
        </section>

        <!-- 6. Recap -->
        <section v-else key="recap" class="panel recap">
          <div class="result" :class="passed ? 'great' : 'ok'">
            <span class="kicker">{{ u("score") }}</span>
            <strong>{{ score }}/{{ practice.length }}</strong>
            <span>{{ passed ? u("great") : u("almost") }}</span>
          </div>
          <div>
            <h2>{{ u("takeaways") }}</h2>
            <ul class="checks">
              <li v-for="(r, i) in s.recap" :key="i">{{ t(r) }}</li>
            </ul>
          </div>
          <div class="row">
            <a v-if="nextId && passed" :href="`#/learn/${nextId}`" class="btn btn-sun">{{ u("nextLesson") }} →</a>
            <button class="btn" :class="passed ? 'btn-ghost' : 'btn-sun'" @click="retry">{{ u("retry") }}</button>
            <a v-if="nextId && !passed" :href="`#/learn/${nextId}`" class="btn btn-ghost">{{ u("nextLesson") }} →</a>
            <a href="#/learn" class="btn btn-ghost">{{ u("toCourse") }}</a>
          </div>
          <p class="note">{{ u("ruleNote") }}</p>
        </section>
      </Transition>

      <nav v-if="key !== 'recap'" class="controls">
        <button class="btn btn-ghost" :disabled="step === 0 && teachIndex === 0" @click="back">← {{ u("back") }}</button>
        <button class="btn btn-sun" :disabled="!canNext" @click="next">{{ nextLabel }} →</button>
      </nav>
    </div>
  </div>
</template>

<style scoped>
.player { padding: 28px 0 90px; }
.road { scroll-margin-top: 110px; }
.bar { display: flex; justify-content: space-between; align-items: center; gap: 16px; flex-wrap: wrap; }
.crumb { font-weight: 800; text-decoration: none; color: var(--ink-2); }
.crumb:hover { color: var(--ink); }
.lang { display: inline-flex; border: 2.5px solid var(--ink); border-radius: 999px; overflow: hidden; background: var(--white); }
.lang button { border: 0; background: none; padding: 6px 14px; font-weight: 800; font-size: .85rem; cursor: pointer; }
.lang button[aria-pressed="true"] { background: var(--ink); color: var(--sun); }

.title-row { display: flex; align-items: center; gap: 12px; margin-top: 28px; flex-wrap: wrap; }
.badge { background: var(--night); color: var(--sun); font-weight: 800; font-size: .78rem; letter-spacing: .1em; padding: 4px 10px; border-radius: 8px; }
.meta { color: var(--ink-3); font-weight: 700; font-size: .92rem; }
.title { font-size: clamp(2rem, 5vw, 3.2rem); font-weight: 800; margin-top: 10px; }

.road {
  list-style: none; padding: 12px; margin: 26px 0 30px;
  display: grid; grid-template-columns: repeat(6, 1fr); gap: 0;
  background: var(--night); border-radius: 999px; position: relative;
}
.road::before {
  content: ""; position: absolute; left: 7%; right: 7%; top: 50%; height: 0;
  border-top: 3px dashed rgba(255, 255, 255, .35);
}
.road li { position: relative; display: flex; justify-content: center; }
.road button {
  display: flex; align-items: center; gap: 8px; border: 0; background: var(--night);
  color: rgba(255, 255, 255, .55); padding: 4px 10px; border-radius: 999px;
  font-weight: 800; font-size: .82rem; cursor: pointer; position: relative;
}
.road button:disabled { cursor: default; }
.dot {
  display: grid; place-items: center; width: 28px; height: 28px; border-radius: 50%;
  background: #24304f; color: rgba(255, 255, 255, .7); font-size: .8rem; flex: none;
  transition: background .3s ease, box-shadow .3s ease;
}
.past .dot { background: var(--mint); color: var(--night); }
.past button { color: rgba(255, 255, 255, .85); }
.now .dot { background: var(--sun); color: var(--night); box-shadow: 0 0 14px var(--sun); }
.now button { color: var(--white); }
@media (max-width: 860px) {
  .road .name { display: none; }
  .road li.now .name { display: inline; }
  .road { grid-template-columns: repeat(6, auto); justify-content: space-between; padding: 8px; }
  .road button { padding: 2px; gap: 6px; font-size: .78rem; }
  .dot { width: 26px; height: 26px; }
}

.kicker { color: var(--coral); margin-bottom: 10px; }
.panel {
  background: var(--white); border: 3px solid var(--ink); border-radius: var(--radius-lg);
  box-shadow: 8px 8px 0 var(--ink); overflow: hidden;
}
.stack { display: grid; gap: 16px; }
.hint { color: var(--ink-2); font-weight: 600; }

.hook { display: grid; background: var(--night); color: var(--white); }
.hook-text { padding: clamp(24px, 4vw, 44px); display: grid; align-content: center; }
.hook-text .kicker { color: var(--sun); }
.hook-text p { font-family: var(--font-display); font-size: clamp(1.3rem, 2.6vw, 1.85rem); font-weight: 700; line-height: 1.3; }
.hook-scene { background: #bfe6b4; }
@media (min-width: 860px) {
  .hook:has(.hook-scene) { grid-template-columns: minmax(0, 5fr) minmax(0, 6fr); }
}

.teach { display: grid; }
.teach-text { padding: clamp(22px, 4vw, 40px); display: grid; gap: 14px; align-content: start; }
.teach h2 { font-size: clamp(1.5rem, 3vw, 2.1rem); }
.teach-text > p { font-size: 1.08rem; color: var(--ink-2); }
.teach-scene { background: #bfe6b4; border-top: 3px solid var(--ink); }
@media (min-width: 860px) {
  .teach.has-scene { grid-template-columns: minmax(0, 6fr) minmax(0, 5fr); }
  .teach-scene { border-top: 0; border-left: 3px solid var(--ink); display: grid; align-content: center; }
}
.points { list-style: none; padding: 0; margin: 4px 0 0; display: grid; gap: 8px; }
.points li {
  position: relative; padding: 10px 14px 10px 44px; border-radius: 14px; background: var(--sun-soft); font-weight: 700;
}
.points li::before {
  content: ""; position: absolute; left: 16px; top: 50%; width: 12px; height: 12px; margin-top: -6px;
  background: var(--sun); border: 2px solid var(--ink); transform: rotate(45deg); border-radius: 2px;
}

.walk { background: var(--sky-soft); border: 2.5px dashed var(--sky); border-radius: var(--radius); padding: 18px 20px; display: grid; gap: 6px; }
.walk p { color: var(--ink-2); }

.practice-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.practice-head .kicker { margin: 0; }
.lights { list-style: none; margin: 0; padding: 6px 10px; display: flex; gap: 7px; background: var(--night); border-radius: 999px; }
.lights li { width: 14px; height: 14px; border-radius: 50%; background: #39446a; transition: background .3s ease, box-shadow .3s ease; }
.lights li.cur { background: var(--sun); box-shadow: 0 0 10px var(--sun); }
.lights li.on { background: var(--mint); box-shadow: 0 0 10px var(--mint); }
.lights li.off { background: var(--coral); box-shadow: 0 0 10px var(--coral); }

.memory { padding: clamp(26px, 5vw, 52px); display: grid; justify-items: center; text-align: center; gap: 22px;
  background: repeating-linear-gradient(-45deg, var(--sky-soft) 0 18px, #d4e6ff 18px 36px); }
.plate {
  background: #1d5fd1; color: var(--white); border: 4px solid var(--white); outline: 3px solid #1d5fd1;
  border-radius: 18px; padding: 22px 30px; max-width: 640px; box-shadow: 8px 8px 0 var(--ink);
  transform: rotate(-1.5deg);
}
.phrase { font-family: var(--font-display); font-weight: 800; font-size: clamp(1.4rem, 3.4vw, 2.2rem); line-height: 1.2; }
.memory-text { max-width: 600px; font-size: 1.08rem; font-weight: 600; color: var(--ink-2); }

.recap { padding: clamp(24px, 4vw, 44px); display: grid; gap: 26px; }
.result { display: grid; gap: 4px; }
.result .kicker { margin-bottom: 0; }
.result strong { font-family: var(--font-display); font-size: 4rem; line-height: 1; }
.result.great strong { color: var(--mint); }
.result.ok strong { color: var(--coral); }
.result span:last-child { font-weight: 800; font-size: 1.1rem; }
.recap h2 { font-size: 1.5rem; margin-bottom: 12px; }
.checks { list-style: none; padding: 0; margin: 0; display: grid; gap: 10px; }
.checks li { position: relative; padding-left: 36px; font-weight: 600; }
.checks li::before {
  content: "✓"; position: absolute; left: 0; top: 0; width: 24px; height: 24px; border-radius: 50%;
  display: grid; place-items: center; background: var(--mint); color: var(--white); font-size: .8rem; font-weight: 900;
}
.row { display: flex; flex-wrap: wrap; gap: 10px; }
.note { font-size: .85rem; color: var(--ink-3); }

.controls { display: flex; justify-content: space-between; gap: 12px; margin-top: 24px; }
.controls .btn:disabled { opacity: .4; cursor: not-allowed; transform: none; box-shadow: none; }

.slide-enter-active, .slide-leave-active { transition: opacity .25s ease, transform .25s ease; }
.slide-enter-from { opacity: 0; transform: translateX(24px); }
.slide-leave-to { opacity: 0; transform: translateX(-24px); }
.swap-enter-active, .swap-leave-active { transition: opacity .2s ease, transform .2s ease; }
.swap-enter-from { opacity: 0; transform: scale(.98); }
.swap-leave-to { opacity: 0; transform: scale(1.02); }
.pop-enter-active { transition: opacity .3s ease, transform .3s cubic-bezier(.3, 1.5, .5, 1); }
.pop-enter-from { opacity: 0; transform: translateY(8px) scale(.97); }
</style>
