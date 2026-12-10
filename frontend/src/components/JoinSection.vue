<script setup>
import { ref } from "vue";
import BrandMark from "./BrandMark.vue";

// Sends the contact to the Go backend (POST /api/signups). In development
// Vite proxies /api to the backend; in production both share one origin.
const contact = ref("");
const website = ref(""); // honeypot: hidden from people, bots fill it in
const status = ref("idle"); // idle | sending | done | error
const message = ref("");

// Quick check before sending; the server validates again and has the final say.
const looksValid = (v) =>
  /^@[A-Za-z][A-Za-z0-9_]{4,31}$/.test(v) || /^\+?[\d\s\-().]{9,20}$/.test(v);

async function submit() {
  const value = contact.value.trim();
  if (!looksValid(value)) {
    status.value = "error";
    message.value = "Please enter a phone number or a @telegram username.";
    return;
  }

  status.value = "sending";
  message.value = "";
  try {
    const res = await fetch("/api/signups", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ contact: value, website: website.value }),
    });
    if (res.ok) {
      status.value = "done";
      contact.value = "";
      return;
    }
    status.value = "error";
    if (res.status === 429) {
      message.value = "Too many tries. Please wait a minute and try again.";
    } else {
      const data = await res.json().catch(() => ({}));
      message.value = data.error
        ? data.error.charAt(0).toUpperCase() + data.error.slice(1) + "."
        : "Something went wrong. Please try again.";
    }
  } catch {
    status.value = "error";
    message.value = "Couldn't reach the server. Check your connection and try again.";
  }
}
</script>

<template>
  <section id="join" class="section join">
    <div class="stripes" aria-hidden="true"></div>
    <div class="container inner">
      <div class="copy reveal">
        <p class="kicker">Pilot · 30 learners · Tashkent</p>
        <h2>Get your learner's licence to Rulda</h2>
        <p class="lead">
          We're starting with the topics learners get stuck on most: intersections, similar signs and
          overtaking. Leave a phone number or Telegram and we'll reach out when your spot opens.
        </p>
      </div>

      <!-- The form is styled as a learner's licence card. The reveal class sits
           on a wrapper: Vue rewrites the card's own classes when status changes,
           which would drop the is-visible class added on scroll. -->
      <div class="reveal">
        <div class="licence">
          <div class="licence-top">
            <BrandMark />
            <span class="lic-type">PILOT PASS · A/B</span>
          </div>

          <Transition name="flip" mode="out-in">
            <div v-if="status === 'done'" key="done" class="success" role="status">
              <span class="stamp">Approved</span>
              <p class="ok-title">You're on the list!</p>
              <p>We'll message you soon. Meanwhile, tell a friend who's preparing too.</p>
              <button class="btn btn-ghost btn-small" @click="status = 'idle'">Add another contact</button>
            </div>

            <form v-else key="form" class="form" novalidate @submit.prevent="submit">
              <div class="photo" aria-hidden="true">
                <svg viewBox="0 0 60 70"><circle cx="30" cy="24" r="13" fill="var(--night-3)" /><path d="M6 70c0-15 11-24 24-24s24 9 24 24Z" fill="var(--night-3)" /></svg>
              </div>
              <div class="fields">
                <label for="contact" class="field-label">Phone or Telegram</label>
                <input id="contact" v-model="contact" type="text" placeholder="+998 90 123 45 67 or @username"
                  autocomplete="tel" required :aria-invalid="status === 'error'" aria-describedby="form-msg" />
                <div class="hp" aria-hidden="true">
                  <label for="website">Website</label>
                  <input id="website" v-model="website" type="text" tabindex="-1" autocomplete="off" />
                </div>
                <button class="btn btn-sun" type="submit" :disabled="status === 'sending'">
                  {{ status === "sending" ? "Sending…" : "Join the pilot" }}
                </button>
                <p id="form-msg" class="msg" aria-live="polite">{{ message }}</p>
              </div>
            </form>
          </Transition>

          <div class="licence-bottom" aria-hidden="true">
            <span>{{ status === "done" ? "STATUS: ON THE LIST" : "STATUS: PENDING" }}</span>
            <span class="barcode"></span>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.join { background: var(--sun); overflow: hidden; border-top: 3px solid var(--ink); }
.stripes {
  position: absolute; inset: auto 0 0 0; height: 22px;
  background: repeating-linear-gradient(-45deg, var(--ink) 0 18px, var(--sun) 18px 36px);
  border-top: 3px solid var(--ink);
}
.inner { display: grid; grid-template-columns: 1fr 1.05fr; gap: 64px; align-items: center; }
h2 { font-size: clamp(2.1rem, 4.6vw, 3.6rem); font-weight: 800; margin-bottom: 18px; }
.lead { font-size: 1.08rem; max-width: 46ch; font-weight: 500; }

.licence {
  position: relative;
  background: linear-gradient(135deg, #ffffff 0%, #f3f7ff 55%, #e9f1ff 100%);
  border: 3px solid var(--ink); border-radius: 26px;
  box-shadow: 12px 12px 0 var(--ink);
  padding: 22px 24px 18px;
  transform: rotate(1.5deg);
  transition: transform .4s cubic-bezier(.3, 1.5, .5, 1);
}
.licence:hover, .licence:focus-within { transform: rotate(0deg); }
.licence::before {
  content: ""; position: absolute; inset: 0; border-radius: inherit; pointer-events: none;
  background: repeating-radial-gradient(circle at 80% 30%, rgba(77, 159, 255, .07) 0 2px, transparent 2px 10px);
}
.licence-top { display: flex; justify-content: space-between; align-items: center; padding-bottom: 14px; border-bottom: 2px dashed #c9d3ea; }
.lic-type { font-size: .72rem; font-weight: 800; letter-spacing: .14em; color: var(--sky); }

.form { display: grid; grid-template-columns: 96px 1fr; gap: 20px; padding: 20px 0 10px; }
.photo { border-radius: 14px; background: var(--sky-soft); border: 2.5px solid var(--ink); display: grid; place-items: end center; overflow: hidden; aspect-ratio: 4 / 5; }
.photo svg { width: 86%; }
.fields { display: grid; gap: 10px; align-content: start; }
.field-label { font-size: .72rem; font-weight: 800; letter-spacing: .12em; text-transform: uppercase; color: var(--ink-3); }
input {
  width: 100%; padding: 14px 16px; border-radius: 14px;
  border: 2.5px solid var(--ink); background: var(--white);
  font: inherit; font-weight: 700; font-size: 1.02rem;
}
input:focus { outline: 3px solid var(--sky); outline-offset: 2px; }
input[aria-invalid="true"] { border-color: #d2422f; }
.hp { position: absolute; left: -9999px; width: 1px; height: 1px; overflow: hidden; }
.msg { min-height: 1.4em; font-size: .9rem; font-weight: 700; color: #c2362a; }

.success { padding: 26px 0 16px; display: grid; gap: 10px; justify-items: start; position: relative; }
.stamp {
  position: absolute; right: 6px; top: 14px;
  padding: 6px 14px; border: 4px solid var(--mint); border-radius: 10px;
  color: var(--mint); font-family: var(--font-display); font-weight: 800; letter-spacing: .1em; text-transform: uppercase;
  transform: rotate(-12deg);
  animation: stamp .45s cubic-bezier(.3, 1.6, .5, 1) both;
}
@keyframes stamp { from { opacity: 0; transform: rotate(-12deg) scale(2.2); } }
.ok-title { font-family: var(--font-display); font-weight: 800; font-size: 1.7rem; }

.licence-bottom { display: flex; justify-content: space-between; align-items: center; padding-top: 12px; border-top: 2px dashed #c9d3ea; font-size: .75rem; font-weight: 800; letter-spacing: .12em; color: var(--ink-3); }
.barcode { width: 120px; height: 22px; background: repeating-linear-gradient(90deg, var(--ink) 0 2px, transparent 2px 4px, var(--ink) 4px 7px, transparent 7px 9px); opacity: .7; }

.flip-enter-active, .flip-leave-active { transition: opacity .25s ease, transform .25s ease; }
.flip-enter-from, .flip-leave-to { opacity: 0; transform: rotateX(30deg); }

@media (max-width: 900px) { .inner { grid-template-columns: 1fr; gap: 40px; } }
@media (max-width: 480px) { .form { grid-template-columns: 1fr; } .photo { display: none; } }
</style>
