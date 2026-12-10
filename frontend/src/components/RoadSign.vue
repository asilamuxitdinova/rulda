<script setup>
// Road signs drawn in SVG, following the shapes Uzbekistan uses
// (Vienna Convention family). viewBox is 100×100 for every sign.
defineProps({
  type: {
    type: String,
    required: true,
    validator: (v) =>
      ["main-road", "end-main-road", "give-way", "danger", "no-entry", "no-stopping", "stop"].includes(v),
  },
  size: { type: [Number, String], default: 64 },
});
</script>

<template>
  <svg :width="size" :height="size" viewBox="0 0 100 100" class="sign" aria-hidden="true">
    <!-- Main road: yellow diamond with a white border -->
    <g v-if="type === 'main-road' || type === 'end-main-road'">
      <rect x="18" y="18" width="64" height="64" rx="4" transform="rotate(45 50 50)" fill="#fff" stroke="#1b1b1b" stroke-width="2" />
      <rect x="28" y="28" width="44" height="44" rx="2" transform="rotate(45 50 50)" fill="#ffc93c" />
      <g v-if="type === 'end-main-road'" stroke="#1b1b1b" stroke-width="3.5">
        <line x1="30" y1="70" x2="70" y2="30" />
        <line x1="36" y1="76" x2="76" y2="36" />
        <line x1="24" y1="64" x2="64" y2="24" />
      </g>
    </g>

    <!-- Give way: inverted triangle, red border -->
    <polygon v-else-if="type === 'give-way'" points="8,14 92,14 50,90" fill="#fff" stroke="#e0322b" stroke-width="9" stroke-linejoin="round" />

    <!-- Warning: upright triangle, red border, exclamation mark -->
    <g v-else-if="type === 'danger'">
      <polygon points="50,10 92,86 8,86" fill="#fff" stroke="#e0322b" stroke-width="9" stroke-linejoin="round" />
      <rect x="46" y="38" width="8" height="26" rx="3" fill="#1b1b1b" />
      <circle cx="50" cy="73" r="5" fill="#1b1b1b" />
    </g>

    <!-- No entry: red disc with a white bar -->
    <g v-else-if="type === 'no-entry'">
      <circle cx="50" cy="50" r="44" fill="#e0322b" stroke="#fff" stroke-width="3" />
      <rect x="20" y="42" width="60" height="16" rx="2" fill="#fff" />
    </g>

    <!-- No stopping: blue disc, red ring, red cross -->
    <g v-else-if="type === 'no-stopping'">
      <circle cx="50" cy="50" r="40" fill="#2b6fd6" stroke="#e0322b" stroke-width="10" />
      <g stroke="#e0322b" stroke-width="9">
        <line x1="24" y1="24" x2="76" y2="76" />
        <line x1="76" y1="24" x2="24" y2="76" />
      </g>
    </g>

    <!-- Stop: red octagon -->
    <g v-else-if="type === 'stop'">
      <polygon points="31,6 69,6 94,31 94,69 69,94 31,94 6,69 6,31" fill="#e0322b" stroke="#fff" stroke-width="3" />
      <text x="50" y="60" text-anchor="middle" font-family="Arial, sans-serif" font-weight="900" font-size="25" fill="#fff">STOP</text>
    </g>
  </svg>
</template>

<style scoped>
.sign { display: block; overflow: visible; filter: drop-shadow(0 6px 10px rgba(13, 21, 48, .18)); }
</style>
