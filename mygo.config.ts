import { defineConfig } from "mygo-cli";

export default defineConfig({
  name: "Sebastian",
  // e2e/run.sh builds with an identifier of its own: WebKit keeps the pages'
  // localStorage by it, whatever HOME is, so the tests never share the app's.
  identifier: process.env.SEBASTIAN_E2E ? "com.lzhgus.sebastian.e2e" : "com.lzhgus.sebastian",
  publisher: "lzhgus", // Settings > Apps on Windows
  // sebastian://auth ends a phone's sign-in to Google Drive (driveapi.go).
  urlSchemes: ["sebastian"],
  version: "0.1.1",
  // `mygo dev` runs devCommand and loads devUrl; `mygo build` runs
  // buildCommand and embeds frontendDist into the app.
  devUrl: "http://localhost:5173",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "dist",
  bindings: "src/mygo.ts",
  out: "build",
  // The app checks sebastian.lzhgus.com for a newer version (plugins/updater
  // in main.go); scripts/release.sh signs and uploads it there.
  updates: {
    publicKey: "WdkV3eacmJl5C9C+aXV8uLG+zcfRw+RdDI4H9lGeQzE=",
    url: "https://sebastian.lzhgus.com/download",
    deltas: 0, // ponytail: whole-app updates (~14 MB); deltas when they get big
  },
  macos: {
    minimumSystemVersion: "12.0",
    // Ad hoc unless scripts/release.sh sets them: a Developer ID, and the
    // notarytool keychain profile.
    signingIdentity: process.env.MACOS_SIGNING_IDENTITY ?? "-",
    notarize: process.env.NOTARY_PROFILE
      ? { keychainProfile: process.env.NOTARY_PROFILE }
      : undefined,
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
