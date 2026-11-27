import { expect, test } from "bun:test";
import { parseWhen } from "./dates";

test("parseWhen", () => {
  const today = "2026-11-27"; // a Friday
  const cases: [string, string][] = [
    ["today", today], ["Tomorrow", "2026-11-28"], ["明天", "2026-11-28"], ["后天", "2026-11-29"],
    ["tonight", "evening"], ["someday", "someday"], ["anytime", "anytime"],
    ["fri", "2026-12-04"], ["monday", "2026-11-30"], ["next mon", "2026-12-07"], ["周一", "2026-11-30"], ["下周三", "2026-12-09"],
    ["next week", "2026-11-30"], ["下周", "2026-11-30"], ["next month", "2026-12-01"],
    ["in 3 days", "2026-11-30"], ["2w", "2026-12-11"], ["1 month", "2026-12-27"], ["3天后", "2026-11-30"],
    ["dec 5", "2026-12-05"], ["5 December", "2026-12-05"], ["12/5", "2026-12-05"], ["12月5日", "2026-12-05"],
    ["nov 1", "2027-11-01"], ["1st", "2026-12-01"], ["28th", "2026-11-28"], ["2027-01-02", "2027-01-02"],
    ["blah", ""], ["", ""], ["13/5", ""],
  ];
  for (const [text, want] of cases) expect([text, parseWhen(text, today)]).toEqual([text, want]);
});
