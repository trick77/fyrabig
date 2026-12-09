import "@testing-library/jest-dom/vitest";
import { configure } from "@testing-library/react";
import { beforeEach } from "vitest";
import i18n from "../i18n";

// A hang guard, not an expectation: a busy machine must not turn a wait red.
configure({ asyncUtilTimeout: 30_000 });

// jsdom has no layout: scrolling is a no-op there, not an error.
window.scrollTo = () => {};
Element.prototype.scrollIntoView = function () {};

// German, the source catalog, whatever the machine's own language is.
beforeEach(async () => {
  localStorage.clear();
  await i18n.changeLanguage("de");
  history.replaceState(null, "", "/");
});
