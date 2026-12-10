// Course content lives in ../content (shared with `make validate`). Vite
// bundles the JSON at build time, so lessons work without the backend.
import modulesJson from "../../../content/modules.json";
import catalog from "../../../content/catalog.json";

const files = import.meta.glob("../../../content/lessons/*/*.json", { eager: true, import: "default" });

export const lessons = Object.fromEntries(Object.values(files).map((l) => [l.id, l]));

export const modules = [...modulesJson]
  .sort((a, b) => a.order - b.order)
  .map((m) => ({
    ...m,
    lessons: m.lessons.map((id) => ({ id, title: catalog[id], ready: Boolean(lessons[id]) })),
  }));

// Ready lessons in course order, for "next lesson" links.
export const readyOrder = modules.flatMap((m) => m.lessons.filter((l) => l.ready).map((l) => l.id));

export function moduleOf(lessonId) {
  return modules.find((m) => m.lessons.some((l) => l.id === lessonId));
}
