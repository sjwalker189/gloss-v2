// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Runs the browser's side of gloss/ui/html, the script that html.serve
// puts in the page, without a browser:
//
//	node ui/tests/html/client.mjs path/to/todo-web
//
// It starts the program given (ui/bin/todo-web, built) on a free port,
// fetches its page, and gives the page's own script a document made
// here from the page's HTML: enough of the DOM for what the script
// uses, an EventSource that reads the server's event stream and holds
// it to the format (text/event-stream, data: lines, a blank line after
// each event), and fetch. Then it uses the page as a person would
// (types, submits, ticks, filters, deletes), and after each step waits
// for the document to show what the server's interface holds.
//
// It ends by stopping the server and starting another on the same port:
// the script must find its stream again and draw the page anew, in
// place, for a session the new server has never heard of.
//
// scripts/check-ui.sh runs it where node is installed. It exits 1,
// saying what was wrong, at the first thing that is; every wait has a
// limit.

import { spawn } from "node:child_process";
import http from "node:http";
import net from "node:net";

const program = process.argv[2];
if (!program) {
  console.error("usage: node client.mjs path/to/todo-web");
  process.exit(2);
}

function fail(msg) {
  throw new Error(msg);
}

// The DOM, as far as the script goes.

const VOID = new Set(["br", "hr", "img", "input", "link", "meta"]);

class Node {
  constructor(nodeType) {
    this.nodeType = nodeType;
    this.childNodes = [];
    this.parentNode = null;
  }
  remove() {
    if (this.parentNode) {
      const at = this.parentNode.childNodes.indexOf(this);
      this.parentNode.childNodes.splice(at, 1);
      this.parentNode = null;
    }
  }
  replaceWith(other) {
    const p = this.parentNode;
    if (!p) fail("replaceWith on a node that is in no document");
    other.remove();
    p.childNodes[p.childNodes.indexOf(this)] = other;
    other.parentNode = p;
    this.parentNode = null;
  }
  get textContent() {
    if (this.nodeType === 3) return this.data;
    if (this.nodeType === 8) return "";
    return this.childNodes.map((c) => c.textContent).join("");
  }
}

class Text extends Node {
  constructor(data) {
    super(3);
    this.data = data;
  }
}

class Comment extends Node {
  constructor(data) {
    super(8);
    this.data = data;
  }
}

class Element extends Node {
  constructor(tag) {
    super(1);
    this.tagName = tag.toUpperCase();
    this.attributes = new Map();
    this.listeners = new Map();
  }
  setAttribute(k, v) {
    this.attributes.set(k, String(v));
  }
  removeAttribute(k) {
    this.attributes.delete(k);
  }
  hasAttribute(k) {
    return this.attributes.has(k);
  }
  getAttribute(k) {
    return this.attributes.has(k) ? this.attributes.get(k) : null;
  }
  insertBefore(child, before) {
    if (!(child instanceof Node)) fail("insertBefore: the child is " + child + ": the script inserted a node it does not have");
    child.remove();
    if (before === null) {
      this.childNodes.push(child);
    } else {
      const at = this.childNodes.indexOf(before);
      if (at < 0) fail("insertBefore: the node to insert before is not a child of <" + this.tagName + ">");
      this.childNodes.splice(at, 0, child);
    }
    child.parentNode = this;
    return child;
  }
  replaceChildren() {
    for (const c of this.childNodes) c.parentNode = null;
    this.childNodes = [];
  }
  addEventListener(kind, f) {
    if (!this.listeners.has(kind)) this.listeners.set(kind, []);
    this.listeners.get(kind).push(f);
  }
  set innerHTML(html) {
    this.replaceChildren();
    parseInto(this, html);
  }
  // The elements below this one, this one first, that f accepts.
  all(f) {
    const out = f(this) ? [this] : [];
    for (const c of this.childNodes) if (c.nodeType === 1) out.push(...c.all(f));
    return out;
  }
}

function decode(s) {
  if (/&(?!amp;|lt;|gt;|quot;)/.test(s)) fail("the page has a character reference the server is not known to write, in " + JSON.stringify(s));
  return s.replaceAll("&lt;", "<").replaceAll("&gt;", ">").replaceAll("&quot;", '"').replaceAll("&amp;", "&");
}

// parseInto reads html, as html.serve writes it, into parent: elements
// with quoted or bare attributes, texts, comments. Anything else is an
// error: the page is the server's, and should be exactly this.
function parseInto(parent, html) {
  let i = 0;
  const stack = [parent];
  const top = () => stack[stack.length - 1];
  while (i < html.length) {
    if (html.startsWith("<!--", i)) {
      const end = html.indexOf("-->", i + 4);
      if (end < 0) fail("a comment that does not end");
      top().insertBefore(new Comment(html.slice(i + 4, end)), null);
      i = end + 3;
    } else if (html.startsWith("</", i)) {
      const end = html.indexOf(">", i);
      const tag = html.slice(i + 2, end);
      if (stack.length < 2 || top().tagName !== tag.toUpperCase()) fail("</" + tag + "> closes <" + top().tagName.toLowerCase() + ">");
      stack.pop();
      i = end + 1;
    } else if (html[i] === "<") {
      const m = /^<([a-zA-Z][a-zA-Z0-9-]*)((?:\s+[^\s=<>"]+(?:="[^"]*")?)*)\s*>/.exec(html.slice(i));
      if (!m) fail("not a tag: " + JSON.stringify(html.slice(i, i + 60)));
      const el = new Element(m[1]);
      for (const a of m[2].matchAll(/\s+([^\s=<>"]+)(?:="([^"]*)")?/g)) el.setAttribute(a[1], decode(a[2] ?? ""));
      // (A field's attributes are where its state starts.)
      if (el.hasAttribute("value")) el.value = el.getAttribute("value");
      if (el.hasAttribute("checked")) el.checked = true;
      top().insertBefore(el, null);
      i += m[0].length;
      if (!VOID.has(m[1].toLowerCase())) stack.push(el);
    } else {
      let end = html.indexOf("<", i);
      if (end < 0) end = html.length;
      const text = html.slice(i, end);
      if (text.includes(">")) fail("a > in text that is not escaped: " + JSON.stringify(text));
      top().insertBefore(new Text(decode(text)), null);
      i = end;
    }
  }
  if (stack.length !== 1) fail("<" + top().tagName.toLowerCase() + "> is not closed");
}

// The server.

function freePort() {
  return new Promise((resolve, reject) => {
    const s = net.createServer();
    s.on("error", reject);
    s.listen(0, "127.0.0.1", () => {
      const port = s.address().port;
      s.close(() => resolve(port));
    });
  });
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

// until waits for cond to hold, looking every few milliseconds, for at
// most limit.
async function until(what, cond, limit = 10000) {
  const end = Date.now() + limit;
  for (;;) {
    let last;
    try {
      last = await cond();
    } catch (e) {
      last = false;
      if (Date.now() >= end) throw e;
    }
    if (last) return last;
    if (Date.now() >= end) fail("waited " + limit / 1000 + "s for " + what + (typeof what.detail === "function" ? what.detail() : ""));
    await sleep(10);
  }
}

let server = null;
let serverLog = "";

async function startServer(port) {
  server = spawn(program, ["--port", String(port)], { stdio: ["ignore", "pipe", "pipe"] });
  server.stdout.on("data", (d) => (serverLog += d));
  server.stderr.on("data", (d) => (serverLog += d));
  let exited = false;
  server.on("exit", () => (exited = true));
  await until("the server to answer on port " + port, async () => {
    if (exited) fail("the server ended: " + serverLog);
    try {
      const r = await fetch("http://127.0.0.1:" + port + "/_gloss/event?s=none", { method: "POST", body: "{}" });
      await r.arrayBuffer();
      return true;
    } catch {
      return false;
    }
  });
}

function stopServer() {
  return new Promise((resolve) => {
    if (!server || server.exitCode !== null) return resolve();
    server.on("exit", resolve);
    server.kill("SIGKILL");
  });
}

// The page.

const streams = [];
let messages = 0;
let fired = 0; // events given to the script's listeners
const answers = []; // the status of each event it has posted

function makeEventSource(origin) {
  // An EventSource that reads a stream as the format says, and no more
  // loosely: https://html.spec.whatwg.org/multipage/server-sent-events.html
  return class EventSource {
    constructor(url) {
      this.url = url;
      this.closed = false;
      this.onmessage = null;
      this.onerror = null;
      streams.push(this);
      this.req = http.get(origin + url, { headers: { Accept: "text/event-stream" } }, (res) => {
        const type = res.headers["content-type"] || "";
        if (res.statusCode !== 200 || !type.startsWith("text/event-stream")) {
          this.problem = "the event stream answered " + res.statusCode + " " + type;
          res.resume();
          return this.error();
        }
        let buf = "";
        let data = [];
        let name = "";
        res.setEncoding("utf8");
        res.on("data", (chunk) => {
          buf += chunk;
          for (;;) {
            const nl = buf.indexOf("\n");
            if (nl < 0) break;
            const line = buf.slice(0, nl).replace(/\r$/, "");
            buf = buf.slice(nl + 1);
            if (line === "") {
              // The end of an event.
              if (data.length > 0 && (name === "" || name === "message") && !this.closed) {
                messages++;
                this.onmessage({ data: data.join("\n") });
              }
              data = [];
              name = "";
            } else if (line.startsWith(":")) {
              // A comment.
            } else {
              const colon = line.indexOf(":");
              const field = colon < 0 ? line : line.slice(0, colon);
              let value = colon < 0 ? "" : line.slice(colon + 1);
              if (value.startsWith(" ")) value = value.slice(1);
              if (field === "data") data.push(value);
              else if (field === "event") name = value;
              else if (field !== "id" && field !== "retry") this.problem = "the event stream has the line " + JSON.stringify(line);
            }
          }
        });
        res.on("end", () => this.error());
        res.on("error", () => this.error());
      });
      this.req.on("error", () => this.error());
    }
    error() {
      if (!this.closed && this.onerror) this.onerror({});
    }
    close() {
      this.closed = true;
      this.req.destroy();
    }
  };
}

async function main() {
  const port = await freePort();
  const origin = "http://127.0.0.1:" + port;
  await startServer(port);

  const res = await fetch(origin + "/");
  if (res.status !== 200 || !(res.headers.get("content-type") || "").startsWith("text/html")) {
    fail("the page answered " + res.status + " " + res.headers.get("content-type"));
  }
  const page = await res.text();
  const m = /<body><div id="gloss-root">([\s\S]*)<\/div><script data-session="([0-9a-f]+)">([\s\S]*)<\/script><\/body>/.exec(page);
  if (!m) fail("the page is not a root and the script:\n" + page.slice(0, 600));
  const [, rootHTML, session, script] = m;

  const root = new Element("div");
  root.setAttribute("id", "gloss-root");
  parseInto(root, rootHTML);

  const document = {
    currentScript: { dataset: { session } },
    getElementById: (id) => (id === "gloss-root" ? root : null),
    createElement: (tag) => new Element(tag),
    createTextNode: (data) => new Text(String(data)),
    createComment: (data) => new Comment(String(data)),
  };
  const pageFetch = (url, init) => {
    return fetch(origin + url, init).then(async (r) => {
      await r.arrayBuffer();
      answers.push(r.status);
      return r;
    });
  };
  const location = { pathname: "/", search: "" };
  // The script, as the browser runs it.
  new Function("document", "EventSource", "fetch", "location", "setTimeout", script)(
    document, makeEventSource(origin), pageFetch, location, setTimeout);

  // What a person does.
  const find = (what, f) => {
    const found = root.all(f);
    if (found.length === 0) fail("the page has no " + what + ":\n" + show(root));
    return found[0];
  };
  const fire = (el, kind, more = {}) => {
    const ls = el.listeners.get(kind) || [];
    if (ls.length === 0) fail("nothing listens for " + kind + " on <" + el.tagName.toLowerCase() + ">: the server's listeners did not reach the page\n" + show(root));
    const e = { target: el, currentTarget: el, prevented: false, preventDefault() { this.prevented = true; }, ...more };
    for (const l of ls) l(e);
    fired += ls.length;
    return e;
  };
  const items = () => root.all((e) => e.tagName === "LI").map((li) => (li.getAttribute("class") === "done" ? "[x] " : "[ ] ") + li.all((e) => e.tagName === "SPAN")[0].textContent);
  const shows = async (what, cond) => {
    const w = new String(what);
    w.detail = () => "; the page:\n" + show(root) + (streams.at(-1).problem ? "\n" + streams.at(-1).problem : "");
    await until(w, cond);
    for (const s of streams) if (s.problem) fail(s.problem);
  };
  // posted waits until the script has posted every event so far.
  const posted = async () => {
    await until("the script to post its events (" + answers.length + " of " + fired + " posted)", () => answers.length === fired);
    for (const status of answers) if (status !== 204) fail("posting an event answered " + status);
  };

  // The page as the server drew it, before the script has done a thing.
  if (!root.textContent.includes("Nothing to do.")) fail("the page as served:\n" + show(root));
  // Hydration: the server's listeners reach the page's own nodes.
  const form = find("form", (e) => e.tagName === "FORM");
  const field = find("text field", (e) => e.tagName === "INPUT" && e.hasAttribute("placeholder"));
  await shows("the form to listen for submit", () => (form.listeners.get("submit") || []).length === 1 && (field.listeners.get("input") || []).length === 1);
  const before = show(root);

  const add = async (title) => {
    field.value = title;
    fire(field, "input");
    const e = fire(form, "submit");
    if (!e.prevented) fail("the script lets the browser submit the form");
    await posted();
  };
  await add("milk");
  await shows("milk in the list", () => items().join() === "[ ] milk" && root.textContent.includes("1 left"));
  if (root.textContent.includes("Nothing to do.")) fail("the empty list's text is still there:\n" + show(root));
  await shows("the field to be emptied by the server", () => field.value === "");
  await add("eggs");
  await add("tea & <cake>");
  await shows("three items", () => items().join() === "[ ] milk,[ ] eggs,[ ] tea & <cake>" && root.textContent.includes("3 left"));

  // Tick the second.
  const boxes = () => root.all((e) => e.tagName === "INPUT" && e.getAttribute("type") === "checkbox");
  boxes()[1].checked = true;
  fire(boxes()[1], "change");
  await posted();
  await shows("eggs done", () => items().join() === "[ ] milk,[x] eggs,[ ] tea & <cake>" && root.textContent.includes("2 left"));

  // Filter, and back.
  const button = (label) => find("button " + label, (e) => e.tagName === "BUTTON" && e.textContent === label);
  fire(button("Active"), "click");
  await posted();
  await shows("the active items alone", () => items().join() === "[ ] milk,[ ] tea & <cake>" && button("Active").getAttribute("class") === "on");
  fire(button("Done"), "click");
  await posted();
  await shows("the done item alone", () => items().join() === "[x] eggs" && boxes().length === 1 && boxes()[0].checked === true);
  fire(button("All"), "click");
  await posted();
  await shows("every item again", () => items().join() === "[ ] milk,[x] eggs,[ ] tea & <cake>");

  // Delete the first.
  fire(find("delete button", (e) => e.getAttribute("class") === "delete"), "click");
  await posted();
  await shows("milk gone", () => items().join() === "[x] eggs,[ ] tea & <cake>" && root.textContent.includes("1 left"));
  if (streams.length !== 1) fail("the script opened " + streams.length + " event streams for one page");
  const sent = messages;

  // The server goes away and another comes: the script finds it, and
  // the page is drawn anew for a session the server does not know.
  await stopServer();
  await startServer(port);
  await shows("the page drawn anew by the new server", () => streams.length > 1 && items().length === 0 && root.textContent.includes("Nothing to do.") && messages > sent);
  // (A field's value is an attribute in the page as served, and its
  // state alone when the script makes the field.)
  const same = (html) => html.replaceAll(/ *<!--[^>]*-->\n/g, "").replaceAll(/<input value /g, "<input ");
  if (same(show(root)) !== same(before)) {
    fail("the page drawn anew is not the page as first served:\n" + show(root) + "\nfirst:\n" + before);
  }
  // It is a new document: its nodes listen, and the old ones are gone.
  const form2 = find("form", (e) => e.tagName === "FORM");
  const field2 = find("text field", (e) => e.tagName === "INPUT" && e.hasAttribute("placeholder"));
  if (form2 === form) fail("the form is the old page's");
  field2.value = "again";
  fire(field2, "input");
  fire(form2, "submit");
  await posted();
  await shows("an item added on the new server", () => items().join() === "[ ] again");

  for (const s of streams) s.close();
  await stopServer();
  console.log("client.mjs: the page's script kept the document in step with the server: " + messages + " batches of operations over " + streams.length + " streams");
}

// show writes the document as HTML, for a failure's message.
function show(n, depth = 0) {
  const pad = "  ".repeat(depth);
  if (n.nodeType === 3) return pad + JSON.stringify(n.data) + "\n";
  if (n.nodeType === 8) return pad + "<!--" + n.data + "-->\n";
  let attrs = "";
  for (const [k, v] of n.attributes) attrs += " " + k + (v === "" ? "" : '="' + v + '"');
  if (n.value !== undefined) attrs += " .value=" + JSON.stringify(n.value);
  if (n.checked !== undefined) attrs += " .checked=" + n.checked;
  return pad + "<" + n.tagName.toLowerCase() + attrs + ">\n" + n.childNodes.map((c) => show(c, depth + 1)).join("");
}

main().then(
  () => process.exit(0),
  async (e) => {
    console.error("client.mjs: FAILED: " + e.message);
    if (serverLog) console.error("the server said:\n" + serverLog);
    await stopServer();
    process.exit(1);
  },
);
