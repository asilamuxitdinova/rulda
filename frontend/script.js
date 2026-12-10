// "Who goes first?" intersection question
(() => {
  const scene = document.querySelector(".scene");
  const cars = scene.querySelectorAll(".car");
  const feedback = document.getElementById("feedback");
  const replay = document.getElementById("replay");

  const explanation =
    "The blue car is on the main road (yellow diamond sign), so it goes first. " +
    "“Car on the right” applies only at equal intersections.";

  function answer(choice) {
    if (scene.classList.contains("answered")) return;
    scene.classList.add("answered");

    const correct = choice === "blue";
    feedback.className = "feedback " + (correct ? "ok" : "bad");
    feedback.innerHTML =
      "<strong>" + (correct ? "Correct!" : "Not quite.") + "</strong>" + explanation;
    feedback.hidden = false;
    replay.hidden = false;

    // Watch the traffic move: blue first, then orange.
    scene.querySelector(".car-blue").classList.add("go");
    scene.querySelector(".car-orange").classList.add("go");
  }

  cars.forEach((car) => {
    car.addEventListener("click", () => answer(car.dataset.car));
    car.addEventListener("keydown", (e) => {
      if (e.key === "Enter" || e.key === " ") {
        e.preventDefault();
        answer(car.dataset.car);
      }
    });
  });

  replay.addEventListener("click", () => {
    // Jump the cars back to the start instead of driving them backwards.
    scene.classList.add("resetting");
    cars.forEach((car) => car.classList.remove("go"));
    void scene.getBoundingClientRect(); // apply the jump before transitions return
    scene.classList.remove("resetting", "answered");
    feedback.hidden = true;
    replay.hidden = true;
  });
})();

// Pilot sign-up form: sends the contact to the backend (POST /api/signups).
(() => {
  const form = document.getElementById("join-form");
  const input = document.getElementById("contact");
  const honeypot = document.getElementById("website");
  const button = form.querySelector("button");
  const msg = document.getElementById("form-msg");

  // Quick check before sending; the server validates again and has the final say.
  const looksValid = (v) =>
    /^@[A-Za-z][A-Za-z0-9_]{4,31}$/.test(v) || /^\+?[\d\s\-().]{9,20}$/.test(v);

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    const value = input.value.trim();

    if (!looksValid(value)) {
      msg.textContent = "Please enter a phone number or a @telegram username.";
      input.focus();
      return;
    }

    button.disabled = true;
    msg.textContent = "Sending…";
    try {
      const res = await fetch("/api/signups", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ contact: value, website: honeypot.value }),
      });
      if (res.ok) {
        msg.textContent = "Thanks! We'll be in touch soon.";
        form.reset();
      } else if (res.status === 429) {
        msg.textContent = "Too many tries. Please wait a minute and try again.";
      } else {
        const data = await res.json().catch(() => ({}));
        msg.textContent = data.error
          ? data.error.charAt(0).toUpperCase() + data.error.slice(1) + "."
          : "Something went wrong. Please try again.";
      }
    } catch {
      msg.textContent = "Couldn't reach the server. Check your connection and try again.";
    } finally {
      button.disabled = false;
    }
  });
})();
