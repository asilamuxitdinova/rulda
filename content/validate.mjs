// Checks content/modules.json, content/catalog.json and every lesson under content/lessons/.
// Run with `make validate` (or `node content/validate.mjs`). Exits 1 on errors.
//
// The question budget from the lesson plan (248 minimum, 310 target) is
// reported as progress, not as an error, until all 31 lessons are written.
import { readFileSync, readdirSync, existsSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const root = dirname(fileURLToPath(import.meta.url));
const LANGS = ["uz", "en"];
const MIN_PRACTICE = 7;
const SCENES = {
  light: ["red", "redyellow", "yellow", "green", "flashgreen", "flashyellow", "off"],
  crossroads: ["north", "east", "south", "west"],
};
const TURNS = ["straight", "left", "right"];

const errors = [];
const err = (where, msg) => errors.push(`${where}: ${msg}`);

function text(where, v) {
  if (!v || typeof v !== "object") return err(where, "missing localised text");
  for (const l of LANGS) {
    if (typeof v[l] !== "string" || !v[l].trim()) err(where, `missing "${l}" text`);
  }
}

function scene(where, s) {
  if (s === undefined) return;
  if (!SCENES[s.type]) return err(where, `unknown scene type "${s.type}"`);
  if (s.type === "light") {
    if (!SCENES.light.includes(s.state)) err(where, `unknown light state "${s.state}"`);
    if (s.arrow !== undefined && !["on", "off"].includes(s.arrow)) err(where, `arrow must be "on" or "off"`);
    return;
  }
  const vs = s.vehicles ?? [];
  if (!vs.length) err(where, "crossroads scene needs vehicles");
  if (vs.filter((v) => v.you).length !== 1) err(where, "crossroads scene needs exactly one vehicle with you: true");
  const seen = new Set();
  for (const v of vs) {
    if (!SCENES.crossroads.includes(v.from)) err(where, `vehicle from "${v.from}"`);
    if (seen.has(v.from)) err(where, `two vehicles from "${v.from}"`);
    seen.add(v.from);
    if (!TURNS.includes(v.turn)) err(where, `vehicle turn "${v.turn}"`);
    if (v.kind && v.kind !== "tram") err(where, `vehicle kind "${v.kind}"`);
    if (v.kind === "tram" && !s.tram) err(where, "tram vehicle but no tram tracks (tram: \"ew\" or \"ns\")");
  }
  if (s.pedestrians && !SCENES.crossroads.includes(s.pedestrians)) err(where, `pedestrians "${s.pedestrians}"`);
}

function question(where, q, ids) {
  if (!q.id) err(where, "question without id");
  else if (ids.has(q.id)) err(where, `duplicate question id ${q.id}`);
  else ids.add(q.id);
  text(`${where} prompt`, q.prompt);
  scene(`${where} scene`, q.scene);
  if (!Array.isArray(q.options) || q.options.length < 2) return err(where, "needs at least 2 options");
  if (q.options.filter((o) => o.correct === true).length !== 1) err(where, "needs exactly one correct option");
  q.options.forEach((o, i) => {
    text(`${where} option ${i + 1}`, o.text);
    text(`${where} option ${i + 1} why`, o.why);
  });
}

const modules = JSON.parse(readFileSync(join(root, "modules.json"), "utf8"));
const planned = new Map(); // lesson id -> module id
for (const m of modules) {
  text(`modules.json ${m.id} title`, m.title);
  for (const id of m.lessons) planned.set(id, m.id);
}

const catalog = JSON.parse(readFileSync(join(root, "catalog.json"), "utf8"));
for (const id of planned.keys()) text(`catalog.json ${id}`, catalog[id]);
for (const id of Object.keys(catalog)) if (!planned.has(id)) err("catalog.json", `${id} is not in modules.json`);

const questionIds = new Set();
let lessons = 0;
let questions = 0;
let unverified = 0;
const lessonsDir = join(root, "lessons");
for (const dir of existsSync(lessonsDir) ? readdirSync(lessonsDir) : []) {
  for (const file of readdirSync(join(lessonsDir, dir)).filter((f) => f.endsWith(".json"))) {
    const where = `lessons/${dir}/${file}`;
    let l;
    try {
      l = JSON.parse(readFileSync(join(lessonsDir, dir, file), "utf8"));
    } catch (e) {
      err(where, `invalid JSON: ${e.message}`);
      continue;
    }
    lessons++;
    if (`${l.id}.json` !== file) err(where, `id "${l.id}" does not match file name`);
    if (l.module !== dir) err(where, `module "${l.module}" does not match folder`);
    if (planned.get(l.id) !== l.module) err(where, `not listed under ${l.module} in modules.json`);
    text(`${where} title`, l.title);
    if (!Array.isArray(l.ruleRefs) || !l.ruleRefs.length) err(where, "needs at least one ruleRefs entry");
    unverified += (l.ruleRefs ?? []).filter((r) => !r.verified || !r.clause).length;
    const s = l.steps ?? {};
    text(`${where} hook`, s.hook?.text);
    scene(`${where} hook scene`, s.hook?.scene);
    if (!Array.isArray(s.teach) || !s.teach.length) err(where, "teach needs at least one section");
    (s.teach ?? []).forEach((t, i) => {
      text(`${where} teach ${i + 1} heading`, t.heading);
      text(`${where} teach ${i + 1} body`, t.body);
      (t.points ?? []).forEach((p, j) => text(`${where} teach ${i + 1} point ${j + 1}`, p));
      scene(`${where} teach ${i + 1} scene`, t.scene);
    });
    if (!s.example) err(where, "missing example");
    else {
      question(`${where} example`, s.example, questionIds);
      text(`${where} example walkthrough`, s.example.walkthrough);
    }
    const practice = s.practice ?? [];
    if (practice.length < MIN_PRACTICE) err(where, `needs at least ${MIN_PRACTICE} practice questions, has ${practice.length}`);
    practice.forEach((q, i) => question(`${where} practice ${i + 1}`, q, questionIds));
    text(`${where} memoryAid phrase`, s.memoryAid?.phrase);
    text(`${where} memoryAid text`, s.memoryAid?.text);
    if (!Array.isArray(s.recap) || !s.recap.length) err(where, "recap needs at least one line");
    (s.recap ?? []).forEach((r, i) => text(`${where} recap ${i + 1}`, r));
    questions += (s.example ? 1 : 0) + practice.length;
  }
}

console.log(`lessons written: ${lessons} of ${planned.size}`);
console.log(`questions: ${questions} (course needs at least 248, target 310)`);
if (unverified) console.log(`rule references still to check against the official text: ${unverified}`);
if (errors.length) {
  console.error(`\n${errors.length} problem(s):`);
  for (const e of errors) console.error(`  - ${e}`);
  process.exit(1);
}
console.log("content OK");
