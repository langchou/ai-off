// Starts a real Firefox and asks it what it makes of the policies on this
// computer.
//
//   node test/firefox.mjs <firefox binary> on|off
import { spawn } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { connect } from "node:net";
import { tmpdir } from "node:os";
import { join } from "node:path";

const [binary, expected] = process.argv.slice(2);
const dir = mkdtempSync(join(tmpdir(), "ai-off-"));
const port = 20000 + Math.floor(Math.random() * 20000);
writeFileSync(join(dir, "user.js"), `user_pref("marionette.port", ${port});\n`);
const browser = spawn(binary, ["--headless", "--marionette", "--no-remote", "--profile", dir],
  { stdio: "ignore", env: { ...process.env, MOZ_REMOTE_ALLOW_SYSTEM_ACCESS: "1" } });
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

// Marionette sends "<length>:<json>" both ways.
async function open() {
  for (let i = 0; i < 120; i++) {
    const socket = connect(port, "127.0.0.1");
    const ok = await new Promise((r) => { socket.once("connect", () => r(true)); socket.once("error", () => r(false)); });
    if (ok) return socket;
    await sleep(250);
  }
  throw new Error("Firefox did not start");
}

let failed = false;
try {
  const socket = await open();
  let buffer = Buffer.alloc(0);
  const waiting = new Map();
  socket.on("data", (d) => {
    buffer = Buffer.concat([buffer, d]);
    for (;;) {
      const colon = buffer.indexOf(":");
      if (colon < 0) return;
      const end = colon + 1 + Number(buffer.subarray(0, colon));
      if (buffer.length < end) return;
      const message = JSON.parse(buffer.subarray(colon + 1, end));
      buffer = buffer.subarray(end);
      if (Array.isArray(message)) waiting.get(message[1])?.(message);
    }
  });
  let n = 0;
  const send = (name, params) => new Promise((resolve, reject) => {
    const text = JSON.stringify([0, ++n, name, params]);
    waiting.set(n, ([, , error, result]) => (error ? reject(new Error(`${name}: ${error.message}`)) : resolve(result)));
    socket.write(`${Buffer.byteLength(text)}:${text}`);
  });
  await send("WebDriver:NewSession", {});
  await send("Marionette:SetContext", { value: "chrome" });
  const { value } = await send("WebDriver:ExecuteScript", {
    script: `const pref = (n) => Services.prefs.getPrefType(n) === Services.prefs.PREF_STRING ? Services.prefs.getStringPref(n) : null;
      return {
        version: Services.appinfo.version,
        policies: Services.policies.getActivePolicies() ?? {},
        chatbot: pref("browser.ai.control.sidebarChatbot"),
        default: pref("browser.ai.control.default"),
        translations: pref("browser.ai.control.translations"),
      };`, args: [] });
  console.log(`Firefox ${value.version}: ${JSON.stringify(value)}`);
  const active = value.policies.AIControls;
  const ok = expected === "off"
    ? active?.Default?.Value === "blocked" && active?.Translations?.Value === "available"
    : !active;
  console.log(`  ${ok ? "ok  " : "FAIL"} AIControls ${JSON.stringify(active)}`);
  failed = !ok;
  socket.destroy();
} catch (e) {
  console.error(e);
  failed = true;
} finally {
  browser.kill();
  await sleep(1000);
  try { rmSync(dir, { recursive: true, force: true, maxRetries: 5, retryDelay: 300 }); } catch {}
}
process.exit(failed ? 1 : 0);
