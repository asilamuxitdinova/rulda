<script setup>
// value: "yes" | "no" | "some" sets the icon; text explains it.
const columns = ["Explains answers", "Structured lessons", "Tracks readiness", "Cost"];
const rows = [
  { name: "Free test apps, Telegram bots", cells: [["some", "Often missing or very short"], ["no", "No"], ["some", "Test scores only"], ["", "Free, often with ads"]] },
  { name: "YouTube, Google", cells: [["some", "One video at a time, hard to find"], ["no", "No"], ["no", "No"], ["", "Free, but slow"]] },
  { name: "Driving-school theory class", cells: [["yes", "Yes, by a teacher"], ["yes", "Fixed schedule"], ["no", "No"], ["", "Bundled in course fee"]] },
  { name: "Rulda", us: true, cells: [["yes", "Every option, instructor-checked"], ["yes", "Full beginner course"], ["yes", "Readiness score"], ["", "Free core + Pass Pack"]] },
];
const icon = { yes: "✓", no: "✕", some: "~" };
</script>

<template>
  <section id="compare" class="section compare">
    <div class="container">
      <p class="kicker reveal" style="color: #0f8f6b">Why Rulda</p>
      <h2 class="section-title reveal">Tests are everywhere. <mark>Courses aren't.</mark></h2>

      <div class="table-wrap reveal">
        <table>
          <thead>
            <tr>
              <th scope="col"><span class="visually-hidden">Option</span></th>
              <th v-for="c in columns" :key="c" scope="col">{{ c }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in rows" :key="r.name" :class="{ us: r.us }">
              <th scope="row">
                <span v-if="r.us" class="us-badge">★</span>{{ r.name }}
              </th>
              <td v-for="(c, i) in r.cells" :key="i">
                <span v-if="c[0]" class="ic" :class="c[0]" aria-hidden="true">{{ icon[c[0]] }}</span>
                {{ c[1] }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p class="note reveal">From our interviews with 6 learners in Tashkent. A small sample: directional, not statistically significant.</p>
    </div>
  </section>
</template>

<style scoped>
.compare { background: var(--white); border-block: 3px solid var(--ink); }
mark { background: none; color: inherit; box-shadow: inset 0 -.32em 0 var(--mint); }

.table-wrap { margin-top: 48px; overflow-x: auto; border-radius: var(--radius-lg); border: 3px solid var(--ink); box-shadow: 8px 8px 0 var(--ink); background: var(--white); }
table { width: 100%; border-collapse: collapse; min-width: 780px; }
th, td { padding: 18px 20px; text-align: left; vertical-align: middle; border-bottom: 2px solid var(--line); }
thead th { background: var(--night); color: var(--white); font-size: .78rem; letter-spacing: .1em; text-transform: uppercase; border-bottom: 0; }
tbody th { font-weight: 800; }
td { color: var(--ink-2); }
tr:last-child th, tr:last-child td { border-bottom: 0; }

tr.us { background: var(--sun); }
tr.us th, tr.us td { color: var(--ink); font-weight: 800; font-size: 1.02rem; }
.us-badge {
  display: inline-grid; place-items: center; width: 26px; height: 26px; margin-right: 10px;
  background: var(--ink); color: var(--sun); border-radius: 50%; font-size: .85rem;
}

.ic {
  display: inline-grid; place-items: center; width: 22px; height: 22px; margin-right: 8px;
  border-radius: 50%; font-size: .75rem; font-weight: 900; vertical-align: -4px;
}
.ic.yes { background: var(--mint); color: var(--white); }
.ic.no { background: var(--coral-soft); color: #c2362a; }
.ic.some { background: var(--sun-soft); color: #9a6b00; }
tr.us .ic.yes { background: var(--ink); color: var(--sun); }

.note { margin-top: 22px; font-size: .85rem; color: var(--ink-3); }
</style>
