<script setup>
// Draws a lesson scene described in the lesson JSON:
//   { type: "light", state: "red" | "redyellow" | "yellow" | "green" | "flashgreen" | "flashyellow" | "off", arrow?: "on" | "off" }
//   { type: "crossroads", vehicles: [{ from, turn, you?, label?, kind? }], tram?: "ew" | "ns", pedestrians?: arm }
// Crossroads use right-hand traffic. Every vehicle is drawn as if it came
// from the south and the whole group is rotated onto its arm, so one set of
// turn paths serves all four directions.
import { computed, useId } from "vue";
import { lang, u } from "../../lessons/state.js";

const props = defineProps({ scene: { type: Object, required: true } });
// SVG ids must be unique on the page: several scenes can be mounted at once.
const uid = useId();
const id = (name) => `${name}-${uid}`;

const ARM_ANGLE = { south: 0, west: 90, north: 180, east: 270 };
const ARM_NAME = {
  uz: { south: "pastdan", north: "yuqoridan", east: "o'ngdan", west: "chapdan" },
  en: { south: "from the bottom", north: "from the top", east: "from the right", west: "from the left" },
};
const TURN_NAME = {
  uz: { straight: "to'g'riga", left: "chapga", right: "o'ngga" },
  en: { straight: "straight on", left: "turning left", right: "turning right" },
};
const COLORS = ["#4d9fff", "#ff8a3d", "#8b6cff"];

// Paths in the south-arm frame: the car sits at (0,0) facing up, the
// junction centre is at (-22,-95).
const PATHS = {
  straight: { d: "M0 -26 V -186", head: "translate(0 -192)" },
  left: { d: "M0 -26 V -62 Q0 -117 -55 -117 H -106", head: "translate(-112 -117) rotate(-90)" },
  right: { d: "M0 -26 V -42 Q0 -73 31 -73 H 62", head: "translate(68 -73) rotate(90)" },
};

const vehicles = computed(() => {
  let n = 0;
  return (props.scene.vehicles ?? []).map((v) => ({
    ...v,
    angle: ARM_ANGLE[v.from],
    color: v.you ? "#ffc93c" : v.kind === "tram" ? "#1fc99a" : COLORS[n++ % COLORS.length],
    path: PATHS[v.turn],
    long: v.kind === "tram",
  }));
});

const lamps = computed(() => {
  const s = props.scene.state;
  return {
    red: s === "red" || s === "redyellow",
    yellow: s === "yellow" || s === "redyellow" || s === "flashyellow",
    green: s === "green" || s === "flashgreen",
    blink: s === "flashgreen" || s === "flashyellow",
  };
});

const LIGHT_NAME = {
  uz: { red: "qizil", redyellow: "qizil va sariq", yellow: "sariq", green: "yashil", flashgreen: "miltillovchi yashil", flashyellow: "miltillovchi sariq", off: "o'chiq" },
  en: { red: "red", redyellow: "red and yellow", yellow: "yellow", green: "green", flashgreen: "flashing green", flashyellow: "flashing yellow", off: "off" },
};

const label = computed(() => {
  const L = lang.value;
  if (props.scene.type === "light") {
    const arrow = props.scene.arrow === "on" ? (L === "uz" ? ", yashil strelka yonib turibdi" : ", green arrow lit") : "";
    return (L === "uz" ? "Svetofor: " : "Traffic light: ") + LIGHT_NAME[L][props.scene.state] + arrow;
  }
  const parts = vehicles.value.map((v) => {
    const who = v.you ? u("you") : v.kind === "tram" ? u("tram") : v.label ?? (L === "uz" ? "mashina" : "car");
    return `${who} ${ARM_NAME[L][v.from]}, ${TURN_NAME[L][v.turn]}`;
  });
  const head = L === "uz" ? "Belgisiz chorraha. " : "Intersection without signs. ";
  const ped = props.scene.pedestrians ? (L === "uz" ? " Piyodalar o'tyapti." : " Pedestrians are crossing.") : "";
  return head + parts.join("; ") + "." + ped;
});
</script>

<template>
  <svg viewBox="0 0 300 300" class="scene" role="img" :aria-label="label">
    <!-- Traffic light -->
    <template v-if="scene.type === 'light'">
      <defs>
        <linearGradient :id="id('sky')" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stop-color="#cfe4ff" />
          <stop offset="1" stop-color="#fff1c7" />
        </linearGradient>
        <filter :id="id('glow')" x="-50%" y="-50%" width="200%" height="200%">
          <feGaussianBlur stdDeviation="6" />
        </filter>
      </defs>
      <rect width="300" height="300" :fill="`url(#${id('sky')})`" />
      <circle cx="245" cy="60" r="26" fill="#ffe08a" opacity=".7" />
      <rect x="143" y="250" width="14" height="50" fill="#5b6482" />
      <rect x="108" y="38" width="84" height="214" rx="22" fill="#0d1530" />
      <g v-for="(lamp, i) in ['red', 'yellow', 'green']" :key="lamp">
        <circle :cx="150" :cy="84 + i * 61" r="25" fill="#24304f" />
        <g v-if="lamps[lamp]" :class="{ blink: lamps.blink }">
          <circle :cx="150" :cy="84 + i * 61" r="24" :class="`lit-${lamp}`" :filter="`url(#${id('glow')})`" opacity=".85" />
          <circle :cx="150" :cy="84 + i * 61" r="21" :class="`lit-${lamp}`" />
          <circle :cx="143" :cy="77 + i * 61" r="6" fill="#fff" opacity=".45" />
        </g>
      </g>
      <g v-if="scene.arrow">
        <rect x="196" y="176" width="58" height="58" rx="14" fill="#0d1530" />
        <circle cx="225" cy="205" r="21" fill="#24304f" />
        <g v-if="scene.arrow === 'on'">
          <circle cx="225" cy="205" r="21" class="lit-green" :filter="`url(#${id('glow')})`" opacity=".7" />
          <circle cx="225" cy="205" r="20" fill="#0f2a22" />
          <path d="M212 205 H234 M226 196 L235 205 L226 214" stroke="#3dff9e" stroke-width="5" fill="none"
            stroke-linecap="round" stroke-linejoin="round" />
        </g>
        <path v-else d="M212 205 H234 M226 196 L235 205 L226 214" stroke="#3a4668" stroke-width="5" fill="none"
          stroke-linecap="round" stroke-linejoin="round" />
      </g>
    </template>

    <!-- Crossroads -->
    <template v-else>
      <defs>
        <pattern :id="id('grass')" width="16" height="16" patternUnits="userSpaceOnUse">
          <rect width="16" height="16" fill="#bfe6b4" />
          <circle cx="4" cy="5" r="1.2" fill="#a5d898" />
          <circle cx="12" cy="12" r="1.2" fill="#a5d898" />
        </pattern>
      </defs>
      <rect width="300" height="300" :fill="`url(#${id('grass')})`" />
      <rect x="0" y="105" width="300" height="90" fill="#2c3550" />
      <rect x="105" y="0" width="90" height="300" fill="#2c3550" />
      <path d="M0 105 H105 V0 M195 0 V105 H300 M300 195 H195 V300 M105 300 V195 H0" fill="none" stroke="#e8e2d0"
        stroke-width="3" />
      <g stroke="#fff" stroke-width="2.5" stroke-dasharray="12 10" opacity=".85">
        <line x1="0" y1="150" x2="98" y2="150" /><line x1="202" y1="150" x2="300" y2="150" />
        <line x1="150" y1="0" x2="150" y2="98" /><line x1="150" y1="202" x2="150" y2="300" />
      </g>

      <!-- tram tracks -->
      <g v-if="scene.tram" :transform="scene.tram === 'ns' ? 'rotate(90 150 150)' : ''" stroke="#9aa3bd" stroke-width="2">
        <line v-for="y in [122, 134, 166, 178]" :key="y" x1="0" :y1="y" x2="300" :y2="y" />
      </g>

      <!-- pedestrian crossing and walkers -->
      <g v-if="scene.pedestrians" :transform="`rotate(${ARM_ANGLE[scene.pedestrians]} 150 150)`">
        <rect v-for="i in 6" :key="i" :x="104 + i * 13" y="206" width="8" height="18" fill="#fff" opacity=".9" />
        <g class="walker">
          <circle cx="128" cy="211" r="5" fill="#ff6b5b" stroke="#0d1530" stroke-width="1.5" />
          <circle cx="128" cy="221" r="7" fill="#ff6b5b" stroke="#0d1530" stroke-width="1.5" />
        </g>
        <g class="walker late">
          <circle cx="160" cy="211" r="5" fill="#8b6cff" stroke="#0d1530" stroke-width="1.5" />
          <circle cx="160" cy="221" r="7" fill="#8b6cff" stroke="#0d1530" stroke-width="1.5" />
        </g>
      </g>

      <!-- vehicles: paths first, so no arrow is drawn over a car -->
      <g v-for="(v, i) in vehicles" :key="`p${i}`" :transform="`rotate(${v.angle} 150 150)`">
        <g transform="translate(172 245)">
          <path :d="v.path.d" class="route" :stroke="v.color" />
          <polygon :transform="v.path.head" points="-8,6 8,6 0,-8" :fill="v.color" stroke="#0d1530" stroke-width="1.5" />
        </g>
      </g>
      <g v-for="(v, i) in vehicles" :key="`v${i}`" :transform="`rotate(${v.angle} 150 150)`">
        <g :transform="v.long ? 'translate(172 262)' : 'translate(172 245)'">
          <template v-if="v.long">
            <rect x="-12" y="-34" width="24" height="68" rx="6" :fill="v.color" stroke="#0d1530" stroke-width="2" />
            <rect v-for="k in 4" :key="k" x="-8" :y="-30 + (k - 1) * 16" width="16" height="10" rx="2" fill="#0d1530"
              opacity=".55" />
          </template>
          <template v-else>
            <rect x="-11" y="-19" width="22" height="38" rx="7" :fill="v.color" stroke="#0d1530" stroke-width="2" />
            <rect x="-8" y="-12" width="16" height="9" rx="2" fill="#0d1530" opacity=".7" />
            <rect x="-7" y="7" width="14" height="6" rx="2" fill="#0d1530" opacity=".4" />
            <rect x="-9" y="-19" width="4" height="3" rx="1" fill="#fff6b0" />
            <rect x="5" y="-19" width="4" height="3" rx="1" fill="#fff6b0" />
          </template>
          <g :transform="`rotate(${-v.angle})`">
            <g v-if="v.you">
              <rect x="-17" y="-8" width="34" height="16" rx="8" fill="#0d1530" />
              <text y="4" class="tag" fill="#ffc93c">{{ u("you") }}</text>
            </g>
            <g v-else-if="v.label">
              <circle r="10" fill="#fff" stroke="#0d1530" stroke-width="2" />
              <text y="4.5" class="tag" fill="#0d1530">{{ v.label }}</text>
            </g>
          </g>
        </g>
      </g>
    </template>
  </svg>
</template>

<style scoped>
.scene { display: block; width: 100%; height: auto; }
.lit-red { fill: #ff4b3e; }
.lit-yellow { fill: #ffc93c; }
.lit-green { fill: #22e08f; }
.blink { animation: blink 1s steps(1, end) infinite; }
@keyframes blink { 50% { opacity: 0; } }

.route {
  fill: none; stroke-width: 6; stroke-linecap: round; stroke-linejoin: round;
  stroke-dasharray: 10 8; opacity: .95;
  animation: flow 1.2s linear infinite;
}
@keyframes flow { to { stroke-dashoffset: -18; } }
.tag { font: 800 10px var(--font-body); text-anchor: middle; letter-spacing: .04em; }
.walker { animation: walk 3.2s ease-in-out infinite alternate; }
.walker.late { animation-delay: -1.6s; }
@keyframes walk { from { transform: translateX(-6px); } to { transform: translateX(10px); } }

@media (prefers-reduced-motion: reduce) {
  .blink, .route, .walker { animation: none; }
}
</style>
