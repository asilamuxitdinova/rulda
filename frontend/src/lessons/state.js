import { ref, watch } from "vue";

// Learner language and progress are kept in localStorage until accounts exist.
const LANG_KEY = "rulda.lang";
const PROGRESS_KEY = "rulda.progress";

function load(key, fallback) {
  try {
    const v = JSON.parse(localStorage.getItem(key));
    return v ?? fallback;
  } catch {
    return fallback;
  }
}

export const lang = ref(load(LANG_KEY, "uz") === "en" ? "en" : "uz");
watch(lang, (v) => localStorage.setItem(LANG_KEY, JSON.stringify(v)));

// { [lessonId]: { best: number, total: number, completedAt: string } }
export const progress = ref(load(PROGRESS_KEY, {}));

export function saveResult(lessonId, score, total) {
  const prev = progress.value[lessonId];
  const best = prev && prev.best / prev.total >= score / total ? prev : { best: score, total };
  progress.value = { ...progress.value, [lessonId]: { ...best, completedAt: new Date().toISOString() } };
  localStorage.setItem(PROGRESS_KEY, JSON.stringify(progress.value));
}

// Pick the text for the current language from a { uz, en } object.
export const t = (v) => (v ? v[lang.value] ?? v.uz : "");

// Interface strings.
const ui = {
  course: { uz: "Kurs xaritasi", en: "Course map" },
  back: { uz: "Orqaga", en: "Back" },
  next: { uz: "Keyingisi", en: "Next" },
  start: { uz: "Boshladik", en: "Let's go" },
  minutes: { uz: "daqiqa", en: "min" },
  lesson: { uz: "Dars", en: "Lesson" },
  week: { uz: "Hafta", en: "Week" },
  soon: { uz: "Tez orada", en: "Coming soon" },
  ready: { uz: "Tayyor", en: "Ready" },
  done: { uz: "O'tildi", en: "Done" },
  mock: { uz: "Faqat sinov imtihonlari", en: "Mock exams only" },
  steps: {
    hook: { uz: "Qiziqtirish", en: "Hook" },
    teach: { uz: "Tushuntirish", en: "Teach" },
    example: { uz: "Misol", en: "Example" },
    practice: { uz: "Mashq", en: "Practice" },
    memoryAid: { uz: "Eslab qolish", en: "Memory aid" },
    recap: { uz: "Xulosa", en: "Recap" },
  },
  workedExample: { uz: "Tahlil qilingan misol", en: "Worked example" },
  tryFirst: { uz: "Avval o'zingiz javob bering, keyin tahlilni ko'ring.", en: "Answer it yourself first, then see the walkthrough." },
  walkthrough: { uz: "Qanday o'ylash kerak", en: "How to think it through" },
  correct: { uz: "To'g'ri!", en: "Correct!" },
  wrong: { uz: "Unchalik emas.", en: "Not quite." },
  question: { uz: "Savol", en: "Question" },
  of: { uz: "/", en: "of" },
  finishPractice: { uz: "Natijani ko'rish", en: "See my result" },
  score: { uz: "Mashq natijasi", en: "Practice score" },
  great: { uz: "Zo'r! Mavzu o'zlashtirildi.", en: "Great! You've got this topic." },
  almost: { uz: "Yaxshi, lekin yana bir marta mashq qiling.", en: "Good, but practise once more." },
  retry: { uz: "Mashqni qaytadan (yangi savollar)", en: "Practise again (new questions)" },
  nextLesson: { uz: "Keyingi dars", en: "Next lesson" },
  toCourse: { uz: "Kurs xaritasiga", en: "Back to the course" },
  remember: { uz: "Shuni eslab qoling", en: "Remember this" },
  takeaways: { uz: "Asosiy xulosalar", en: "Key takeaways" },
  you: { uz: "SIZ", en: "YOU" },
  tram: { uz: "Tramvay", en: "Tram" },
  ruleNote: {
    uz: "YHQ band raqamlari hali rasmiy matn bilan tekshirilmoqda.",
    en: "Traffic Rules clause numbers are still being checked against the official text.",
  },
  section: { uz: "Bo'lim", en: "Section" },
  mapTitle: { uz: "4 haftada imtihonga tayyor", en: "Exam-ready in 4 weeks" },
  mapLead: {
    uz: "9 ta modul, 31 ta dars. Har bir dars — 12 daqiqa va 6 qadam. Hozircha 3 ta dars ochiq: sinab ko'ring!",
    en: "9 modules, 31 lessons. Each lesson is 12 minutes in 6 steps. Three lessons are open now: give them a go!",
  },
};
export const u = (key) => t(ui[key]);
export const stepName = (key) => t(ui.steps[key]);
