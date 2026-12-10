<script setup>
// Top-down intersection. The blue car is on the main road (yellow diamond);
// the orange car faces a give-way sign. When `moving` turns on, the blue car
// drives through first and the orange car follows.
defineProps({
  moving: { type: Boolean, default: false },
  disabled: { type: Boolean, default: false },
  picked: { type: String, default: "" },
});
const emit = defineEmits(["pick"]);

function onKey(e, car) {
  if (e.key === "Enter" || e.key === " ") {
    e.preventDefault();
    emit("pick", car);
  }
}
</script>

<template>
  <svg viewBox="0 0 400 300" class="scene" :class="{ moving, disabled }" role="img"
    aria-label="An intersection. A blue car approaches from the left on the main road. An orange car approaches from below and faces a give-way sign.">
    <defs>
      <pattern id="grass" width="16" height="16" patternUnits="userSpaceOnUse">
        <rect width="16" height="16" fill="#bfe6b4" />
        <circle cx="4" cy="5" r="1.2" fill="#a5d898" />
        <circle cx="12" cy="12" r="1.2" fill="#a5d898" />
      </pattern>
    </defs>
    <rect width="400" height="300" fill="url(#grass)" />

    <!-- roads -->
    <rect x="0" y="105" width="400" height="90" fill="#2c3550" />
    <rect x="155" y="0" width="90" height="300" fill="#353f5d" />
    <rect x="155" y="105" width="90" height="90" fill="#2c3550" />
    <!-- kerbs -->
    <g fill="none" stroke="#e8e2d0" stroke-width="3">
      <path d="M0 105 H155 V0 M245 0 V105 H400 M400 195 H245 V300 M155 300 V195 H0" />
    </g>
    <!-- lane markings: main road is continuous through the junction -->
    <line x1="0" y1="150" x2="400" y2="150" stroke="#fff" stroke-width="3" stroke-dasharray="16 12" opacity=".9" />
    <line x1="200" y1="0" x2="200" y2="95" stroke="#fff" stroke-width="3" stroke-dasharray="16 12" opacity=".9" />
    <line x1="200" y1="205" x2="200" y2="300" stroke="#fff" stroke-width="3" stroke-dasharray="16 12" opacity=".9" />
    <!-- give-way line (shark teeth) on the side road -->
    <g fill="#fff">
      <polygon v-for="i in 4" :key="i" :points="`${200 + (i - 1) * 11},200 ${211 + (i - 1) * 11},200 ${205.5 + (i - 1) * 11},208`" />
    </g>

    <!-- signs -->
    <g transform="translate(128 222)">
      <rect x="-1.5" y="0" width="3" height="30" fill="#8a91a6" />
      <rect x="-14" y="-14" width="28" height="28" rx="2" transform="rotate(45)" fill="#fff" stroke="#1b1b1b" stroke-width="1" />
      <rect x="-9.5" y="-9.5" width="19" height="19" rx="1" transform="rotate(45)" fill="#ffc93c" />
    </g>
    <g transform="translate(270 226)">
      <rect x="-1.5" y="0" width="3" height="30" fill="#8a91a6" />
      <polygon points="-16,-14 16,-14 0,12" fill="#fff" stroke="#e0322b" stroke-width="4.5" stroke-linejoin="round" />
    </g>

    <!-- blue car: main road, heading east (right-hand traffic: lower lane) -->
    <g class="car car-blue" :class="{ chosen: picked === 'blue' }" :tabindex="disabled ? -1 : 0" role="button"
      aria-label="Blue car" @click="!disabled && emit('pick', 'blue')" @keydown="!disabled && onKey($event, 'blue')">
      <g transform="translate(36 156)">
        <rect class="halo" x="-6" y="-6" width="66" height="40" rx="12" />
        <rect width="54" height="28" rx="8" fill="#4d9fff" stroke="#0d1530" stroke-width="2" />
        <rect x="32" y="4" width="12" height="20" rx="3" fill="#0d1530" opacity=".7" />
        <rect x="8" y="5" width="8" height="18" rx="2" fill="#0d1530" opacity=".4" />
        <rect x="50" y="3" width="4" height="5" rx="1" fill="#fff6b0" />
        <rect x="50" y="20" width="4" height="5" rx="1" fill="#fff6b0" />
      </g>
    </g>

    <!-- orange car: side road, heading north -->
    <g class="car car-orange" :class="{ chosen: picked === 'orange' }" :tabindex="disabled ? -1 : 0" role="button"
      aria-label="Orange car" @click="!disabled && emit('pick', 'orange')" @keydown="!disabled && onKey($event, 'orange')">
      <g transform="translate(208 222)">
        <rect class="halo" x="-6" y="-6" width="40" height="66" rx="12" />
        <rect width="28" height="54" rx="8" fill="#ff8a3d" stroke="#0d1530" stroke-width="2" />
        <rect x="4" y="10" width="20" height="12" rx="3" fill="#0d1530" opacity=".7" />
        <rect x="5" y="38" width="18" height="8" rx="2" fill="#0d1530" opacity=".4" />
        <rect x="3" y="0" width="5" height="4" rx="1" fill="#fff6b0" />
        <rect x="20" y="0" width="5" height="4" rx="1" fill="#fff6b0" />
      </g>
    </g>
  </svg>
</template>

<style scoped>
.scene { display: block; width: 100%; height: auto; }
.car { cursor: pointer; outline: none; transition: transform 1.2s cubic-bezier(.5, 0, .3, 1); }
.halo { fill: none; stroke: #ffc93c; stroke-width: 4; opacity: 0; transition: opacity .2s ease; }
.car:hover .halo, .car:focus-visible .halo, .car.chosen .halo { opacity: 1; }
.disabled .car { cursor: default; }
.moving .car-blue { transform: translateX(400px); }
.moving .car-orange { transform: translateY(-330px); transition-delay: .9s; }
</style>
