import { defineConfig } from "mygo-cli";

export default defineConfig({
  name: "Sebastian",
  identifier: "com.lzhgus.sebastian",
  version: "0.1.0",
  // `mygo dev` runs devCommand and loads devUrl; `mygo build` runs
  // buildCommand and embeds frontendDist into the app.
  devUrl: "http://localhost:5173",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "dist",
  bindings: "src/mygo.ts",
  out: "build",
  macos: {
    // Usage descriptions of the calendar module (calendar/), which reads
    // events with EventKit; its swift/Entitlements.plist adds the
    // entitlement the hardened runtime needs.
    infoPlist: {
      NSCalendarsFullAccessUsageDescription:
        "Sebastian shows your calendar's events beside your to-dos in Today and Upcoming.",
      NSCalendarsUsageDescription:
        "Sebastian shows your calendar's events beside your to-dos in Today and Upcoming.",
    },
  },
});
