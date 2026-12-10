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

// Pilot sign-up form (front end only: nothing is sent anywhere yet)
(() => {
  const form = document.getElementById("join-form");
  const input = document.getElementById("contact");
  const msg = document.getElementById("form-msg");

  form.addEventListener("submit", (e) => {
    e.preventDefault();
    const value = input.value.trim();
    const looksValid = /^@[\w]{4,}$/.test(value) || /^\+?[\d\s\-()]{9,}$/.test(value);

    if (!looksValid) {
      msg.textContent = "Please enter a phone number or a @telegram username.";
      input.focus();
      return;
    }

    // TODO: send `value` to a real backend (Google Form, Telegram bot, etc.)
    msg.textContent = "Thanks! We'll be in touch soon.";
    form.reset();
  });
})();
