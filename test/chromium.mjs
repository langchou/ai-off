// Starts a real Chromium browser and asks chrome://policy what it makes of the
// policies on this computer.
//
//   node test/chromium.mjs <browser binary> <app id> on|off
//
// "off" expects every switch in apps/<id>.json to be active without an error.
// "on" expects none of them.
import { spawn } from "node:child_process";
import { mkdtempSync, readFileSync, existsSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const [binary, id, expected] = process.argv.slice(2);
const app = JSON.parse(readFileSync(new URL(`../apps/${id}.json`, import.meta.url)));
const dir = mkdtempSync(join(tmpdir(), "ai-off-"));
const browser = spawn(binary, ["--headless=new", "--no-first-run", "--no-sandbox", "--disable-gpu", "--lang=en-US",
  "--remote-debugging-port=0", `--user-data-dir=${dir}`, "about:blank"], { stdio: "ignore" });
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

async function until(what, f) {
  for (let i = 0; i < 80; i++) {
    const v = await f().catch(() => null);
    if (v) return v;
    await sleep(250);
  }
  throw new Error(`timed out: ${what}`);
}

// Every policy that has a value, as the policy page itself holds it.
const read = `(() => {
  const rows = [];
  const walk = (root) => {
    for (const e of root.querySelectorAll("*")) {
      if (e.localName === "policy-row" && e.policy?.name) {
        const { name, value, error, warning, level } = e.policy;
        // Chrome gives the level as a number: 0 is recommended, 1 is mandatory.
        rows.push({ name, value, error, warning, level: level === 1 ? "mandatory" : level });
      }
      if (e.shadowRoot) walk(e.shadowRoot);
    }
  };
  walk(document);
  // Edge has a page of its own, with a plain table.
  for (const e of document.querySelectorAll("#chrome-table > .entry")) {
    const [name, value, , , level, status] = [...e.children].map((c) => c.textContent.trim());
    if (/^[A-Z][A-Za-z0-9]+$/.test(name)) {
      rows.push({ name, value, level: level?.toLowerCase(), error: status === "OK" ? undefined : status });
    }
  }
  const loaded = rows.length > 0 || !!document.querySelector("#no-policies");
  return { rows, loaded, version: navigator.userAgent.match(/Chrome\\/(\\d+)/)?.[1] };
})()`;

let failed = false;
try {
  const portFile = join(dir, "DevToolsActivePort");
  const port = await until("browser start", async () => existsSync(portFile) && readFileSync(portFile, "utf8").split("\n")[0]);
  const page = await until("browser tab", async () =>
    (await (await fetch(`http://127.0.0.1:${port}/json/list`)).json()).find((t) => t.type === "page"));
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((r, e) => { ws.onopen = r; ws.onerror = e; });
  let n = 0;
  const send = (method, params) => new Promise((resolve) => {
    const id = ++n;
    ws.addEventListener("message", function done(m) {
      const d = JSON.parse(m.data);
      if (d.id !== id) return;
      ws.removeEventListener("message", done);
      resolve(d.result);
    });
    ws.send(JSON.stringify({ id, method, params }));
  });
  const evaluate = async (expression) => (await send("Runtime.evaluate", { expression, returnByValue: true }))?.result?.value;
  await send("Page.navigate", { url: "chrome://policy" });
  await until("policy page to load", () => evaluate(`location.host === "policy" && document.readyState === "complete"`));
  await sleep(1000);
  const { rows, version, loaded } = await evaluate(read);
  if (!loaded) throw new Error("can't read the policy page");
  const active = new Map(rows.filter((r) => r.value !== undefined && r.value !== "").map((r) => [r.name, r]));
  console.log(`${app.name} ${version}: ${active.size} policies set`);
  if (process.env.DEBUG) console.log(JSON.stringify([...active.values()], null, 1));
  for (const s of app.switches) {
    const row = active.get(s.key);
    let ok, note;
    if (expected === "on") {
      ok = !row;
      note = row ? `still set to ${row.value}` : "not set";
    } else {
      ok = !!row && String(row.value) === String(s.value) && !row.error && row.level === "mandatory";
      note = row ? `= ${row.value}, ${row.level}${row.error ? `, error: ${row.error}` : ""}${row.warning ? `, warning: ${row.warning}` : ""}` : "missing";
    }
    if (!ok) failed = true;
    console.log(`  ${ok ? "ok  " : "FAIL"} ${s.key} ${note}`);
  }
  ws.close();
} catch (e) {
  console.error(e);
  failed = true;
} finally {
  browser.kill();
  await sleep(500);
  try { rmSync(dir, { recursive: true, force: true, maxRetries: 5, retryDelay: 300 }); } catch {}
}
process.exit(failed ? 1 : 0);
