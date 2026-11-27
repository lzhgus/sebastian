// The themes are kero's (https://github.com/egoist/kero, theme.go): each is a
// wash of color down the window, a glow from its top right corner, and a hue
// that its cards, text and accent take. Used under kero's license:
//
// MIT License
//
// Copyright (c) 2026 EGOIST
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

export interface Theme {
  id: string;
  name: string;
  light: string[]; // the wash, from the top
  dark: string[];
  lightGlow: string;
  darkGlow: string;
  hue: number; // of the cards, the text and the accent, as oklch's
  tint: number; // how much of the hue the cards and text take
}

export const THEMES: Theme[] = [
  { id: "petal", name: "Petal", light: ["#ebe0f3", "#f3e7f1", "#f7eee4", "#f6efcf"], dark: ["#240f1d", "#26111a", "#271610"], lightGlow: "rgb(247 220 241 / 0.75)", darkGlow: "rgb(142 58 110 / 0.3)", hue: 350, tint: 1 },
  { id: "mist", name: "Mist", light: ["#e3e9f4", "#ebeff6", "#f1f2f3", "#f2f1ec"], dark: ["#0c1628", "#0d1827", "#111b23"], lightGlow: "rgb(210 225 248 / 0.75)", darkGlow: "rgb(46 91 166 / 0.3)", hue: 255, tint: 1 },
  { id: "meadow", name: "Meadow", light: ["#e2eee5", "#ebf2e7", "#f3f2e2", "#f5f0d6"], dark: ["#081c0d", "#101d0c", "#1b1c0b"], lightGlow: "rgb(214 240 222 / 0.75)", darkGlow: "rgb(6 113 50 / 0.3)", hue: 140, tint: 1 },
  { id: "dusk", name: "Dusk", light: ["#e4dbf3", "#efdeee", "#f6e3dc", "#f7e6cf"], dark: ["#190f2e", "#260f24", "#2d140b"], lightGlow: "rgb(246 206 222 / 0.8)", darkGlow: "rgb(125 65 138 / 0.3)", hue: 315, tint: 1 },
  { id: "tide", name: "Tide", light: ["#dbebef", "#e3eff1", "#ecf3f0", "#f2f2e8"], dark: ["#001b22", "#001e1f", "#0b1e1b"], lightGlow: "rgb(194 232 238 / 0.75)", darkGlow: "rgb(0 112 128 / 0.3)", hue: 205, tint: 1 },
  { id: "apricot", name: "Apricot", light: ["#f5e1d6", "#f8e7dc", "#f8eedf", "#f6f0da"], dark: ["#2a1207", "#291507", "#25190a"], lightGlow: "rgb(252 212 194 / 0.78)", darkGlow: "rgb(151 62 22 / 0.3)", hue: 50, tint: 1 },
  { id: "aurora", name: "Aurora", light: ["#dbefe8", "#e1ebf2", "#e8e4f4", "#f0e6f1"], dark: ["#001f13", "#06192b", "#1e122a"], lightGlow: "rgb(198 238 224 / 0.75)", darkGlow: "rgb(0 115 75 / 0.3)", hue: 170, tint: 1 },
  { id: "dune", name: "Dune", light: ["#ede4d8", "#f1e9de", "#f4eee4", "#f3efe8"], dark: ["#22190b", "#211a0e", "#201b12"], lightGlow: "rgb(242 222 194 / 0.7)", darkGlow: "rgb(135 79 0 / 0.3)", hue: 80, tint: 0.7 },
  { id: "paper", name: "Paper", light: ["#f6f6f7", "#f7f7f8", "#f8f8f8"], dark: ["#141416", "#151517", "#161618"], lightGlow: "rgb(255 255 255 / 0)", darkGlow: "rgb(90 120 200 / 0.1)", hue: 262, tint: 0 },
];

export type Appearance = "system" | "light" | "dark";

const system = matchMedia("(prefers-color-scheme: dark)");

export const appearance = () => (localStorage.getItem("appearance") ?? "system") as Appearance;
export const theme = () => THEMES.find((t) => t.id === localStorage.getItem("theme")) ?? THEMES.find((t) => t.id === "meadow")!;

// wash is a theme's background in one appearance. The window is translucent,
// so a little of what is behind it shows through the wash.
export function wash(t: Theme, dark: boolean, through = 0) {
  const stops = (dark ? t.dark : t.light).map((c) => `color-mix(in srgb, ${c} ${100 - through}%, transparent)`);
  return `linear-gradient(225deg in oklab, ${dark ? t.darkGlow : t.lightGlow}, transparent 50%), linear-gradient(180deg in oklab, ${stops.join(", ")})`;
}

export const isDark = () => appearance() === "dark" || (appearance() === "system" && system.matches);

// paint gives the page the chosen theme, in the chosen appearance.
export function paint() {
  const t = theme();
  const root = document.documentElement;
  root.dataset.scheme = isDark() ? "dark" : "light"; // which the colors' light-dark() follow, through style.css
  root.style.setProperty("--wash", wash(t, isDark(), 6));
  root.style.setProperty("--hue", String(t.hue));
  root.style.setProperty("--tint", String(t.tint));
}

export function choose(key: "appearance" | "theme", value: string) {
  localStorage.setItem(key, value);
  paint();
}

system.addEventListener("change", paint);
paint();
