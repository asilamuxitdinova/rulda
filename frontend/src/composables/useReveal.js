import { onBeforeUnmount, onMounted } from "vue";

// Adds .is-visible to every .reveal element inside the page once it scrolls
// into view, so sections fade up as you reach them. Call once, from App.
export function useReveal() {
  let observer;

  onMounted(() => {
    const els = document.querySelectorAll(".reveal");
    if (!("IntersectionObserver" in window)) {
      els.forEach((el) => el.classList.add("is-visible"));
      return;
    }
    observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            entry.target.classList.add("is-visible");
            observer.unobserve(entry.target);
          }
        }
      },
      { threshold: 0.15, rootMargin: "0px 0px -40px 0px" },
    );
    els.forEach((el) => observer.observe(el));
  });

  onBeforeUnmount(() => observer?.disconnect());
}

// Tracks how far down the page the reader is, from 0 to 1.
export function useScrollProgress(target) {
  const update = () => {
    const max = document.documentElement.scrollHeight - window.innerHeight;
    target.value = max > 0 ? Math.min(1, window.scrollY / max) : 0;
  };
  onMounted(() => {
    update();
    window.addEventListener("scroll", update, { passive: true });
    window.addEventListener("resize", update);
  });
  onBeforeUnmount(() => {
    window.removeEventListener("scroll", update);
    window.removeEventListener("resize", update);
  });
}
