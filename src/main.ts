// Everything imported from ./mygo is generated from the Go code by
// `mygo generate`.
import { Butler, events, type Event as CalendarEvent, type Listing, type Settings, type Todo } from "./mygo";
import { THEMES, appearance, choose, isDark, theme, wash } from "./themes";
import { after, date, day, iso, parseWhen } from "./dates";
import { markdown } from "./markdown";

const $ = <T extends HTMLElement = HTMLElement>(selector: string) => document.querySelector<T>(selector)!;

// The keys are written as a Mac's, ⌘⇧T; elsewhere they are spelled out, as
// Ctrl+Shift+T, the page's own (kbd and titles) once at the start.
const mac = navigator.userAgent.includes("Mac");
const phone = /Android|iPhone|iPad/.test(navigator.userAgent); // no git, no keys to show
const MODS: Record<string, string> = { "⌘": "Ctrl+", "⌃": "Ctrl+", "⌥": "Alt+", "⇧": "Shift+", "⌫": "Backspace", "↵": "Enter" };
const keyLabel = (s: string) => (mac ? s : s.replace(/[⌘⌃⌥⇧⌫↵]/g, (c) => MODS[c]!));
if (!mac) {
  for (const k of document.querySelectorAll("kbd")) k.textContent = keyLabel(k.textContent ?? "");
  for (const t of document.querySelectorAll<HTMLElement>("[title]")) t.title = keyLabel(t.title);
}

// el makes an element with the properties given. The properties are loosely
// typed: checking them against each tag's own is more than the compiler can
// hold for the lists of children built here.
function el<K extends keyof HTMLElementTagNameMap>(tag: K, props: Record<string, unknown> = {}, ...children: (Node | string)[]): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);
  Object.assign(node, props);
  node.append(...children);
  return node;
}

const ICONS: Record<string, string> = {
  inbox: '<path class="tone" d="M4 13.5 6.3 6h11.4L20 13.5h-4.6a3.4 3.4 0 0 1-6.8 0z"/><path d="M4 13.5 6.3 6h11.4L20 13.5V18a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1z"/><path d="M4 13.5h4.6a3.4 3.4 0 0 0 6.8 0H20"/>',
  today: '<path d="m12 3.6 2.6 5.3 5.8.8-4.2 4.1 1 5.8-5.2-2.7-5.2 2.7 1-5.8-4.2-4.1 5.8-.8z"/>',
  upcoming: '<path class="tone" d="M4 8a2.5 2.5 0 0 1 2.5-2.5h11A2.5 2.5 0 0 1 20 8v2H4z"/><rect x="4" y="5.5" width="16" height="14" rx="2.5"/><path d="M4 10h16M8.5 3.5v3M15.5 3.5v3"/>',
  anytime: '<path class="tone" d="m12 4 8 4-8 4-8-4z"/><path d="m12 4 8 4-8 4-8-4z"/><path d="m4 12 8 4 8-4M4 16l8 4 8-4"/>',
  someday: '<rect class="tone" x="3.5" y="5" width="17" height="4.5" rx="1"/><rect x="3.5" y="5" width="17" height="4.5" rx="1"/><path d="M5 9.5V18a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1V9.5M10 13h4"/>',
  logbook: '<rect class="tone" x="5" y="3.5" width="14" height="17" rx="2.5"/><rect x="5" y="3.5" width="14" height="17" rx="2.5"/><path d="m9 12.2 2.2 2.2 4-4.4"/>',
  project: '<circle cx="12" cy="12" r="7.5"/>',
  todo: '<rect x="5" y="5" width="14" height="14" rx="3.5"/>',
  // A service bell: what one rings for a butler.
  bell: '<path d="M4 18.5h16M6 18.5a6 6 0 0 1 12 0M12 12.5V10M10.3 9.5h3.4"/>',
  settings: '<path d="M4 8h9M17 8h3M4 16h3M11 16h9"/><circle cx="15" cy="8" r="2"/><circle cx="9" cy="16" r="2"/>',
  note: '<path d="M7 3.5h7l4 4V19a1.5 1.5 0 0 1-1.5 1.5h-9A1.500 1.500 0 0 1 6 19V5a1.500 1.500 0 0 1 1-1.5zM14 3.500V8h4"/>',
  checklist: '<path d="M10.5 7h9M10.5 12h9M10.5 17h9"/><circle cx="5.500" cy="7" r="1.300"/><circle cx="5.500" cy="12" r="1.300"/><circle cx="5.500" cy="17" r="1.300"/>',
  flag: '<path d="M6 20.500V4.500M6 5h11l-2.500 4L17 13H6"/>',
  tag: '<path d="M4 5.500A1.500 1.500 0 0 1 5.500 4h5.900a1.500 1.500 0 0 1 1.060.440l7.100 7.100a1.500 1.500 0 0 1 0 2.120l-5.900 5.900a1.500 1.500 0 0 1-2.120 0l-7.100-7.100A1.500 1.500 0 0 1 4 11.400z"/><circle cx="8.300" cy="8.300" r="1.100"/>',
  moon: '<path d="M19.500 14.200A8 8 0 0 1 9.800 4.500a8 8 0 1 0 9.700 9.700z"/>',
  more: '<circle cx="6" cy="12" r="1.200"/><circle cx="12" cy="12" r="1.200"/><circle cx="18" cy="12" r="1.200"/>',
  close: '<path d="m6.5 6.5 11 11M17.5 6.5l-11 11"/>',
  area: '<path class="tone" d="M4 7.5 12 4l8 3.5L12 11z"/><path d="M4 7.5 12 4l8 3.5v9L12 20l-8-3.5z"/><path d="M4 7.5 12 11l8-3.5M12 11v9"/>',
  trash: '<path class="tone" d="M6.5 7l1 12.5h9l1-12.5z"/><path d="M5 7h14M10 7V4.5h4V7M6.5 7l1 12.5h9l1-12.5"/>',
  repeat: '<path d="M5 11V9.5A2.5 2.5 0 0 1 7.5 7H18l-3-3M19 13v1.5a2.5 2.5 0 0 1-2.5 2.5H6l3 3"/>',
  alarm: '<circle cx="12" cy="13" r="6.5"/><path d="M12 9.5V13l2.2 1.6M5 5.5l2.5-2M19 5.5l-2.5-2"/>',
  plus: '<path d="M12 5v14M5 12h14"/>',
  move: '<path d="M5 12h13M13 6.5l5.5 5.5-5.5 5.5"/>',
  find: '<circle cx="10.5" cy="10.5" r="6"/><path d="m15 15 4.5 4.5"/>',
  event: '<rect x="4" y="5.5" width="16" height="14" rx="2.5"/><path d="M4 10h16"/>',
  send: '<path d="M12 19V5.5M6.5 11 12 5.5l5.500 5.500"/>',
};

// Tips: what a button does, shown a moment after the pointer rests on it, as
// its name, its key, and a line more. Buttons say theirs in data-tip,
// data-key and data-more.
let tipTimer = 0;
const tipBox = el("div", { className: "tip", role: "tooltip", hidden: true });
document.body.append(tipBox);
function hideTip() {
  clearTimeout(tipTimer);
  tipBox.hidden = true;
}
document.addEventListener("pointerover", (e) => {
  const at = (e.target as Element).closest<HTMLElement>("[data-tip]");
  if (!at || at.contains(e.relatedTarget as Node)) return;
  hideTip();
  tipTimer = setTimeout(() => {
    if (!at.isConnected || (at as HTMLButtonElement).disabled) return;
    tipBox.replaceChildren(el("b", {}, at.dataset.tip!, at.dataset.key ? el("kbd", {}, at.dataset.key) : ""), at.dataset.more ? el("span", {}, at.dataset.more) : "");
    tipBox.hidden = false;
    const r = at.getBoundingClientRect();
    const above = r.top - tipBox.offsetHeight - 8 > 4;
    tipBox.style.left = Math.max(8, Math.min(r.left + r.width / 2 - tipBox.offsetWidth / 2, innerWidth - tipBox.offsetWidth - 8)) + "px";
    tipBox.style.top = (above ? r.top - tipBox.offsetHeight - 8 : r.bottom + 8) + "px";
  }, 550);
});
document.addEventListener("pointerout", (e) => {
  const at = (e.target as Element).closest("[data-tip]");
  if (at && !at.contains(e.relatedTarget as Node)) hideTip();
});
for (const type of ["pointerdown", "keydown", "scroll"]) addEventListener(type, hideTip, true);

// tip gives a button its tip, and the name a screen reader says.
function tip<T extends HTMLElement>(node: T, name: string, key = "", more = "") {
  Object.assign(node.dataset, { tip: name, key: keyLabel(key), more: keyLabel(more) });
  node.setAttribute("aria-label", name);
  node.removeAttribute("title");
  return node;
}

function icon(name: string) {
  const span = el("span");
  span.innerHTML = `<svg viewBox="0 0 24 24" aria-hidden="true">${ICONS[name]}</svg>`; // the constants above
  return span.firstElementChild!;
}

const LISTS: [string, string, string][] = [
  ["inbox", "Inbox", "Nothing to sort out. What comes to mind lands here first."],
  ["today", "Today", "Nothing for today. Give a to-do today's date and it shows here."],
  ["upcoming", "Upcoming", "Nothing has a date ahead."],
  ["anytime", "Anytime", "Nothing is ready to be done."],
  ["someday", "Someday", "Nothing is put off."],
  ["logbook", "Logbook", "Nothing is done yet."],
  ["trash", "Trash", "The trash is empty."],
];
// Quick Entry is a window of its own, with the new to-do alone in it.
const quick = location.search === "?quick";

// What is shown: the list, the to-do the keys act on and the others picked
// with it, the one open for editing, and what Go last sent.
let list = quick ? "inbox" : (localStorage.getItem("list") ?? "inbox");
let selected = "";
let anchor = ""; // where ⇧ picks from
const picks = new Set<string>(); // with ⌘ or ⇧, the to-dos picked; else the selected one alone
const isPicked = (id: string) => (picks.size ? picks.has(id) : id === selected);
let open = "";
let draft = false; // a new to-do being typed, which is saved once it has a title
let tag = ""; // only the to-dos with this tag
let data: Listing | undefined;
let events_: CalendarEvent[] = []; // the calendar's, for Today and Upcoming
let stale = false;
const expanded = new Set<string>(); // the groups shown in full
const pending = new Map<string, number>(); // to-dos checked a moment ago, still in place to be unchecked

const message = (err: unknown) => (err instanceof Error ? err.message : String(err));

function fail(err: unknown) {
  $("#error").textContent = message(err);
  $("#error").hidden = false;
}

// run does what a control asks, shows why when it can't, and draws what changed.
async function run(action: Promise<unknown>) {
  try {
    await action;
    $("#error").hidden = true;
  } catch (err) {
    fail(err);
  }
  await refresh();
}

// refresh reads the list again, as it also changes outside the app. While a
// to-do is open it waits, unless told not to: the editor isn't to be redrawn
// under the cursor, and it shows its own changes.
async function refresh(now = false) {
  if ((open || draft) && !now) {
    stale = true;
    return;
  }
  stale = false;
  try {
    data = await Butler.list(list);
    if ((list.startsWith("project:") && !data.projects.some((p) => "project:" + p.id === list)) || (list.startsWith("area:") && !data.areas.some((a) => "area:" + a.id === list))) {
      // The project was completed or deleted, or the area deleted.
      select("inbox");
      return;
    }
    events_ = [];
    if ((list === "today" || list === "upcoming") && localStorage.getItem("calendar")) {
      events_ = await Butler.events(data.today, after(data.today, 30)).catch((err) => (fail(err), []));
    }
  } catch (err) {
    fail(err);
    return;
  }
  draw();
}

// select shows a list, with one of its to-dos open when asked.
async function select(name: string, todo = "") {
  await closeEditor(false);
  list = name;
  selected = anchor = open = todo;
  picks.clear();
  tag = "";
  localStorage.setItem("list", name);
  refresh(true);
}

const dated = (t: Todo) => /^\d/.test(t.when);

// A to-do's notes hold its checklist, as "- [ ] step" lines at their end.
interface Step {
  done: boolean;
  text: string;
}
function steps(notes: string): [string, Step[]] {
  const list: Step[] = [];
  const text = notes
    .split("\n")
    .filter((line) => {
      const m = /^\s*[-*] \[( |x|X)\] ?(.*)$/.exec(line);
      if (m) list.push({ done: m[1] !== " ", text: m[2]! });
      return !m;
    })
    .join("\n")
    .trim();
  return [text, list];
}
const withSteps = (text: string, list: Step[]) => [text.trim(), list.filter((s) => s.text.trim()).map((s) => `- [${s.done ? "x" : " "}] ${s.text.trim()}`).join("\n")].filter(Boolean).join("\n\n");

// How a project is getting on: a ring that fills as its to-dos are done.
function ring(done: number, total: number) {
  const part = total ? done / total : 0;
  const [x, y] = [12 + 5.5 * Math.sin(2 * Math.PI * part), 12 - 5.5 * Math.cos(2 * Math.PI * part)];
  const pie = part >= 1 ? '<circle cx="12" cy="12" r="5.5" fill="currentColor" stroke="none"/>' : part > 0 ? `<path d="M12 12V6.5A5.5 5.5 0 ${part > 0.5 ? 1 : 0} 1 ${x} ${y}Z" fill="currentColor" stroke="none"/>` : "";
  const span = el("span");
  span.innerHTML = `<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="8.5"/>${pie}</svg>`;
  return span.firstElementChild!;
}

// group is a heading among the to-dos. What is dropped on it takes set.
function group(cls: string, set: Partial<Todo> | undefined, ...children: (Node | string)[]) {
  const h = el("h3", { className: "group " + cls }, ...children);
  if (set) {
    h.addEventListener("dragover", (e) => dragging.length && (e.preventDefault(), h.classList.add("drop")));
    h.addEventListener("dragleave", () => h.classList.remove("drop"));
    h.addEventListener("drop", (e) => {
      e.preventDefault();
      h.classList.remove("drop");
      run(Butler.save(dragging.map((t) => ({ ...t, ...set }))));
    });
  }
  return h;
}

// What is being dragged: to-dos, or a project of the sidebar.
let dragging: Todo[] = [];
function draggable(node: HTMLElement, what: () => Todo[]) {
  node.draggable = true;
  node.addEventListener("dragstart", (e) => {
    dragging = what();
    e.dataTransfer?.setData("text/plain", dragging.map((t) => t.title).join("\n"));
    if (e.dataTransfer) e.dataTransfer.effectAllowed = "move";
    document.body.classList.add("dragging");
  });
  node.addEventListener("dragend", () => {
    dragging = [];
    document.body.classList.remove("dragging");
    for (const n of document.querySelectorAll(".drop, .drop-before, .drop-after")) n.classList.remove("drop", "drop-before", "drop-after");
  });
}

// moveTo puts items where a list of the sidebar keeps them.
function moveTo(target: string, items: Todo[]) {
  const today = data!.today;
  const [kind, id = ""] = target.split(":") as [string, string?];
  const ids = items.map((t) => t.id);
  if (!items.length || items.some((t) => t.id === id)) return;
  if (target === "logbook") return run(Butler.setStatus(items[0]!.kind, ids, "done"));
  if (target === "trash") return run(Butler.remove(items[0]!.kind, ids));
  const moved = items.map((t): Todo | undefined => {
    if (t.kind !== "todo") return kind === "area" ? { ...t, area: id } : undefined; // a project goes into an area, and no list
    const started = t.when === "inbox" ? "anytime" : t.when;
    switch (kind) {
      case "inbox":
        return { ...t, when: "inbox", evening: false, project: "", area: "", heading: "" };
      case "today":
        return { ...t, when: today, evening: false };
      case "anytime":
      case "someday":
        return { ...t, when: kind, evening: false, reminder: "" };
      case "project":
        return { ...t, project: id, area: "", heading: "", when: started };
      case "area":
        return { ...t, area: id, project: "", heading: "", when: started };
    }
    return undefined;
  });
  const save = moved.filter((t) => t !== undefined);
  if (save.length) run(Butler.save(save));
}

// A list of the sidebar, and a place to drop to-dos on.
function entry(target: string, kind: string, label: string, count = 0, mark: Element = icon(kind)) {
  const button = el("button", { onclick: () => select(target) }, mark, el("span", { className: "label" }, label), el("span", { className: "count" }, count ? String(count) : ""));
  button.setAttribute("aria-current", String(target === list));
  if (target !== "upcoming") {
    button.addEventListener("dragover", (e) => dragging.length && (e.preventDefault(), button.classList.add("drop")));
    button.addEventListener("dragleave", () => button.classList.remove("drop"));
    button.addEventListener("drop", (e) => {
      e.preventDefault();
      button.classList.remove("drop");
      moveTo(target, dragging);
    });
  }
  return el("li", { className: kind }, button);
}

// The calendar's events from the day from to the day to, in a box of their
// own above the to-dos: by time on a day, by date over more of them, and at
// most a few, with how many more there are.
function eventRows(from: string, to = from) {
  const these = events_.filter((e) => e.start.slice(0, 10) <= to && e.end.slice(0, 10) >= from);
  if (!these.length) return [];
  const most = from === to ? these.length : 8;
  const lines = these.slice(0, most).map((e) => {
    const dot = el("i");
    dot.style.background = e.color || "var(--accent)";
    const at = from !== to ? e.start.slice(8, 10) : !e.allDay && e.start.slice(0, 10) === from ? e.start.slice(11) : "";
    const line = el("div", { className: "event", title: e.calendar }, dot, el("span", { className: "at" }, at), el("span", {}, e.title));
    line.style.setProperty("--color", e.color || "var(--accent)");
    return line;
  });
  if (these.length > most) lines.push(el("div", { className: "event more" }, `${these.length - most} more`));
  return [el("div", { className: "events" }, ...lines)];
}

function draw() {
  if (!data) return;
  const { projects, areas, counts, today } = data;
  const project = projects.find((p) => "project:" + p.id === list);
  const area = areas.find((a) => "area:" + a.id === list);
  const holder = project ?? area; // the project or area shown, which has a name and notes of its own
  const [id, name, nothing] = LISTS.find(([id]) => id === list) ?? (area ? ["area", area.title, "No to-dos in this area outside its projects."] : ["project", project?.title ?? "", "No to-dos in this project yet."]);

  // The lists, the projects in no area, and then each area with its projects.
  $("#lists").replaceChildren(...LISTS.map(([id, label]) => entry(id, id, label, counts[id])));
  const projectEntry = (p: Todo) => {
    const li = entry("project:" + p.id, "project", p.title, 0, ring(p.done, p.total));
    draggable(li.firstElementChild as HTMLElement, () => [p]);
    return li;
  };
  $("#projects").replaceChildren(
    ...projects.filter((p) => !areas.some((a) => a.id === p.area)).map(projectEntry),
    ...areas.flatMap((a) => [entry("area:" + a.id, "area", a.title), ...projects.filter((p) => p.area === a.id).map(projectEntry)]),
  );

  $("#title-icon").className = id;
  $("#title-icon").replaceChildren(project ? ring(project.done, project.total) : icon(id));
  // A project's and an area's name is changed where it is shown.
  const title = $<HTMLInputElement>("#title");
  title.readOnly = !holder;
  if (document.activeElement !== title) title.value = name;
  title.onchange = () => {
    if (holder && title.value.trim()) run(Butler.save([{ ...holder, title: title.value.trim() }]));
  };
  document.title = name + " – Sebastian";
  $("#list-more").hidden = !holder;
  $("#problems").hidden = !data.problems;
  $("#problems").textContent = "These files couldn't be read, so their to-dos aren't shown:\n" + data.problems;
  // The bar under the list: for the list, or for the to-do open.
  $("#bar").classList.toggle("editing", !!(open || draft));
  for (const id of ["bar-when", "bar-move"]) $<HTMLButtonElement>("#" + id).disabled = !open && !draft && !selected && !picks.size;

  // A project's and an area's notes are under its name.
  const notes = $<HTMLTextAreaElement>("#project-notes");
  notes.hidden = !holder;
  $("#project-notes-view").hidden = true;
  if (holder && document.activeElement !== notes) {
    notes.value = holder.notes;
    notes.onchange = () => run(Butler.save([{ ...holder, notes: notes.value }]));
    rendered(notes, $("#project-notes-view"));
  }

  // The tags of what is listed: a press on one keeps only its to-dos.
  const tags = [...new Set(data.items.filter((t) => t.status === "open").flatMap((t) => t.tags))].sort();
  if (!tags.includes(tag)) tag = "";
  $("#filters").hidden = tags.length === 0 || list === "trash";
  $("#filters").replaceChildren(
    ...["", ...tags].map((t) => {
      const chip = el("button", { onclick: () => ((tag = t), draw()) }, t || "All");
      chip.setAttribute("aria-pressed", String(t === tag));
      return chip;
    }),
  );
  const items = data.items.filter((t) => !tag || t.tags.includes(tag));
  $("#sort-inbox").hidden = quick || list !== "inbox" || items.length === 0;
  $("#empty-trash").hidden = list !== "trash" || items.length === 0;

  const one = (todo: Todo) => (todo.id === open ? editor(todo) : list === "trash" ? trashRow(todo) : row(todo, projects, areas, today));
  const more = (key: string, hidden: Todo[], show: string, hide: string) => {
    if (!hidden.length) return [];
    const button = el("button", { className: "more quiet", onclick: () => (expanded.has(key) ? expanded.delete(key) : expanded.add(key), draw()) }, expanded.has(key) ? hide : show);
    return expanded.has(key) ? [...hidden.map(one), button] : [button];
  };
  const loose = (t: Todo) => !projects.some((p) => p.id === t.project) && !areas.some((a) => a.id === t.area);
  const rows: Node[] = [];
  if (quick) {
    // Quick Entry has the new to-do alone.
  } else if (list === "today") {
    // The day's events first, and what is set aside for the evening after the day's.
    const evening = items.filter((t) => t.evening);
    rows.push(...eventRows(today), ...items.filter((t) => !t.evening).map(one));
    if (evening.length) rows.push(group("evening", { when: today, evening: true }, icon("moon"), "This Evening"), ...evening.map(one));
  } else if (list === "upcoming") {
    // A heading a day for the week ahead, then the rest of its month, then a
    // heading a month, as far as there is anything.
    const week = Array.from({ length: 7 }, (_, n) => after(today, n + 1));
    for (const d of week) {
      const what = d === week[0] ? "Tomorrow" : date(d).toLocaleDateString(undefined, { weekday: "long" });
      rows.push(group("day", { when: d, evening: false }, el("b", {}, String(date(d).getDate())), what), ...eventRows(d), ...items.filter((t) => t.when === d).map(one));
    }
    const last = [...items.map((t) => t.when), ...events_.map((e) => e.start.slice(0, 10))].sort().at(-1) ?? "";
    for (let from = after(week[6]!, 1); from <= last; ) {
      const start = date(from);
      const end = iso(new Date(start.getFullYear(), start.getMonth() + 1, 0)); // the month's last day
      const month = start.toLocaleDateString(undefined, start.getFullYear() === date(today).getFullYear() ? { month: "long" } : { month: "long", year: "numeric" });
      const theirs = items.filter((t) => t.when >= from && t.when <= end);
      const evs = eventRows(from, end);
      if (theirs.length || evs.length) rows.push(group("month", { when: from, evening: false }, start.getDate() === 1 ? month : `${month} ${start.getDate()}–${date(end).getDate()}`), ...evs, ...theirs.map(one));
      from = after(end, 1);
    }
  } else if (list === "anytime") {
    // What belongs nowhere, then each area's, then each project's first few under its name.
    rows.push(...items.filter(loose).map(one));
    for (const a of areas) {
      const theirs = items.filter((t) => t.area === a.id && !projects.some((p) => p.id === t.project));
      if (theirs.length) rows.push(group("project", { area: a.id, project: "", heading: "" }, el("button", { className: "quiet", onclick: () => select("area:" + a.id) }, icon("area"), a.title)), ...theirs.map(one));
    }
    for (const p of projects) {
      const theirs = items.filter((t) => t.project === p.id);
      if (!theirs.length) continue;
      const title = el("button", { className: "quiet", onclick: () => select("project:" + p.id) }, ring(p.done, p.total), p.title);
      rows.push(group("project", { project: p.id, area: "", heading: "" }, title), ...theirs.slice(0, 3).map(one), ...more(p.id, theirs.slice(3), `Show ${theirs.length - 3} more`, "Show fewer"));
    }
  } else if (list === "logbook") {
    // Under the day it was done, for the last two, and then under its month.
    let last = "";
    for (const todo of items) {
      const when = todo.completed === today ? "Today" : todo.completed === after(today, -1) ? "Yesterday" : date(todo.completed).toLocaleDateString(undefined, { month: "long", year: "numeric" });
      if (when !== last) rows.push(group("", undefined, (last = when)));
      rows.push(one(todo));
    }
  } else if (project) {
    // Under their headings, and those done at the end, out of the way.
    const todo = items.filter((t) => t.status === "open");
    rows.push(...todo.filter((t) => !t.heading).map(one));
    for (const heading of new Set(todo.map((t) => t.heading).filter(Boolean))) rows.push(group("heading", { heading }, heading), ...todo.filter((t) => t.heading === heading).map(one));
    const logged = items.filter((t) => t.status !== "open");
    rows.push(...more("logged", logged, `Show ${logged.length} logged ${logged.length === 1 ? "item" : "items"}`, "Hide logged items"));
  } else if (area) {
    // Its own to-dos, then its projects.
    rows.push(...items.map(one));
    const theirs = projects.filter((p) => p.area === area.id);
    if (theirs.length) rows.push(group("", undefined, "Projects"), ...theirs.map((p) => el("button", { className: "item project-row", onclick: () => select("project:" + p.id) }, ring(p.done, p.total), el("span", { className: "title" }, p.title))));
  } else {
    rows.push(...items.map(one));
  }
  if (draft) rows.splice(...newPlace(rows, project, area, today));
  const before = motion && drawn === list ? places() : undefined;
  $("#items").replaceChildren(...rows);
  if (before) settle(before);
  drawn = list;
  wasOpen = open;
  $("#empty").hidden = items.length > 0 || draft || quick || list === "upcoming" || (!!area && projects.some((p) => p.area === area.id));
  $("#empty").textContent = nothing;
  if (open || draft) $<HTMLInputElement>("#items .editor .title")?.focus();
  else $(`#items .item[data-id="${CSS.escape(selected)}"]`)?.scrollIntoView({ block: "nearest" });
}

// Motion. The list moves from where things were drawn to where they are now:
// a to-do opens out of its row and closes back into it, what is new grows in
// its place, and the rest slide to make room. A list newly shown
// just appears, and nothing moves for who asked the system for less motion.
const motion = !matchMedia("(prefers-reduced-motion: reduce)").matches;
let drawn = ""; // the list last drawn
let wasOpen = ""; // the to-do open when it was
const EASE: KeyframeAnimationOptions = { duration: 240, easing: "cubic-bezier(0.2, 0.8, 0.2, 1)" };
const keyOf = (n: HTMLElement) => (n.dataset.id !== undefined ? "i:" + (n.dataset.id || "new") : n.tagName + n.className + n.textContent);
const children = () => [...$("#items").children] as HTMLElement[];

function places() {
  const at = new Map<string, DOMRect>();
  for (const n of children()) at.set(keyOf(n), n.getBoundingClientRect());
  return at;
}

function settle(before: Map<string, DOMRect>) {
  for (const n of children()) {
    const was = before.get(keyOf(n));
    const now = n.getBoundingClientRect();
    if (!was) grow(n, 0, now.height);
    else if (Math.abs(was.height - now.height) > 1) grow(n, was.height, now.height, was.top - now.top);
    else if (Math.abs(was.top - now.top) > 1) n.animate([{ transform: `translateY(${was.top - now.top}px)` }, { transform: "none" }], EASE);
  }
}

// grow takes an element from one height to another, and from dy above.
function grow(n: HTMLElement, from: number, to: number, dy = 0) {
  n.style.overflow = "clip";
  const a = n.animate([{ height: from + "px", transform: `translateY(${dy}px)`, opacity: from ? 1 : 0 }, { height: to + "px", transform: "none", opacity: 1 }], EASE);
  a.onfinish = a.oncancel = () => (n.style.overflow = "");
}

// vanish folds the rows of these to-dos away, before they leave the list.
function vanish(ids: string[]) {
  const rows = ids.map((id) => document.querySelector<HTMLElement>(`#items .item[data-id="${CSS.escape(id)}"]`)).filter((n) => n !== null);
  if (!motion) return Promise.resolve();
  return Promise.all(
    rows.map((n) => {
      n.style.overflow = "clip";
      return n.animate([{ height: n.offsetHeight + "px", opacity: 1 }, { height: "0px", opacity: 0, paddingBlock: "0px" }], { ...EASE, fill: "forwards" }).finished;
    }),
  ).then(() => undefined);
}

// Where a new to-do is typed: under the one selected, taking its day and
// heading, or else at the top, under Tomorrow in Upcoming, and placed for
// good between the to-dos it is shown between.
let draftAfter = "";
function newPlace(rows: Node[], project: Todo | undefined, area: Todo | undefined, today: string): [number, number, Node] {
  const id = (n: Node | undefined) => (n instanceof HTMLElement ? n.dataset.id : undefined);
  let at = draftAfter ? rows.findIndex((n) => id(n) === draftAfter) + 1 : 0;
  if (at <= 0) at = list === "upcoming" || (rows[0] instanceof HTMLElement && rows[0].classList.contains("events")) ? 1 : 0;
  const ids = rows.map(id).filter((i): i is string => !!i);
  const [lo, hi, again] = between(ids, rows.slice(0, at).filter((n) => id(n)).length);
  renumbered = again;
  const t = blank(project, area, today, todoOf(draftAfter));
  t.order = lo !== undefined && hi !== undefined ? (lo + hi) / 2 : lo !== undefined ? lo + 1 : hi !== undefined ? hi - 1 : 0;
  return [at, 0, editor(t)];
}

// The to-dos in the order they are shown.
const shown = () => [...document.querySelectorAll<HTMLElement>("#items .item[data-id]")].map((item) => item.dataset.id!).filter(Boolean);
const todoOf = (id: string) => data?.items.find((t) => t.id === id);

// place puts to-dos before or after another, taking what its place sets:
// the evening of Today, the day of Upcoming, a project's heading.
function place(moving: Todo[], target: string, before: boolean) {
  const others = shown().filter((id) => !moving.some((t) => t.id === id));
  const at = others.indexOf(target) + (before ? 0 : 1);
  const [lo, hi, renumbered] = between(others, at);
  const n = moving.length;
  const rank = (k: number) => (lo === undefined && hi === undefined ? Date.now() / 1000 + k : lo === undefined ? hi! - (n - k) : hi === undefined ? lo + k + 1 : lo + ((hi - lo) * (k + 1)) / (n + 1));
  const near = todoOf(target);
  const set: Partial<Todo> = near && list === "today" ? { evening: near.evening } : near && list === "upcoming" ? { when: near.when } : near && list.startsWith("project:") ? { heading: near.heading } : {};
  run(Butler.save([...renumbered, ...moving.map((t, k) => ({ ...t, ...set, order: rank(k) }))]));
}

// between is the ranks of the to-dos either side of a place among those
// shown. Two alike leave no room between them, as files written by hand have
// none of their own: the to-dos shown are then ranked anew, 1, 2, 3… as they
// are shown, and returned to be saved so.
function between(ids: string[], at: number): [number | undefined, number | undefined, Todo[]] {
  const rank = (id = "") => todoOf(id)?.order;
  let [lo, hi] = [rank(ids[at - 1]), rank(ids[at])];
  if (lo === undefined || hi === undefined || Math.abs(hi - lo) > 1e-6) return [lo, hi, []];
  const renumbered = ids.flatMap((id, k) => (todoOf(id) ? [{ ...todoOf(id)!, order: k + 1 }] : []));
  return [at, at + 1, renumbered];
}
let renumbered: Todo[] = []; // what a new to-do's place ranked anew, saved with it

// Dropping to-dos among the others.
$("#items").addEventListener("dragover", (e) => {
  const item = (e.target as Element).closest<HTMLElement>(".item[data-id]");
  if (!dragging.length || !item || dragging[0]!.kind !== "todo" || list === "logbook" || list === "trash") return;
  e.preventDefault();
  const before = e.clientY < item.getBoundingClientRect().top + item.offsetHeight / 2;
  for (const n of document.querySelectorAll(".drop-before, .drop-after")) n.classList.remove("drop-before", "drop-after");
  item.classList.add(before ? "drop-before" : "drop-after");
});
$("#items").addEventListener("drop", (e) => {
  const item = document.querySelector<HTMLElement>("#items .drop-before, #items .drop-after");
  if (!item) return;
  e.preventDefault();
  place(dragging, item.dataset.id!, item.classList.contains("drop-before"));
});

// check is a to-do's box. One just checked stays in place for a moment,
// done but still there to be unchecked, before it goes to the Logbook.
function check(todo: Todo) {
  const box = el("input", { type: "checkbox", checked: todo.status !== "open" || pending.has(todo.id) });
  box.setAttribute("aria-label", "Done: " + todo.title);
  box.classList.toggle("canceled", todo.status === "canceled");
  box.onchange = () => toggle(todo);
  return box;
}

function toggle(todo: Todo) {
  if (!todo.id) return;
  if (todo.status !== "open") {
    run(Butler.setStatus(todo.kind, [todo.id], "open"));
  } else if (pending.has(todo.id)) {
    clearTimeout(pending.get(todo.id));
    pending.delete(todo.id);
  } else {
    pending.set(
      todo.id,
      setTimeout(() => {
        pending.delete(todo.id);
        vanish(list.startsWith("project:") ? [] : [todo.id]).then(() => run(Butler.setStatus(todo.kind, [todo.id], "done")));
      }, 1500),
    );
  }
  if (!open && !draft) draw();
  document.querySelector(`#items .item[data-id="${CSS.escape(todo.id)}"] > input`)?.classList.add("pop");
}
// What was checked a moment ago is done, should the window go before the moment is over.
addEventListener("pagehide", () => {
  if (pending.size) Butler.setStatus("todo", [...pending.keys()], "done");
  for (const timer of pending.values()) clearTimeout(timer);
});

function due(todo: Todo, today: string) {
  const late = todo.deadline <= today && todo.status === "open"; // due today is as pressing as overdue
  return el("span", { className: late ? "flag late" : "flag", title: todo.deadline < today ? "Overdue" : "Deadline" }, icon("flag"), day(todo.deadline));
}

// pickRow selects a to-do: alone with a click, one more with ⌘, and all
// from the last one picked to it with ⇧.
function pickRow(id: string, e: MouseEvent) {
  if (e.metaKey || e.ctrlKey) {
    if (!picks.size && selected) picks.add(selected);
    if (picks.has(id)) picks.delete(id);
    else picks.add(id);
    selected = anchor = id;
  } else if (e.shiftKey && anchor) {
    span(id);
  } else {
    picks.clear();
    selected = anchor = id;
  }
  if (open || draft) closeEditor();
  else draw();
}
// span picks the to-dos from the anchor to id.
function span(id: string) {
  const order = shown();
  const [a, b] = [order.indexOf(anchor), order.indexOf(id)].sort((x, y) => x - y) as [number, number];
  picks.clear();
  for (const p of a < 0 ? [id] : order.slice(a, b + 1)) picks.add(p);
  selected = id;
}

function row(todo: Todo, projects: Todo[], areas: Todo[], today: string) {
  const closed = todo.status !== "open" || pending.has(todo.id);
  const [text, list_] = steps(todo.notes);
  const first = el("span", { className: "first" });
  // A star marks what is also in Today, in the lists that say nothing of when.
  if (!closed && dated(todo) && todo.when <= today && list !== "today") first.append(el("span", { className: "today" }, icon(todo.evening ? "moon" : "today")));
  if (todo.status !== "open") first.append(el("span", { className: "date" }, day(todo.completed)));
  else if (dated(todo) && todo.when > today && (list !== "upcoming" || todo.when > after(today, 7))) first.append(el("span", { className: "date" }, day(todo.when)));
  first.append(el("span", { className: "title" }, todo.title || "New to-do"));
  if (todo.reminder && todo.status === "open") first.append(el("span", { className: "has reminder", title: "Reminder" }, icon("alarm"), todo.reminder));
  if (todo.repeat) first.append(el("span", { className: "has", title: cap(todo.repeat) }, icon("repeat")));
  if (text) first.append(el("span", { className: "has", title: "Notes" }, icon("note")));
  if (list_.length) first.append(el("span", { className: "has", title: `${list_.filter((s) => s.done).length} of ${list_.length} steps done` }, icon("checklist")));
  first.append(...todo.tags.map((t) => el("span", { className: "tag" }, t)));

  const words = el("span", { className: "words" }, first);
  // Where it belongs, in the lists that gather to-dos from everywhere.
  const where = projects.find((p) => p.id === todo.project) ?? areas.find((a) => a.id === todo.area);
  if (where && ["today", "upcoming", "someday", "logbook", "inbox"].includes(list)) words.append(el("span", { className: "sub" }, where.title));

  const line = el("button", { className: "row", onclick: (e: MouseEvent) => pickRow(todo.id, e), ondblclick: () => edit(todo.id) }, words);
  if (todo.deadline) line.append(due(todo, today));
  const item = el("div", { className: "item" + (closed ? " closed" : "") + (isPicked(todo.id) && !draft ? " selected" : "") + (todo.id === wasOpen && motion ? " settle" : "") }, check(todo), line);
  item.dataset.id = todo.id;
  if (list !== "logbook") draggable(item, () => (isPicked(todo.id) ? (data?.items.filter((t) => isPicked(t.id)) ?? [todo]) : [todo]));
  return item;
}

// A row of the trash: what it was, and a button to put it back.
function trashRow(todo: Todo) {
  const back = el("button", { type: "button", className: "quiet", onclick: () => run(Butler.putBack(todo.kind, todo.id)) }, "Put Back");
  const item = el("div", { className: "item closed trashed" }, el("span", { className: "kind" }, icon(todo.kind === "todo" ? "todo" : todo.kind)), el("span", { className: "row" }, el("span", { className: "words" }, el("span", { className: "first" }, el("span", { className: "title" }, todo.title)))), back);
  item.dataset.id = todo.id;
  return item;
}

const cap = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);

function edit(id: string) {
  if (list === "trash") return;
  selected = anchor = open = id;
  picks.clear();
  draft = false;
  draw();
}

// blank is the to-do ⌘N starts, where the list shown would put it, or as
// the one it is typed under is.
function blank(project: Todo | undefined, area: Todo | undefined, today: string, near?: Todo): Todo {
  const when = list === "today" ? today : list === "upcoming" ? after(today, 1) : list === "anytime" || list === "someday" ? list : project || area ? "anytime" : "inbox";
  const t: Todo = { id: "", kind: "todo", title: "", notes: "", status: "open", when, evening: false, deadline: "", project: project?.id ?? "", area: area?.id ?? "", heading: "", tags: [], reminder: "", repeat: "", order: 0, completed: "", done: 0, total: 0 };
  if (near?.status === "open") Object.assign(t, { when: near.when, evening: near.evening, project: near.project, area: near.area, heading: near.heading });
  return t;
}

async function create() {
  const under = editing?.todo.id || (!picks.size && shown().includes(selected) ? selected : "");
  await closeEditor(false);
  if (list === "logbook" || list === "trash") list = "inbox";
  draft = true;
  draftAfter = under;
  open = ""; // and what was selected stays so, should the new one be dropped
  await refresh(true);
}

// The open to-do: what the keys and the palette change of it, and how it is
// put away. There is one at a time.
let dropping = false; // the new to-do open is to be thrown away, not saved
let editing: { todo: Todo; change: (set: (t: Todo) => unknown) => void; show: (what: string) => void; flush: () => Promise<unknown> } | undefined;
let popup: HTMLElement | undefined;

// popover shows choices under what was pressed for them.
function popover(anchor: HTMLElement, ...content: (Node | string)[]) {
  popup?.remove();
  popup = el("div", { className: "popover" }, ...content);
  document.body.append(popup);
  const at = anchor.getBoundingClientRect();
  popup.style.left = Math.max(8, Math.min(at.left, innerWidth - popup.offsetWidth - 8)) + "px";
  popup.style.top = (at.bottom + popup.offsetHeight + 8 > innerHeight ? Math.max(8, at.top - popup.offsetHeight - 6) : at.bottom + 6) + "px";
  popup.querySelector<HTMLElement>("input, button")?.focus();
}
function dismiss() {
  popup?.remove();
  popup = undefined;
}

// closeEditor puts the open to-do away, saved, and draws the list as it is now.
async function closeEditor(redraw = true) {
  dismiss();
  if (editing) {
    (document.activeElement as HTMLElement | null)?.blur(); // which saves the field being typed in
    await editing.flush();
    editing = undefined;
    if (quick) return Butler.done(); // Quick Entry's work is done
  }
  open = "";
  draft = false;
  if (redraw) await refresh(true);
}

// What a when is called: Today, This Evening, Tomorrow, Fri, Dec 4…
function describe(when: string, evening: boolean, today: string) {
  if (when === "evening" || (when === today && evening)) return ["moon", "This Evening"];
  if (when === today) return ["today", "Today"];
  if (when === "anytime" || when === "someday" || when === "inbox") return [when, cap(when)];
  if (when === after(today, 1)) return ["upcoming", "Tomorrow"];
  return ["upcoming", date(when).toLocaleDateString(undefined, { weekday: "short", month: "short", day: "numeric" })];
}

// calendar is a month of days to pick one from, the past left out.
function calendar(value: string, today: string, pick: (d: string) => void) {
  const first = navigator.language === "en-US" ? 0 : 1; // the week starts on Sunday in the US, else Monday
  const start = date(/^\d/.test(value) && value > today ? value : today);
  let month = new Date(start.getFullYear(), start.getMonth(), 1);
  const box = el("div", { className: "calendar" });
  const paint = () => {
    // From the week of today in this month, whose days gone by are no use.
    const from = month.getMonth() === date(today).getMonth() && month.getFullYear() === date(today).getFullYear() ? date(today) : new Date(month);
    from.setDate(from.getDate() - ((from.getDay() - first + 7) % 7));
    const cells = Array.from({ length: 42 }, (_, n) => {
      const d = iso(new Date(from.getFullYear(), from.getMonth(), from.getDate() + n));
      const cell = el("button", { type: "button", disabled: d < today, onclick: () => pick(d) }, d === today ? icon("today") : String(date(d).getDate()));
      cell.classList.toggle("other", date(d) < month); // the month before's: the days after run on, as weeks do
      cell.setAttribute("aria-pressed", String(d === value));
      cell.setAttribute("aria-label", date(d).toDateString());
      return cell;
    });
    const names = Array.from({ length: 7 }, (_, n) => el("span", {}, new Date(2026, 10, 1 + ((first + n) % 7)).toLocaleDateString(undefined, { weekday: "narrow" }))); // Nov 1, 2026 is a Sunday
    const turn = (by: number) => el("button", { type: "button", className: "quiet", onclick: () => ((month = new Date(month.getFullYear(), month.getMonth() + by, 1)), paint()) }, by < 0 ? "‹" : "›");
    box.replaceChildren(el("div", { className: "month" }, turn(-1), el("b", {}, month.toLocaleDateString(undefined, { month: "long", year: "numeric" })), turn(1)), el("div", { className: "days" }, ...names, ...cells));
  };
  paint();
  return box;
}

// A rule of repeat as its parts: every n units, counted from the last date or from when it is done.
function rule(repeat: string): [number, string, boolean] {
  const m = /^every (?:(\d+) )?(day|week|month|year)s?( after done)?$/.exec(repeat);
  return m ? [Number(m[1] ?? 1), m[2]!, !!m[3]] : [1, "week", false];
}

function editor(todo: Todo) {
  const t = { ...todo, tags: [...todo.tags] };
  const today = data!.today;
  const { projects, areas } = data!;
  let [text, list_] = steps(t.notes);

  const title = el("input", { className: "title", value: t.title, placeholder: "New to-do" });
  title.setAttribute("aria-label", "Title");
  const notes = el("textarea", { value: text, placeholder: "Notes", rows: 1 });
  notes.setAttribute("aria-label", "Notes");
  notes.addEventListener("input", () => fit(notes));
  const notesView = el("div", { className: "md" });
  const checklist = el("div", { className: "steps" });
  const chips = el("div", { className: "chips" });

  // Saves follow one another, so that a new to-do is added once and then changed.
  let queue: Promise<unknown> = Promise.resolve();
  const save = async () => {
    if (dropping && !t.id) return; // the new one is being thrown away
    t.title = title.value;
    t.notes = withSteps(notes.value, list_);
    if (!t.id) {
      if (!t.title.trim()) return; // nothing to keep yet
      t.id = await Butler.add(t.title, list);
      draft = false;
      selected = anchor = open = t.id;
      await Butler.save([...renumbered, t]);
      renumbered = [];
      return;
    }
    await Butler.save([t]);
    $("#error").hidden = true;
  };
  const commit = () => (queue = queue.then(save).catch(fail));
  const change = (set: (t: Todo) => unknown) => {
    set(t);
    paint();
    commit();
  };

  function step(s: Step) {
    const box = el("input", { type: "checkbox", checked: s.done, onchange: () => ((s.done = box.checked), box.classList.add("pop"), commit()) });
    const input = el("input", { value: s.text, placeholder: "Step" });
    input.setAttribute("aria-label", "Step");
    input.oninput = () => (s.text = input.value);
    input.onkeydown = (e) => {
      const at = list_.indexOf(s);
      if (e.key === "Enter" && !e.isComposing) {
        e.preventDefault();
        e.stopPropagation();
        list_.splice(at + 1, 0, { done: false, text: "" });
        lines(at + 1);
      } else if (e.key === "Backspace" && !input.value) {
        e.preventDefault();
        list_.splice(at, 1);
        lines(Math.max(0, at - 1));
        commit();
      }
    };
    return el("div", { className: "step" }, box, input);
  }
  function lines(focus = -1) {
    checklist.replaceChildren(...list_.map(step));
    checklist.querySelectorAll<HTMLElement>("input:not([type])")[focus]?.focus();
  }

  const chip = (kind: string, label: string, onclick: (e: Event) => void, clear: (t: Todo) => unknown, cls = "") => {
    const x = el("button", { className: "x", type: "button", title: "Remove", onclick: (e: Event) => (e.stopPropagation(), change(clear)) }, "×");
    return el("span", { className: "chip " + cls }, el("button", { type: "button", onclick }, icon(kind), label), x);
  };
  function paint() {
    const made: Node[] = [];
    if (t.when !== "inbox") {
      const [kind, label] = describe(t.when, t.evening, today) as [string, string];
      made.push(chip(kind, label + (t.reminder ? ", " + t.reminder : ""), () => show("when"), (t) => ((t.when = "inbox"), (t.evening = false), (t.reminder = "")), kind));
    } else if (t.reminder) {
      made.push(chip("alarm", t.reminder, () => show("when"), (t) => (t.reminder = "")));
    }
    if (t.repeat) made.push(chip("repeat", cap(t.repeat), () => show("repeat"), (t) => (t.repeat = "")));
    const project = projects.find((p) => p.id === t.project);
    const area = areas.find((a) => a.id === t.area);
    if (project) made.push(chip("project", project.title + (t.heading ? " › " + t.heading : ""), () => show("move"), (t) => ((t.project = ""), (t.heading = ""))));
    else if (area) made.push(chip("area", area.title, () => show("move"), (t) => (t.area = "")));
    made.push(...t.tags.map((name) => chip("tag", name, () => show("tags"), (t) => (t.tags = t.tags.filter((n) => n !== name)))));
    if (t.deadline) {
      const left = Math.round((date(t.deadline).getTime() - date(today).getTime()) / 864e5);
      const say = left < 0 ? `${-left} ${left === -1 ? "day" : "days"} ago` : left === 0 ? "today" : `${left} ${left === 1 ? "day" : "days"} left`;
      made.push(chip("flag", `Deadline: ${day(t.deadline)}, ${say}`, () => show("deadline"), (t) => (t.deadline = ""), left < 0 ? "late" : "due"));
    }
    chips.replaceChildren(...made);
  }

  const tools: Record<string, HTMLElement> = {};
  const done = () => (dismiss(), title.focus());
  const choice = (kind: string, label: string, set: (t: Todo) => unknown) => el("button", { type: "button", className: "quiet " + kind, onclick: () => (done(), change(set)) }, icon(kind), label);
  const setWhen = (w: string) => change((t) => (w === "evening" ? ((t.when = today), (t.evening = true)) : ((t.when = w), (t.evening = false), w === "anytime" || w === "someday" || w === "inbox" ? (t.reminder = "") : 0)));
  const button = (label: string, onclick: () => unknown, cls = "quiet") => el("button", { type: "button", className: cls, onclick }, label);
  // show opens what one of the buttons under the to-do opens.
  function show(what: string) {
    // Under the button pressed, or else what shows the field, or the bar's.
    const from = tools[what] ?? (what === "move" || what === "more" ? $("#bar-" + what) : chips.lastElementChild ? chips : title);
    if (what === "when") {
      // Typed, as "fri" or "in 3 days", or picked from the month.
      const typed = el("input", { placeholder: "When? tomorrow, fri, dec 5…" });
      typed.setAttribute("aria-label", "When");
      const meant = el("button", { type: "button", className: "quiet meant", hidden: true });
      typed.oninput = () => {
        const w = parseWhen(typed.value, today);
        meant.hidden = !w;
        if (!w) return;
        const [kind, label] = describe(w, false, today) as [string, string];
        meant.replaceChildren(icon(kind), label);
        meant.onclick = () => (done(), setWhen(w));
      };
      typed.onkeydown = (e) => {
        if (e.key !== "Enter" || e.isComposing) return;
        e.preventDefault();
        e.stopPropagation();
        const w = parseWhen(typed.value, today);
        if (w) (done(), setWhen(w));
      };
      const at = el("input", { type: "time", value: t.reminder });
      at.setAttribute("aria-label", "Reminder");
      // Empty, it reads as empty, not as a time in gray that looks set.
      const mark = () => at.classList.toggle("unset", !at.value);
      at.addEventListener("input", mark);
      mark();
      at.onchange = () => change((t) => ((t.reminder = at.value), at.value && !dated(t) && ((t.when = today), (t.evening = false))));
      popover(
        from,
        typed,
        meant,
        choice("today", "Today", (t) => ((t.when = today), (t.evening = false))),
        choice("moon", "This Evening", (t) => ((t.when = today), (t.evening = true))),
        calendar(t.when, today, (d) => (done(), setWhen(d))),
        choice("anytime", "Anytime", (t) => ((t.when = "anytime"), (t.evening = false), (t.reminder = ""))),
        choice("someday", "Someday", (t) => ((t.when = "someday"), (t.evening = false), (t.reminder = ""))),
        el("label", { className: "reminder" }, icon("alarm"), "Remind me at", at),
        choice("inbox", "Clear", (t) => ((t.when = "inbox"), (t.evening = false), (t.reminder = ""))),
      );
    } else if (what === "repeat") {
      const [n0, unit0, afterDone0] = rule(t.repeat);
      const n = el("input", { type: "number", min: 1, max: 999, value: String(n0) });
      n.setAttribute("aria-label", "Every how many");
      const unit = el("select", {}, ...["day", "week", "month", "year"].map((u) => el("option", { value: u }, u + "s")));
      unit.value = unit0;
      unit.setAttribute("aria-label", "Unit");
      const afterDone = el("input", { type: "checkbox", checked: afterDone0 });
      const apply = () => {
        const count = Math.max(1, Math.min(999, Math.round(Number(n.value) || 1)));
        done();
        change((t) => (t.repeat = `every ${count > 1 ? count + " " + unit.value + "s" : unit.value}${afterDone.checked ? " after done" : ""}`));
      };
      popover(
        from,
        el("div", { className: "pair" }, "Every", n, unit),
        el("label", { className: "check-line" }, afterDone, "Counted from when it is done"),
        el("p", { className: "hint" }, "Once it is done, the next one is made."),
        el("div", { className: "pair" }, button("Repeat", apply, "primary"), t.repeat ? button("Stop repeating", () => (done(), change((t) => (t.repeat = "")))) : ""),
      );
    } else if (what === "tags") {
      const input = el("input", { placeholder: "A tag, then Enter" });
      input.setAttribute("aria-label", "New tag");
      const add = (name: string) => name && !t.tags.includes(name) && change((t) => t.tags.push(name));
      input.onkeydown = (e) => {
        if (e.key !== "Enter" || e.isComposing) return;
        add(input.value.trim().replace(/^#/, ""));
        input.value = "";
        show("tags");
      };
      popover(from, input, ...data!.tags.filter((name) => !t.tags.includes(name)).map((name) => el("button", { type: "button", className: "quiet", onclick: () => (add(name), show("tags")) }, icon("tag"), name)));
    } else if (what === "deadline") {
      const typed = el("input", { placeholder: "Due: fri, dec 5…" });
      typed.onkeydown = (e) => {
        if (e.key !== "Enter" || e.isComposing) return;
        e.preventDefault();
        e.stopPropagation();
        const w = parseWhen(typed.value, today);
        if (/^\d/.test(w)) (done(), change((t) => (t.deadline = w)));
      };
      popover(from, typed, calendar(t.deadline, today, (d) => (done(), change((t) => (t.deadline = d)))));
    } else if (what === "move") {
      const option = (value: string, label: string) => el("option", { value }, label);
      const to = el(
        "select",
        {},
        option("", "Nowhere"),
        ...(areas.length ? [el("optgroup", { label: "Areas" }, ...areas.map((a) => option("area:" + a.id, a.title)))] : []),
        ...(projects.length ? [el("optgroup", { label: "Projects" }, ...projects.map((p) => option("project:" + p.id, p.title)))] : []),
      );
      to.value = t.project ? "project:" + t.project : t.area ? "area:" + t.area : "";
      to.onchange = () =>
        change((t) => {
          const [kind, id = ""] = to.value.split(":");
          t.project = kind === "project" ? id : "";
          t.area = kind === "area" ? id : "";
          t.heading = "";
          if (to.value && t.when === "inbox") t.when = "anytime";
        });
      const under = el("input", { value: t.heading, placeholder: "None" });
      under.onchange = () => change((t) => (t.heading = under.value.trim()));
      under.onkeydown = (e) => {
        if (e.key === "Enter" && !e.isComposing) (under.blur(), done());
      };
      popover(from, el("label", {}, "Project or area", to), el("label", {}, "Under the heading", under));
    } else if (what === "checklist") {
      if (!list_.at(-1) || list_.at(-1)!.text.trim()) list_.push({ done: false, text: "" });
      lines(list_.length - 1);
    } else if (what === "more") {
      const later = (then: () => unknown) => () => t.id && closeEditor(false).then(then);
      popover(
        from,
        el("button", { type: "button", className: "quiet", onclick: () => show("repeat") }, icon("repeat"), "Repeat…"),
        el("button", { type: "button", className: "quiet", onclick: later(() => Butler.convertToProject(t.id).then((id) => select("project:" + id), fail)) }, icon("project"), "Convert to Project"),
        el("button", { type: "button", className: "quiet", onclick: later(() => run(Butler.setStatus(t.kind, [t.id], "canceled"))) }, icon("close"), "Mark as Canceled"),
        el("button", { type: "button", className: "quiet", onclick: later(() => run(Butler.duplicate(t.kind, t.id).then((id) => (selected = anchor = id)))) }, icon("todo"), "Duplicate"),
        el("button", { type: "button", className: "quiet danger", onclick: later(() => run(Butler.remove(t.kind, [t.id]))) }, icon("trash"), "Move to Trash"),
      );
    }
  }
  const tool = (what: string, kind: string, label: string, key: string, more: string) => (tools[what] = tip(el("button", { type: "button", className: "icon quiet", onclick: () => show(what) }, icon(kind)), label, key, more));

  const form = el(
    "div",
    { className: "editor" },
    title,
    notesView,
    notes,
    checklist,
    el("div", { className: "foot" }, chips, el(
        "div",
        { className: "tools" },
        // When is its chip, once it has one; Move and More are in the bar under the list, but for Quick Entry.
        t.when === "inbox" ? tool("when", "upcoming", "When", "⌘S", "Choose the day to start it, or Someday.") : "",
        tool("tags", "tag", "Tags", "⌘⇧T", "Gather to-dos across lists."),
        tool("checklist", "checklist", "Checklist", "⌘⇧C", "Break it into steps."),
        tool("deadline", "flag", "Deadline", "⌘⇧D", "The day it has to be done by."),
        quick ? tool("move", "move", "Move", "⌘⇧M", "Put it in a project or an area.") : "",
        quick ? tool("more", "more", "More", "", "Repeat, or convert to a project.") : "",
      )),
  );
  // Each field saves as it is left, so there is nothing to forget to save.
  form.addEventListener("change", commit);
  form.addEventListener("keydown", (e) => {
    if (e.key === "Escape" || (e.key === "Enter" && e.target === title && !e.isComposing)) {
      e.stopPropagation();
      closeEditor();
    }
  });
  lines();
  paint();
  rendered(notes, notesView);
  editing = { todo: t, change, show, flush: () => queue };
  const item = el("div", { className: "item open" }, check(t), form);
  item.dataset.id = t.id;
  return item;
}

// rendered shows notes as Markdown while they aren't being edited. A click
// on them edits them, but one on a link opens it.
function rendered(area: HTMLTextAreaElement, view: HTMLElement) {
  const show = () => {
    view.replaceChildren(...markdown(area.value));
    view.hidden = !area.value.trim() || document.activeElement === area;
    area.hidden = !view.hidden;
    if (!area.hidden) queueMicrotask(() => fit(area));
  };
  view.onclick = (e) => {
    const link = (e.target as Element).closest("a");
    e.preventDefault();
    if (link) return void Butler.openLink(link.href).catch(fail);
    view.hidden = true;
    area.hidden = false;
    fit(area);
    area.focus();
  };
  area.onblur = show;
  show();
}

// act changes the open to-do, or else those picked.
function act(set: (t: Todo) => unknown) {
  if (editing) return editing.change(set);
  const todos = chosen();
  if (!todos.length) return;
  todos.forEach(set);
  run(Butler.save(todos));
}

// A click away from the open to-do puts it away.
document.addEventListener("pointerdown", (e) => {
  const at = e.target as HTMLElement;
  if (popup && !popup.contains(at)) dismiss();
  if ((open || draft) && !quick && !at.closest(".item.open, .popover, dialog, #chat, #sidebar, header, #bar")) closeEditor();
});

// The bar under the list.
function trashChosen() {
  if (editing && !editing.todo.id) {
    // A new to-do not yet saved: there is nothing to trash, only to drop.
    dropping = true;
    closeEditor().finally(() => (dropping = false));
    return;
  }
  const todos = chosen().filter((t) => t.id);
  if (!todos.length) return;
  closeEditor(false)
    .then(() => vanish(todos.map((t) => t.id)))
    .then(() => run(Butler.remove(todos[0]!.kind, todos.map((t) => t.id))));
}
for (const [id, kind, act, name, key, more] of [
  ["bar-new", "plus", () => create(), "New To-Do", "⌘N", "Add one to this list, under the one selected."],
  ["bar-when", "upcoming", () => work("when"), "When", "⌘S", "Choose the day to start the selected to-do."],
  ["bar-move", "move", () => work("move"), "Move", "⌘⇧M", "Put it in a project or an area."],
  ["bar-find", "find", () => openPalette(), "Find", "⌘K", "Go to a list or a to-do, or ask Sebastian."],
  ["bar-trash", "trash", trashChosen, "Delete", "⌘⌫", "Move it to the Trash. ⌘Z brings it back."],
  ["bar-more", "more", () => editing?.show("more"), "More", "", "Repeat, convert to a project, cancel or duplicate."],
] as const) {
  $(`#${id}`).append(icon(kind));
  $(`#${id}`).addEventListener("click", act);
  tip($(`#${id}`), name, key, more);
}
tip($("#toggle-chat"), "Sebastian", "⌘J", "Ask your butler to add, sort out or plan.");
tip($("#list-more"), "More", "", "Complete, move or delete this list.");
tip($("#open-settings"), "Settings", "⌘,", "Appearance, where the to-dos are kept, and the model.");
$("#open-settings").append(icon("settings"));
$("#new-list").prepend(icon("plus"));

// A new list: a project, or an area to keep projects in.
$("#new-list").addEventListener("click", () => {
  const name = el("input", { placeholder: "Name" });
  name.setAttribute("aria-label", "Name");
  const make = (kind: string) => () => {
    if (!name.value.trim()) return name.focus();
    dismiss();
    Butler.addProject(kind, name.value).then((id) => select(kind + ":" + id), fail);
  };
  // A handler of on… that returns false cancels the key: this one returns nothing.
  name.onkeydown = (e) => {
    if (e.key === "Enter" && !e.isComposing) make(e.shiftKey ? "area" : "project")();
  };
  popover($("#new-list"), name, el("button", { type: "button", className: "quiet", onclick: make("project") }, icon("project"), "New Project"), el("button", { type: "button", className: "quiet", onclick: make("area") }, icon("area"), "New Area"));
});

// What can be done with the project or area shown.
$("#list-more").addEventListener("click", () => {
  const project = data?.projects.find((p) => "project:" + p.id === list);
  const area = data?.areas.find((a) => "area:" + a.id === list);
  const it = project ?? area;
  if (!it) return;
  const go = (then: () => unknown) => () => (dismiss(), then());
  const content: Node[] = [];
  if (project) {
    const to = el("select", {}, el("option", { value: "" }, "No area"), ...data!.areas.map((a) => el("option", { value: a.id }, a.title)));
    to.value = project.area;
    to.onchange = () => run(Butler.save([{ ...project, area: to.value }]));
    content.push(
      el("button", { type: "button", className: "quiet", onclick: go(() => run(Butler.setStatus("project", [project.id], "done"))) }, icon("logbook"), "Complete Project"),
      el("button", { type: "button", className: "quiet", onclick: go(() => run(Butler.setStatus("project", [project.id], "canceled"))) }, icon("close"), "Cancel Project"),
      el("label", {}, "In the area", to),
    );
  }
  content.push(el("button", { type: "button", className: "quiet danger", onclick: go(() => run(Butler.remove(it.kind, [it.id]))) }, icon("trash"), project ? "Delete Project" : "Delete Area"));
  popover($("#list-more"), ...content);
});

$("#empty-trash").addEventListener("click", () => run(Butler.emptyTrash()));
$("#title").addEventListener("keydown", (e) => e.key === "Enter" && !e.isComposing && $("#title").blur());

// fit makes a text area as tall as what is in it.
function fit(area: HTMLTextAreaElement) {
  area.style.height = "auto";
  area.style.height = area.scrollHeight + "px";
}

// Sebastian
//
// A conversation is for one errand: it is there while the panel is open, and
// closing the panel ends it. Nothing is kept to go back to, as what comes of
// it is in the lists.

const log = $("#log");
const busy = () => $("#chat").getAttribute("aria-busy") === "true";
let reply: { line: HTMLElement; text: string } | undefined; // the reply being written

function say(who: "you" | "sebastian" | "tool" | "error", ...text: (Node | string)[]) {
  const line = el("li", { className: who }, ...text);
  log.append(line);
  log.scrollTop = log.scrollHeight;
  return line;
}

// rich shows the little Markdown a model writes even when asked for plain
// lines: bold, code, list items and headings.
function rich(text: string) {
  return text
    .replace(/^#{1,6} /gm, "")
    .replace(/^([ \t]*)[-*] /gm, "$1• ")
    .split(/(\*\*[^*\n]+\*\*|`[^`\n]+`)/)
    .map((part) => (/^\*\*.+\*\*$/.test(part) ? el("strong", {}, part.slice(2, -2)) : /^`.+`$/.test(part) ? el("code", {}, part.slice(1, -1)) : part));
}

function chat(show: boolean) {
  if (!show && !busy() && log.childElementCount) {
    Butler.newChat();
    log.replaceChildren();
  }
  $("#chat").hidden = !show;
  document.body.classList.toggle("chatting", show);
  $("#toggle-chat").setAttribute("aria-expanded", String(show));
  localStorage.setItem("chat", show ? "open" : "");
  if (show) $("#request").focus();
}
const chatting = () => $("#chat").hidden === false;

// What a tool call did, in the words of the lists rather than the tool's.
function did(call: string) {
  const [name, ...rest] = call.split(" ");
  let args: { id?: string; title?: string; view?: string; status?: string } = {};
  try {
    args = JSON.parse(rest.join(" ") || "{}");
  } catch {
    // A model's malformed arguments: the name alone will do.
  }
  switch (name) {
    case "list":
      return `Looked at ${args.view ?? "the to-dos"}`;
    case "get":
      return `Read ${args.id}`;
    case "add":
      return `Added “${args.title}”`;
    case "update":
      return args.status === "done" ? `Completed ${args.id}` : args.status === "canceled" ? `Canceled ${args.id}` : `Changed ${args.id}`;
    case "delete":
      return `Deleted ${args.id}`;
  }
  return call;
}

events.chatDelta.on((delta) => {
  reply ??= { line: say("sebastian"), text: "" };
  reply.text += delta;
  reply.line.replaceChildren(...rich(reply.text));
  log.scrollTop = log.scrollHeight;
});
events.chatTool.on((call) => {
  reply = undefined; // what is written after a call is a new paragraph
  say("tool", did(call));
  refresh(); // the lists follow as he works
});

async function ask(text: string) {
  if (!text.trim() || busy()) return;
  chat(true);
  say("you", text);
  reply = undefined;
  $("#chat").setAttribute("aria-busy", "true");
  try {
    const answer = await Butler.ask(text);
    if (!reply) say("sebastian", ...rich(answer));
  } catch (err) {
    say("error", message(err));
  }
  $("#chat").setAttribute("aria-busy", "false");
  reply = undefined;
  refresh();
}

const request = $<HTMLTextAreaElement>("#request");
request.addEventListener("input", () => fit(request));
$("#ask").addEventListener("submit", (e) => {
  e.preventDefault();
  if (busy()) return;
  const text = request.value;
  request.value = "";
  fit(request);
  ask(text);
});
request.addEventListener("keydown", (e) => {
  // Enter sends, but not the Enter that picks a word in an input method.
  if (e.key === "Enter" && !e.shiftKey && !e.isComposing) {
    e.preventDefault();
    $<HTMLFormElement>("#ask").requestSubmit();
  }
});
$("#greeting").addEventListener("click", (e) => {
  const text = (e.target as HTMLElement).dataset.ask;
  if (text) ask(text);
});
$("#toggle-chat").append(icon("bell"));
$("#list-more").append(icon("more"));
$("#close-chat").append(icon("close"));
$("#ask button").append(icon("send"));
$("#toggle-chat").addEventListener("click", () => chat(!chatting()));
$("#close-chat").addEventListener("click", () => chat(false));
$("#sort-inbox").addEventListener("click", () => ask("Sort my inbox out."));
events.summon.on(() => chat(true));

// The palette: ⌘K, then a few letters of where to go, or what to ask.

interface Choice {
  label: string;
  kind: string; // the icon, and its color
  hint?: string;
  run: () => void;
}

const palette = $<HTMLDialogElement>("#palette");
const query = $<HTMLInputElement>("#palette-query");
let choices: Choice[] = [];
let picked = 0;
let everything: Todo[] = [];

// Where a to-do is found: its project's list, or the list its when puts it in.
function home(todo: Todo, today: string) {
  if (todo.project) return "project:" + todo.project;
  if (todo.area) return "area:" + todo.area;
  if (/^\d/.test(todo.when)) return todo.when > today ? "upcoming" : "anytime";
  return todo.when;
}

function fill() {
  const q = query.value.trim();
  const has = (s: string) => s.toLowerCase().includes(q.toLowerCase());
  const projects = data?.projects ?? [];
  const places: Choice[] = [
    ...LISTS.map(([id, label]) => ({ label, kind: id, run: () => select(id) })),
    ...projects.map((p) => ({ label: p.title, kind: "project", hint: "Project", run: () => select("project:" + p.id) })),
    ...(data?.areas ?? []).map((a) => ({ label: a.title, kind: "area", hint: "Area", run: () => select("area:" + a.id) })),
    { label: "New Window", kind: "plus", hint: "⌥⌘N", run: () => Butler.newWindow() },
    { label: chatting() ? "Close Sebastian" : "Open Sebastian", kind: "bell", hint: "⌘J", run: () => chat(!chatting()) },
    { label: "Settings", kind: "settings", hint: "⌘,", run: openSettings },
  ];
  choices = places.filter((c) => has(c.label));
  if (q) {
    const where = (t: Todo) => projects.find((p) => p.id === t.project)?.title ?? LISTS.find(([id]) => id === home(t, data?.today ?? ""))?.[1];
    choices.push(...everything.filter((t) => has(t.title)).slice(0, 8).map((t) => ({ label: t.title, kind: "todo", hint: where(t), run: () => select(home(t, data?.today ?? ""), t.id) })));
    choices.push({ label: `Ask Sebastian: ${q}`, kind: "bell", hint: choices.length ? "⌘↵" : "↵", run: () => ask(q) });
  }
  pick(0);
}

function pick(i: number) {
  picked = Math.max(0, Math.min(i, choices.length - 1));
  $("#palette-results").replaceChildren(
    ...choices.map((c, n) => {
      const line = el("li", { className: c.kind, role: "option", onclick: () => go(c) }, icon(c.kind), el("span", { className: "label" }, c.label), el("kbd", { className: "hint" }, keyLabel(c.hint ?? "")));
      line.setAttribute("aria-selected", String(n === picked));
      return line;
    }),
  );
  $("#palette-results").children[picked]?.scrollIntoView({ block: "nearest" });
}

function go(choice?: Choice) {
  palette.close();
  choice?.run();
}

async function openPalette(typed = "") {
  if (palette.open) return;
  query.value = typed;
  everything = [];
  fill();
  palette.showModal();
  query.setSelectionRange(typed.length, typed.length); // the letters typed next follow the first
  everything = await Butler.list("all").then(
    (l) => l.items,
    () => [],
  );
  if (query.value) fill();
}

query.addEventListener("input", fill);
query.addEventListener("keydown", (e) => {
  if (e.isComposing) return;
  if (e.key === "ArrowDown" || e.key === "ArrowUp") {
    e.preventDefault();
    pick(picked + (e.key === "ArrowDown" ? 1 : -1));
  } else if (e.key === "Enter") {
    e.preventDefault();
    // ⌘↵ asks, whatever else the words match.
    go(e.metaKey || e.ctrlKey ? choices.at(-1) : choices[picked]);
  }
});
palette.addEventListener("click", (e) => {
  if (e.target === palette) palette.close(); // a click on the backdrop
});
$("#open-palette").addEventListener("click", () => openPalette());

// Settings

const field = <T extends HTMLElement = HTMLInputElement>(id: string) => $<T>("#" + id);
const settingsDialog = $<HTMLDialogElement>("#settings");
let settings: Settings | undefined;

function tab(name: string) {
  for (const button of document.querySelectorAll<HTMLElement>(".tabs button")) button.setAttribute("aria-selected", String(button.dataset.tab === name));
  for (const set of document.querySelectorAll<HTMLElement>("fieldset[data-tab]")) set.hidden = set.dataset.tab !== name;
}
$(".tabs").addEventListener("click", (e) => {
  const name = (e.target as HTMLElement).dataset.tab;
  if (name) tab(name);
});

// Appearance takes effect as it is chosen, and is this computer's alone.
function looks() {
  for (const button of document.querySelectorAll<HTMLElement>("#appearance button")) button.setAttribute("aria-pressed", String(button.dataset.appearance === appearance()));
  $("#themes").replaceChildren(
    ...THEMES.map((t) => {
      const card = el("span", {}, "Aa", el("i"));
      card.style.cssText = "background: var(--card); color: var(--ink)";
      (card.lastElementChild as HTMLElement).style.background = "var(--accent)";
      const swatch = el("span", { className: "swatch" }, card);
      swatch.style.background = wash(t, isDark());
      const button = el("button", { type: "button", className: "theme", onclick: () => (choose("theme", t.id), looks()) }, swatch, t.name);
      button.style.setProperty("--hue", String(t.hue));
      button.style.setProperty("--tint", String(t.tint));
      button.setAttribute("aria-pressed", String(t.id === theme().id));
      return button;
    }),
  );
}
$("#appearance").addEventListener("click", (e) => {
  const value = (e.target as HTMLElement).dataset.appearance;
  if (value) {
    choose("appearance", value);
    looks();
  }
});

// The model is picked from what the provider has for the key. "Other…" is for
// one it doesn't list, and for when the list can't be had.
const model = field<HTMLSelectElement>("model");
const modelName = field("model-name");
const chosenModel = () => model.value || modelName.value.trim();
let loading = 0;

async function loadModels(want: string) {
  const provider = field<HTMLSelectElement>("provider").value;
  const turn = ++loading;
  const show = (ids: string[], status: string) => {
    if (want && !ids.includes(want)) ids = [want, ...ids];
    model.replaceChildren(...ids.map((id) => el("option", { value: id }, id)), el("option", { value: "" }, "Other…"));
    model.value = want || ids[0] || "";
    modelName.hidden = model.value !== "";
    field("model-status").textContent = status;
  };
  show([], "Loading the provider's models…");
  try {
    const ids = await Butler.models(provider, field("base-url").value.trim(), field("api-key").value.trim());
    if (turn === loading) show(ids, ids.length ? `${ids.length} models from the provider` : "The provider lists no models: type the model's name");
  } catch (err) {
    if (turn === loading) show([], message(err));
  }
}
model.addEventListener("change", () => {
  modelName.hidden = model.value !== "";
  if (!modelName.hidden) modelName.focus();
});

function provider() {
  const custom = field<HTMLSelectElement>("provider").value === "custom";
  field("base-url-field").hidden = !custom;
  const same = settings?.provider === field<HTMLSelectElement>("provider").value;
  field("api-key").placeholder = same && settings?.hasKey ? "Saved. Type another to replace it" : custom ? "If the server asks for one" : "Paste the provider's key";
}

// What Settings shows, to be saved.
const chosenSettings = (): Settings => ({
  dir: field("dir").value,
  autoSync: field("auto-sync").checked,
  provider: field<HTMLSelectElement>("provider").value,
  model: chosenModel(),
  baseURL: field("base-url").value.trim(),
  apiKey: field("api-key").value.trim(),
  hasKey: false,
  mcp: "",
  firstRun: false,
  remote: "",
  drive: settings?.drive ?? false,
});

const PLACES: Record<string, string> = {
  mac: mac ? "On this Mac alone, in ~/Sebastian." : phone ? "On this phone alone, in the app's own storage." : "On this PC alone, in Sebastian in your user folder.",
  icloud: mac ? "On your Macs signed in to iCloud." : "On your Macs and PCs signed in to iCloud.",
  google: "In the Google Drive app's folder, on the computers that have the app.",
  onedrive: "Wherever you use OneDrive.",
  dropbox: "Wherever you use Dropbox.",
};

// Where the to-dos can be kept: a button for this Mac and each cloud drive
// installed, the one in use pressed.
async function placeButtons(box: HTMLElement, current: string, pick: (dir: string) => unknown) {
  const places = await Butler.places();
  box.replaceChildren(
    ...places.map((p) => {
      const button = el("button", { type: "button", className: "place", onclick: () => pick(p.dir) }, el("b", {}, p.label), el("span", { className: "hint" }, PLACES[p.id] ?? ""));
      button.title = p.dir;
      button.setAttribute("aria-pressed", String(p.dir === current));
      return button;
    }),
  );
}

// connectGitHub makes the folder sync with a repository, and says how it went.
async function connectGitHub(name: string, url: string, status: HTMLElement) {
  status.textContent = url ? "Connecting…" : "Making the repository on GitHub…";
  try {
    status.textContent = await Butler.connectGitHub(name, url);
    return true;
  } catch (err) {
    status.textContent = message(err);
    return false;
  }
}

// drive shows whether the folder syncs with Google Drive, and the button
// that connects it or stops it.
function drive(s: Settings) {
  field("drive-status").textContent = s.drive
    ? "Synced with the Sebastian folder of your Google Drive, as on your other devices connected to it."
    : "Sebastian syncs the folder with a Sebastian folder in your Google Drive, on your computers and phones. Sign in to Google to connect.";
  field("drive-connect").textContent = s.drive ? "Disconnect" : "Connect Google Drive";
}
field("drive-connect").addEventListener("click", async () => {
  const status = field("drive-status");
  try {
    if (settings?.drive) {
      await Butler.disconnectDrive();
      settings = await Butler.settings();
      drive(settings);
    } else {
      await Butler.saveSettings(chosenSettings()); // the folder shown is the one to sync
      status.textContent = "Signing in to Google in the browser…";
      const said = await Butler.connectDrive();
      settings = await Butler.settings();
      drive(settings);
      status.textContent = said;
    }
    field("auto-sync").checked = settings.autoSync;
  } catch (err) {
    status.textContent = message(err);
  }
});

function github(s: Settings) {
  field("github-status").textContent = s.remote ? `Synced with ${s.remote}` : "The folder syncs with no repository. Make it a private one on GitHub, to have the to-dos on any computer with git.";
  field("github-connect").hidden = !!s.remote;
}
const pickFolder = (dir: string) => {
  field("dir").value = dir;
  placeButtons($("#settings-places"), dir, pickFolder);
};
field("dir").addEventListener("input", () => placeButtons($("#settings-places"), field("dir").value, pickFolder));
for (const [id, url] of [["github-create", false], ["github-use", true]] as const) {
  field(id).addEventListener("click", async () => {
    try {
      await Butler.saveSettings(chosenSettings()); // the folder shown is the one to connect
    } catch (err) {
      field("github-status").textContent = message(err);
      return;
    }
    if (await connectGitHub(url ? "" : field("github-name").value, url ? field("github-url").value : "", field("github-status"))) {
      settings = await Butler.settings();
      field("auto-sync").checked = settings.autoSync;
      field("github-connect").hidden = true;
    }
  });
}

// The first time: where the to-dos are to be kept. Esc keeps them on this Mac.
async function welcome() {
  const s = await Butler.settings();
  if (!s.firstRun) return false;
  const dialog = $<HTMLDialogElement>("#welcome");
  const status = $("#welcome-status");
  const keep = async (dir: string) => {
    try {
      await Butler.saveSettings({ ...s, dir, apiKey: "" });
      return true;
    } catch (err) {
      status.textContent = message(err);
      return false;
    }
  };
  const done = () => (dialog.close(), refresh(true));
  await placeButtons($("#welcome-places"), "", async (dir) => (await keep(dir)) && done());
  $("#welcome .place.github").hidden = phone; // phones have no git
  $("#welcome-drive").onclick = async () => {
    if (!(await keep(s.dir))) return;
    status.textContent = "Signing in to Google in the browser…";
    try {
      status.textContent = await Butler.connectDrive();
      done();
    } catch (err) {
      status.textContent = message(err);
    }
  };
  $("#welcome-github").onclick = async () => (await keep(s.dir)) && (await connectGitHub($<HTMLInputElement>("#welcome-github-name").value, "", status)) && done();
  dialog.addEventListener("cancel", (e) => {
    e.preventDefault();
    keep(s.dir).then((ok) => void (ok && done()));
  });
  dialog.showModal();
  return true;
}

async function openSettings() {
  if (settingsDialog.open) return;
  const s = (settings = await Butler.settings());
  field("dir").value = s.dir;
  placeButtons($("#settings-places"), s.dir, pickFolder);
  drive(s);
  github(s);
  field("github-section").hidden = phone;
  field("auto-sync").checked = s.autoSync;
  field("show-calendar").checked = !!localStorage.getItem("calendar");
  field("show-calendar").parentElement!.hidden = !mac; // the calendar module is macOS's (calendar/)
  field<HTMLSelectElement>("provider").value = s.provider;
  field("base-url").value = s.baseURL;
  field("api-key").value = "";
  modelName.value = "";
  field("mcp").textContent = s.mcp;
  field("sync-result").textContent = "";
  field("settings-error").textContent = "";
  provider();
  looks();
  tab(s.hasKey || s.provider === "custom" ? "appearance" : "model");
  settingsDialog.showModal();
  loadModels(s.model);
}
$("#open-settings").addEventListener("click", openSettings);
field("provider").addEventListener("change", () => {
  provider();
  // Another provider's models have other names: the first it lists, then.
  loadModels(field<HTMLSelectElement>("provider").value === settings?.provider ? settings.model : "");
});
for (const id of ["api-key", "base-url"]) field(id).addEventListener("change", () => loadModels(chosenModel()));
field("choose-dir").addEventListener("click", async () => {
  const dir = await Butler.chooseFolder();
  if (dir) field("dir").value = dir;
});
field("sync-now").addEventListener("click", async () => {
  field("sync-result").textContent = "Syncing…";
  field("sync-result").textContent = await Butler.sync().catch(message);
  refresh();
});
// The calendar's events are this computer's to show, as macOS asks it for access.
field("show-calendar").addEventListener("change", async () => {
  const box = field("show-calendar");
  field("settings-error").textContent = "";
  if (box.checked) {
    try {
      await Butler.events(data?.today ?? iso(new Date()), data?.today ?? iso(new Date()));
    } catch (err) {
      box.checked = false;
      field("settings-error").textContent = message(err);
      return;
    }
  }
  if (box.checked) localStorage.setItem("calendar", "on");
  else localStorage.removeItem("calendar");
  refresh();
});
field("copy-mcp").addEventListener("click", () => navigator.clipboard.writeText(field("mcp").textContent ?? ""));
field("cancel-settings").addEventListener("click", () => settingsDialog.close());
$("#settings form").addEventListener("submit", async (e) => {
  e.preventDefault(); // the dialog closes once Go has saved
  try {
    await Butler.saveSettings(chosenSettings());
    settingsDialog.close();
    refresh();
  } catch (err) {
    field("settings-error").textContent = message(err);
  }
});

events.syncStatus.on((status) => ($("#sync").textContent = status));
events.itemsChanged.on(() => refresh());

// The keys. With ⌘ they work wherever the cursor is. Alone they work where
// it is in no field: the arrows choose a to-do, ⇧ with them picks more,
// Return opens it, Space starts a new one, and a letter starts a search.
function work(what: string) {
  if (!editing && selected) edit(selected);
  editing?.show(what);
}
const chosen = () => (editing ? [editing.todo] : (data?.items.filter((t) => isPicked(t.id)) ?? []));

// shift moves the picked to-dos up or down past the next one.
function shift(by: -1 | 1) {
  const moving = chosen().filter((t) => t.id);
  const order = shown();
  const ids = moving.map((t) => t.id);
  const where = order.flatMap((id, n) => (ids.includes(id) ? [n] : []));
  const at = by < 0 ? where[0]! - 1 : where.at(-1)! + 1;
  if (!moving.length || at < 0 || at >= order.length) return;
  closeEditor(false).then(() => place(moving, order[at]!, by < 0));
}

document.addEventListener("keydown", (e) => {
  if (palette.open || settingsDialog.open || $<HTMLDialogElement>("#welcome").open || e.isComposing) return;
  const typing = e.target instanceof Element && e.target.closest("input, textarea, select") !== null;
  const today = data?.today ?? "";
  // The letter, whatever ⌥ makes of it.
  const key = e.code.startsWith("Key") ? e.code.slice(3).toLowerCase() : e.key.length === 1 ? e.key.toLowerCase() : e.key;
  if (e.metaKey || e.ctrlKey) {
    const keys: Record<string, () => void> = {
      k: () => openPalette(),
      j: () => chat(!chatting()),
      ",": openSettings,
      n: create,
      "/": () => document.body.classList.toggle("bare"),
      t: () => act((t) => ((t.when = today), (t.evening = false))),
      e: () => act((t) => ((t.when = today), (t.evening = true))),
      r: () => act((t) => ((t.when = "anytime"), (t.evening = false), (t.reminder = ""))),
      o: () => act((t) => ((t.when = "someday"), (t.evening = false), (t.reminder = ""))),
      s: () => work("when"),
      "⇧t": () => work("tags"),
      "⇧d": () => work("deadline"),
      "⇧c": () => work("checklist"),
      "⇧m": () => work("move"),
      ".": () => {
        const todos = chosen();
        closeEditor().then(() => todos.forEach(toggle));
      },
      "⌥k": () => {
        const todos = chosen().filter((t) => t.id);
        if (todos.length) closeEditor(false).then(() => run(Butler.setStatus(todos[0]!.kind, todos.map((t) => t.id), "canceled")));
      },
      d: () => {
        const todo = chosen()[0];
        if (todo?.id) closeEditor(false).then(() => run(Butler.duplicate(todo.kind, todo.id).then((id) => ((selected = anchor = id), picks.clear()))));
      },
      Backspace: trashChosen,
      ArrowUp: () => shift(-1),
      ArrowDown: () => shift(1),
      a: () => {
        for (const id of shown()) picks.add(id);
        draw();
      },
    };
    LISTS.slice(0, 6).forEach(([id], n) => (keys[String(n + 1)] = () => select(id)));
    // In a field, ⌘A and ⌘⌫ are the field's.
    const mine = typing && (key === "a" || key === "Backspace") ? undefined : keys[(e.altKey ? "⌥" : "") + (e.shiftKey ? "⇧" : "") + key];
    if (mine) {
      e.preventDefault();
      mine();
    }
    return;
  }
  if (typing || e.altKey) return;
  if (open || draft) {
    if (e.key === "Escape") closeEditor();
    return;
  }
  const order = shown();
  const at = order.indexOf(selected);
  if (e.key === "ArrowDown" || e.key === "ArrowUp") {
    e.preventDefault();
    const next = order[Math.max(0, Math.min(order.length - 1, at < 0 ? 0 : at + (e.key === "ArrowDown" ? 1 : -1)))] ?? "";
    if (e.shiftKey) {
      anchor ||= selected || next;
      span(next);
    } else {
      picks.clear();
      selected = anchor = next;
    }
    draw();
  } else if (e.key === "Enter" && selected) {
    e.preventDefault();
    edit(selected);
  } else if (e.key === "Escape") {
    selected = "";
    picks.clear();
    draw();
  } else if (e.key === " ") {
    e.preventDefault();
    create();
  } else if ((e.key === "Backspace" || e.key === "Delete") && (selected || picks.size)) {
    const todos = chosen();
    selected = anchor = order.slice(at + 1).find((id) => !isPicked(id)) ?? order.slice(0, at).reverse().find((id) => !isPicked(id)) ?? "";
    picks.clear();
    if (list === "trash" || !todos.length) return draw();
    vanish(todos.map((t) => t.id)).then(() => run(Butler.remove(todos[0]!.kind, todos.map((t) => t.id))));
  } else if (e.key.length === 1) {
    e.preventDefault();
    openPalette(e.key);
  }
});

// The Edit menu's Undo and Redo: the typing in a field, or else the last change to the to-dos.
events.undo.on(async (what) => {
  const field = document.activeElement?.closest("input, textarea");
  if (field && !(field instanceof HTMLInputElement && ["checkbox", "date", "time", "number"].includes(field.type))) {
    document.execCommand(what);
    return;
  }
  await closeEditor(false);
  try {
    if (!(await Butler.undo(what === "redo"))) return;
  } catch (err) {
    fail(err);
  }
  refresh(true);
});

// A reminder clicked: its to-do, open.
events.reveal.on(async (id) => {
  const todo = (await Butler.list("all")).items.find((t) => t.id === id);
  if (todo) select(home(todo, data?.today ?? ""), todo.id);
});

if (quick) {
  document.body.classList.add("quick");
  create();
} else {
  if (localStorage.getItem("chat")) chat(true);
  refresh();
  welcome().catch(fail);
}
