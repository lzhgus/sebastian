// Dates as the to-dos keep them: "2026-12-01", in local time.

export const date = (d: string) => new Date(d + "T00:00");
export const iso = (d: Date) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
export const after = (d: string, days: number) => iso(new Date(date(d).getFullYear(), date(d).getMonth(), date(d).getDate() + days));
export const day = (d: string) => date(d).toLocaleDateString(undefined, { month: "short", day: "numeric" });

const WEEKDAYS = ["sun", "mon", "tue", "wed", "thu", "fri", "sat"];
const ZH_WEEKDAYS = "日一二三四五六";
const MONTHS = ["jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"];

// When is what a to-do's when takes: a date, or "evening" for this evening,
// "anytime" or "someday".
export type When = string;

// parseWhen reads when as people type it: "tomorrow", "fri", "next week",
// "in 3 days", "2w", "dec 5", "12/5", "2026-12-05", "evening", "someday", and
// the same in Chinese: 明天, 后天, 周五, 下周, 3天后. It returns "" for what
// it can't read. Dates are never before today: "dec 5" in December is next year's.
export function parseWhen(text: string, today: string): When {
  const s = text.trim().toLowerCase().replace(/\s+/g, " ");
  if (!s) return "";
  const t = date(today);
  const ahead = (d: Date) => (iso(d) < today ? iso(new Date(d.getFullYear() + 1, d.getMonth(), d.getDate())) : iso(d));
  const words: Record<string, When> = {
    today: today, tod: today, 今天: today, 今日: today,
    tonight: "evening", evening: "evening", "this evening": "evening", 今晚: "evening",
    tomorrow: after(today, 1), tmr: after(today, 1), tom: after(today, 1), 明天: after(today, 1),
    后天: after(today, 2),
    anytime: "anytime", 随时: "anytime",
    someday: "someday", 某天: "someday", 以后: "someday",
  };
  if (words[s]) return words[s]!;
  if (/^\d{4}-\d{2}-\d{2}$/.test(s) && !isNaN(date(s).getTime())) return s;

  if (s === "next week" || s === "下周") return after(today, ((8 - t.getDay()) % 7) || 7); // its Monday
  if (s === "next month" || s === "下个月") return iso(new Date(t.getFullYear(), t.getMonth() + 1, 1));
  let m: RegExpExecArray | null;
  // A weekday: the next one, a week later with "next".
  if ((m = /^(next )?([a-z]{3})[a-z]*$/.exec(s)) && WEEKDAYS.includes(m[2]!)) {
    const n = (WEEKDAYS.indexOf(m[2]!) - t.getDay() + 7) % 7 || 7;
    return after(today, n + (m[1] ? 7 : 0));
  }
  if ((m = /^(下)?(?:周|星期|礼拜)([日天一二三四五六])$/.exec(s))) {
    const n = (ZH_WEEKDAYS.indexOf(m[2] === "天" ? "日" : m[2]!) - t.getDay() + 7) % 7 || 7;
    return after(today, n + (m[1] ? 7 : 0));
  }
  // A while from now: "in 3 days", "3d", "2 weeks", "3天后", "2周后".
  if ((m = /^(?:in )?(\d+) ?(d|day|days|w|wk|week|weeks|m|mo|month|months|天|周|个月)(?:后)?$/.exec(s))) {
    const n = Number(m[1]);
    const unit = m[2]![0];
    if (unit === "d" || unit === "天") return after(today, n);
    if (unit === "w" || unit === "周") return after(today, 7 * n);
    return iso(new Date(t.getFullYear(), t.getMonth() + n, t.getDate()));
  }
  // A day of a month: "dec 5", "5 dec", "december 5th", "12/5", "12月5日".
  const month = (name: string) => MONTHS.indexOf(name.slice(0, 3));
  if ((m = /^([a-z]+) (\d{1,2})(?:st|nd|rd|th)?$/.exec(s)) && month(m[1]!) >= 0) return ahead(new Date(t.getFullYear(), month(m[1]!), Number(m[2])));
  if ((m = /^(\d{1,2})(?:st|nd|rd|th)? ([a-z]+)$/.exec(s)) && month(m[2]!) >= 0) return ahead(new Date(t.getFullYear(), month(m[2]!), Number(m[1])));
  if ((m = /^(\d{1,2})[/.月](\d{1,2})[日号]?$/.exec(s)) && Number(m[1]) <= 12) return ahead(new Date(t.getFullYear(), Number(m[1]) - 1, Number(m[2])));
  // A day of this month or the next: "5th", "5号".
  if ((m = /^(\d{1,2})(?:st|nd|rd|th|号|日)$/.exec(s))) return ahead(new Date(t.getFullYear(), t.getMonth() + (Number(m[1]) < t.getDate() ? 1 : 0), Number(m[1])));
  return "";
}
