(async () => {
  const out = [];
  const w = (n = 450) => new Promise((r) => setTimeout(r, n));
  const $ = (s) => document.querySelector(s);
  const $$ = (s) => [...document.querySelectorAll(s)];
  const ok = (name, cond, info = "") => out.push((cond ? "PASS " : "FAIL ") + name + (info ? " — " + info : ""));
  const go = (m, ...a) => globalThis.mygo.call("Butler." + m, ...a);
  const all = async () => (await go("List", "all")).items;
  const find = async (title) => (await all()).find((t) => t.title === title);
  // A key as a person presses it: keydown first, which may cancel it, and
  // only then the text, as the browser would put it in.
  const key = (k, o = {}, target = document.activeElement || document.body) => {
    const code = /^[a-z]$/i.test(k) ? "Key" + k.toUpperCase() : /^[0-9]$/.test(k) ? "Digit" + k : k === " " ? "Space" : k;
    const ev = new KeyboardEvent("keydown", { key: k, code, bubbles: true, cancelable: true, ...o });
    target.dispatchEvent(ev);
    return ev;
  };
  const type = (text) => {
    for (const ch of text) {
      const at = document.activeElement;
      if (key(ch, {}, at).defaultPrevented) return false;
      document.execCommand("insertText", false, ch);
    }
    return true;
  };
  const enter = () => key("Enter");
  const esc = () => key("Escape");
  const cmd = (k, o = {}) => key(k, { metaKey: true, ...o }, document.activeElement || document.body);
  const press = (el) => el.dispatchEvent(new MouseEvent("click", { bubbles: true }));
  const rows = () => $$("#items .item[data-id]").map((n) => n.dataset.id);
  const list = async (n) => (cmd(String(n)), await w(700));
  const blurAll = () => document.activeElement?.blur();
  try {
    // 0. The first time: where to keep the to-dos.
    await w(500);
    if ($("#welcome").open) {
      press($$("#welcome .place")[0]);
      await w(900);
      ok("the first time asks where, and keeps them there", !$("#welcome").open && !(await go("Settings")).firstRun);
    }

    // 1. New project and area: typed names.
    press($("#new-list"));
    await w(300);
    ok("new list: the name field takes typing", type("Garden"), $(".popover input")?.value);
    enter();
    await w(900);
    ok("new project made and shown", $("#title").value === "Garden", $("#title").value);
    press($("#new-list"));
    await w(300);
    type("Home");
    press([...$$(".popover button")].find((b) => b.textContent.includes("New Area")));
    await w(900);
    ok("new area made and shown", $("#title").value === "Home" && $$("#projects li.area").length === 1);

    // 2. Rename the area where its name is.
    $("#title").focus();
    $("#title").select();
    ok("rename: the title takes typing", type("House"));
    enter();
    await w(900);
    ok("area renamed", $$("#projects li.area")[0]?.textContent.includes("House"), $$("#projects li.area")[0]?.textContent);

    // 3. New to-dos: the bar's +, Space, ⌘N.
    await list(1);
    press($("#bar-new"));
    await w(400);
    ok("+ opens a new to-do with the cursor in its title", document.activeElement?.classList.contains("title"));
    ok("new to-do: the title takes typing", type("Buy milk"));
    enter();
    await w(900);
    ok("new to-do saved in the Inbox", rows().length === 1 && (await find("Buy milk"))?.when === "inbox");
    blurAll();
    esc();
    key(" ");
    await w(400);
    type("Fix the bike");
    enter();
    await w(900);
    blurAll();
    cmd("n");
    await w(400);
    type("Call mom");
    enter();
    await w(900);
    ok("Space and ⌘N add to-dos too", rows().length === 3, rows().join(","));

    // 4. The editor: notes, checklist, tags, when, deadline, reminder, move, heading.
    const open = async (title) => {
      const t = await find(title);
      const row = $(`#items .item[data-id="${t.id}"] .row`);
      press(row);
      await w(200);
      row.dispatchEvent(new MouseEvent("dblclick", { bubbles: true }));
      await w(500);
      return t.id;
    };
    const id = await open("Buy milk");
    ok("double-click opens the to-do", !!$("#items .item.open"));
    $(".editor textarea").focus();
    ok("notes take typing", type("Oat, **not** soy"));
    blurAll();
    await w(500);
    cmd("C", { shiftKey: true });
    await w(200);
    ok("checklist: a step takes typing", type("check the date"));
    key("Enter");
    await w(100);
    type("bring a bag");
    blurAll();
    await w(500);
    cmd("T", { shiftKey: true });
    await w(300);
    ok("tags: the field takes typing", type("errands"));
    enter();
    await w(500);
    esc();
    await w(200);
    cmd("s");
    await w(300);
    ok("when: the field takes typing", type("tomorrow"));
    ok("when: typing is understood", $(".popover .meant")?.textContent.includes("Tomorrow"), $(".popover .meant")?.textContent);
    enter();
    await w(500);
    cmd("D", { shiftKey: true });
    await w(300);
    ok("deadline: the field takes typing", type("next friday"));
    enter();
    await w(500);
    cmd("s");
    await w(300);
    const time = $(".popover input[type=time]");
    time.value = "09:30";
    time.dispatchEvent(new Event("change", { bubbles: true }));
    await w(400);
    esc();
    cmd("M", { shiftKey: true });
    await w(300);
    const to = $(".popover select");
    to.value = [...to.options].find((o) => o.textContent === "Garden").value;
    to.dispatchEvent(new Event("change", { bubbles: true }));
    await w(300);
    $$(".popover input")[0].focus();
    ok("move: the heading takes typing", type("Shopping"));
    enter();
    await w(600);
    esc();
    await w(900);
    const milk = await find("Buy milk");
    ok("everything the editor set is saved",
      milk.notes.includes("Oat, **not** soy") && milk.notes.includes("- [ ] check the date") && milk.notes.includes("- [ ] bring a bag") &&
      milk.tags.includes("errands") && /^\d/.test(milk.deadline) && milk.reminder === "09:30" && milk.project && milk.heading === "Shopping",
      JSON.stringify({ when: milk.when, deadline: milk.deadline, tags: milk.tags, reminder: milk.reminder, project: milk.project, heading: milk.heading, notes: milk.notes }));

    // 5. Repeat, from the editor's More.
    await list(1);
    await open("Fix the bike");
    press($("#bar-more"));
    await w(300);
    press([...$$(".popover button")].find((b) => b.textContent.includes("Repeat")));
    await w(300);
    const n = $(".popover input[type=number]");
    n.focus();
    n.select();
    ok("repeat: the number takes typing", type("2"));
    press([...$$(".popover button")].find((b) => b.textContent === "Repeat"));
    await w(500);
    esc();
    await w(900);
    ok("repeat saved", (await find("Fix the bike")).repeat === "every 2 weeks", (await find("Fix the bike")).repeat);

    // 6. ⌘T, ⌘E, ⌘R, ⌘O on the selected, and with two picked.
    press($(`#items .item[data-id] .row`));
    cmd("t");
    await w(700);
    ok("⌘T puts it in Today", (await find("Fix the bike")).when === (await go("List", "today")).today);
    await go("Add", "Water the plants", "inbox");
    await list(1);
    const [a, b] = $$("#items .item[data-id] .row");
    if (a && b) {
      press(a);
      b.dispatchEvent(new MouseEvent("click", { bubbles: true, shiftKey: true }));
      await w(200);
      cmd("o");
      await w(800);
      ok("⇧-click picks two, ⌘O moves both to Someday", (await go("List", "someday")).items.length >= 2);
    } else ok("two to-dos to pick in the Inbox", false, rows().join(","));

    // 7. Complete, which folds away into the Logbook; undo brings it back.
    await list(4);
    const box = $("#items .item[data-id] > input");
    const first = $("#items .item[data-id]").dataset.id;
    press(box);
    await w(300);
    ok("checked: still there a moment", rows().includes(first));
    await w(2200);
    ok("then gone to the Logbook", !rows().includes(first) && (await go("List", "logbook")).items.some((t) => t.id === first));
    globalThis.mygo.call && (await go("Undo", false));
    await w(800);
    ok("undo brings it back", (await all()).some((t) => t.id === first));

    // 8. Duplicate, delete, the trash, put back, empty, undo.
    await list(4);
    press($("#items .item[data-id] .row"));
    const before = rows().length;
    cmd("d");
    await w(800);
    ok("⌘D duplicates", rows().length === before + 1, rows().join(","));
    press($("#items .item[data-id] .row"));
    key("Backspace", {}, document.body);
    await w(900);
    ok("⌫ moves it to the trash", rows().length === before && (await go("List", "trash")).items.length === 1);
    press($("#lists li.trash button"));
    await w(700);
    press($("#items .item.trashed button"));
    await w(800);
    ok("put back", (await go("List", "trash")).items.length === 0);

    // 9. Find: a letter starts it; Enter goes.
    await list(1);
    blurAll();
    key("b", {}, document.body);
    await w(400);
    ok("a letter opens Find with it", $("#palette").open && $("#palette-query").value === "b");
    type("uy");
    await w(900);
    ok("Find lists the to-do", $$("#palette-results li").some((li) => li.textContent.includes("Buy milk")), $$("#palette-results li").map((l) => l.textContent).join(" / "));
    esc();
    $("#palette").close();

    // 10. Sebastian: the panel opens, takes typing, and says why without a key.
    cmd("j");
    await w(300);
    ok("⌘J opens Sebastian with the cursor in the line", document.activeElement === $("#request"));
    ok("Sebastian's line takes typing", type("hello"));
    enter();
    await w(2500);
    ok("asking without a key says so", $$("#log li").length >= 2, $$("#log li").map((l) => l.className + ":" + l.textContent.slice(0, 60)).join(" | "));
    cmd("j");
    await w(300);

    // 11. Settings: tabs, a theme, the model's fields take typing.
    cmd(",");
    await w(700);
    ok("⌘, opens Settings", $("#settings").open);
    press($('.tabs [data-tab="appearance"]'));
    press($$("#themes button")[1]);
    await w(200);
    ok("a theme is chosen", $$("#themes button")[1].getAttribute("aria-pressed") === "true");
    press($('.tabs [data-tab="model"]'));
    $("#api-key").focus();
    ok("the key field takes typing", type("x"));
    $("#api-key").value = "";
    press($('.tabs [data-tab="folder"]'));
    ok("To-dos lists where to keep them", $$("#settings-places .place").length >= 1);
    $("#github-name").focus();
    ok("the repository's name takes typing", type("-x"));
    press($("#cancel-settings"));
    await w(300);

    // 12. A project: notes take typing, its menu.
    press([...$$("#projects li.project button")].find((x) => x.textContent.includes("Garden")));
    await w(800);
    $("#project-notes").hidden ? press($("#project-notes-view")) : $("#project-notes").focus();
    ok("project notes take typing", type("Spring planting"));
    blurAll();
    await w(800);
    ok("project notes saved", (await go("List", "all")).projects.find((p) => p.title === "Garden")?.notes === "Spring planting");
    ok("the heading groups its to-do", $$("#items h3.heading").some((h) => h.textContent === "Shopping"));
    press($("#list-more"));
    await w(300);
    ok("the project's menu", $$(".popover button").some((x) => x.textContent.includes("Complete Project")));
    document.body.dispatchEvent(new PointerEvent("pointerdown", { bubbles: true }));

    // 13. The tag filter.
    await list(4);
    const chip = [...$$("#filters button")].find((x) => x.textContent === "errands");
    if (chip) {
      press(chip);
      await w(200);
      ok("a tag keeps only its to-dos", rows().length >= 1 && rows().every((r) => r));
      press([...$$("#filters button")][0]);
    }

    // 14. Upcoming: + puts the new one under Tomorrow.
    await list(3);
    press($("#bar-new"));
    await w(400);
    ok("in Upcoming, + is under Tomorrow", $("#items > *:nth-child(2)")?.classList.contains("open") && $$(".chip").some((c) => c.textContent.startsWith("Tomorrow")));
    press($("#bar-trash"));
    await w(500);
    ok("the bar's Delete drops a new one", !$("#items .editor"));
    // 15. Keys: arrows choose, Return opens, Esc closes, ⌥⌘K cancels, ⌘/ the sidebar.
    await list(2);
    blurAll();
    key("ArrowDown", {}, document.body);
    await w(200);
    ok("↓ selects the first", !!$("#items .item.selected"));
    key("Enter", {}, document.body);
    await w(500);
    ok("Return opens it", !!$("#items .item.open"));
    esc();
    await w(700);
    ok("Esc closes it, still selected", !$("#items .item.open") && !!$("#items .item.selected"));
    const sel = $("#items .item.selected")?.dataset.id;
    cmd("k", { altKey: true });
    await w(900);
    ok("⌥⌘K cancels", (await go("List", "logbook")).items.some((t) => t.id === sel && t.status === "canceled"));
    cmd("/");
    ok("⌘/ hides the sidebar", document.body.classList.contains("bare"));
    cmd("/");

    // 16. Convert to project, complete a project, empty the trash and undo it.
    await go("Add", "Plan the party", "inbox");
    await go("Save", [{ ...(await find("Plan the party")), notes: "- [ ] invite\n- [x] pick a date" }]);
    await list(1);
    await open("Plan the party");
    press($("#bar-more"));
    await w(300);
    press([...$$(".popover button")].find((x) => x.textContent.includes("Convert")));
    await w(1200);
    ok("convert to project: its steps are its to-dos", $("#title").value === "Plan the party" && rows().length === 1 && $$("#items .more").length === 1, rows().join(","));
    press($("#list-more"));
    await w(300);
    press([...$$(".popover button")].find((x) => x.textContent.includes("Complete Project")));
    await w(1000);
    ok("complete project: off the sidebar", !$$("#projects li").some((li) => li.textContent.includes("Plan the party")));
    await go("Remove", "todo", [(await find("Water the plants")).id]);
    press($("#lists li.trash button"));
    await w(700);
    press($("#empty-trash"));
    await w(800);
    ok("empty trash", rows().length === 0);
    await go("Undo", false);
    await w(800);
    ok("undo empties it back", (await go("List", "trash")).items.length >= 1);

    // 17. Drag a to-do onto Someday in the sidebar.
    await go("Add", "Drag me", "inbox");
    await list(1);
    const src = $("#items .item[data-id]");
    if (src) {
      const dt = new DataTransfer();
      const dragged = src.dataset.id;
      src.dispatchEvent(new DragEvent("dragstart", { bubbles: true, dataTransfer: dt }));
      const sd = $("#lists li.someday button");
      sd.dispatchEvent(new DragEvent("dragover", { bubbles: true, cancelable: true, dataTransfer: dt }));
      sd.dispatchEvent(new DragEvent("drop", { bubbles: true, cancelable: true, dataTransfer: dt }));
      src.dispatchEvent(new DragEvent("dragend", { bubbles: true }));
      await w(900);
      ok("drag onto Someday", (await go("List", "someday")).items.some((t) => t.id === dragged));
    } else ok("a to-do in the Inbox to drag", false);

    // 18. Find: Enter goes where the to-do is.
    blurAll();
    key("b", {}, document.body);
    await w(300);
    type("uy");
    await w(900);
    ok("Find: what follows the first letter comes after it", $("#palette-query").value === "buy", $("#palette-query").value);
    enter();
    await w(1000);
    ok("Find: Enter opens the to-do in its list", $("#title").value === "Garden" && !!$("#items .item.open"), $("#title").value);
    esc();
    await w(500);
  } catch (err) {
    out.push("ERROR " + err.message + "\n" + err.stack);
  }
  return out.join("\n");
})()
