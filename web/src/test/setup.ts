import "@testing-library/jest-dom/vitest";

import { cleanup, configure } from "@testing-library/react";
import { afterAll, afterEach, beforeAll } from "vitest";

import { forgetSession } from "@/api/client";

import { resetLab, resetQuizAttempts, server } from "./server";

// A whole route's first render (lazy chunks, MSW) can take over a second on a loaded machine
configure({ asyncUtilTimeout: 3000 });

// What jsdom lacks and the components use: media queries (the theme, the sidebar's mobile switch) at a desktop
// width, pointer capture and scrolling (Radix Select), ResizeObserver (resizable panels)
window.matchMedia = (query: string) =>
  ({
    matches: false,
    media: query,
    onchange: null,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
    dispatchEvent: () => false,
  }) as unknown as MediaQueryList;
Object.defineProperty(window, "innerWidth", { configurable: true, value: 1280 });
Element.prototype.hasPointerCapture = () => false;
Element.prototype.releasePointerCapture = () => undefined;
Element.prototype.scrollIntoView = () => undefined;
window.ResizeObserver = class {
  observe() {
    return undefined;
  }
  unobserve() {
    return undefined;
  }
  disconnect() {
    return undefined;
  }
};

// What React Flow needs to place handles and draw edges in jsdom (its documented test setup): the viewport's scale
// from DOMMatrixReadOnly, and element sizes from their inline style (jsdom lays everything out at 0×0)
class DOMMatrixReadOnlyStub {
  m22: number;
  constructor(transform?: string) {
    const scale = /scale\(([\d.]+)\)/.exec(transform ?? "")?.[1];
    this.m22 = scale === undefined ? 1 : Number(scale);
  }
}
Object.assign(window, { DOMMatrixReadOnly: DOMMatrixReadOnlyStub });
Object.defineProperties(HTMLElement.prototype, {
  offsetWidth: {
    configurable: true,
    get(this: HTMLElement) {
      return parseFloat(this.style.width) || 0;
    },
  },
  offsetHeight: {
    configurable: true,
    get(this: HTMLElement) {
      return parseFloat(this.style.height) || 0;
    },
  },
});

beforeAll(() => {
  server.listen({ onUnhandledFrame: "error" });
});
afterEach(() => {
  cleanup();
  server.resetHandlers();
  resetQuizAttempts();
  resetLab();
  forgetSession();
});
afterAll(() => {
  server.close();
});
