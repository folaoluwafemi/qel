var background = (function() {
  "use strict";
  var _a, _b, _c;
  function defineBackground(arg) {
    if (arg == null || typeof arg === "function") return { main: arg };
    return arg;
  }
  var MatchPattern = (_a = class {
    /**
    * Parse a match pattern string. If it is invalid, the constructor will throw an
    * `InvalidMatchPattern` error.
    *
    * @param matchPattern The match pattern to parse.
    */
    constructor(matchPattern) {
      if (matchPattern === "<all_urls>") {
        this.isAllUrls = true;
        this.protocolMatches = [..._a.PROTOCOLS];
        this.hostnameMatch = "*";
        this.pathnameMatch = "*";
      } else {
        const groups = /(.*):\/\/(.*?)(\/.*)/.exec(matchPattern);
        if (groups == null) throw new InvalidMatchPattern(matchPattern, "Incorrect format");
        const [_, protocol, hostname, pathname] = groups;
        validateProtocol(matchPattern, protocol);
        validateHostname(matchPattern, hostname);
        this.protocolMatches = protocol === "*" ? ["http", "https"] : [protocol];
        this.hostnameMatch = hostname;
        this.pathnameMatch = pathname;
      }
    }
    /** Check if a URL is included in a pattern. */
    includes(url) {
      const u = typeof url === "string" ? new URL(url) : url instanceof Location ? new URL(url.href) : url;
      if (this.isAllUrls) return !this.isUnknownProtocol(u);
      return !!this.protocolMatches.find((protocol) => {
        if (protocol === "http") return this.isHttpMatch(u);
        if (protocol === "https") return this.isHttpsMatch(u);
        if (protocol === "file") return this.isFileMatch(u);
        if (protocol === "ftp") return this.isFtpMatch(u);
        if (protocol === "urn") return this.isUrnMatch(u);
      });
    }
    isHttpMatch(url) {
      return url.protocol === "http:" && this.isHostPathMatch(url);
    }
    isHttpsMatch(url) {
      return url.protocol === "https:" && this.isHostPathMatch(url);
    }
    isHostPathMatch(url) {
      if (!this.hostnameMatch || !this.pathnameMatch) return false;
      const hostnameMatchRegexs = [this.convertPatternToRegex(this.hostnameMatch), this.convertPatternToRegex(this.hostnameMatch.replace(/^\*\./, ""))];
      const pathnameMatchRegex = this.convertPatternToRegex(this.pathnameMatch);
      return !!hostnameMatchRegexs.find((regex) => regex.test(url.hostname)) && pathnameMatchRegex.test(url.pathname);
    }
    isUnknownProtocol(url) {
      return !this.protocolMatches.includes(url.protocol.slice(0, -1));
    }
    isPathMatch(url) {
      if (!this.pathnameMatch) return false;
      return this.convertPatternToRegex(this.pathnameMatch).test(url.pathname);
    }
    isFileMatch(url) {
      return url.protocol === "file:" && this.isPathMatch(url);
    }
    isFtpMatch(_url) {
      throw Error("Not implemented: ftp:// pattern matching. Open a PR to add support");
    }
    isUrnMatch(_url) {
      throw Error("Not implemented: urn:// pattern matching. Open a PR to add support");
    }
    convertPatternToRegex(pattern) {
      const starsReplaced = this.escapeForRegex(pattern).replace(/\\\*/g, ".*");
      return RegExp(`^${starsReplaced}$`);
    }
    escapeForRegex(string) {
      return string.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
    }
  }, _a.PROTOCOLS = [
    "http",
    "https",
    "file",
    "ftp",
    "urn",
    "ws",
    "wss"
  ], _a);
  var InvalidMatchPattern = class extends Error {
    constructor(matchPattern, reason) {
      super(`Invalid match pattern "${matchPattern}": ${reason}`);
    }
  };
  function validateProtocol(matchPattern, protocol) {
    if (!MatchPattern.PROTOCOLS.includes(protocol) && protocol !== "*") throw new InvalidMatchPattern(matchPattern, `${protocol} not a valid protocol (${MatchPattern.PROTOCOLS.join(", ")})`);
  }
  function validateHostname(matchPattern, hostname) {
    if (hostname.includes(":")) throw new InvalidMatchPattern(matchPattern, `Hostname cannot include a port`);
    if (hostname.includes("*") && hostname.length > 1 && !hostname.startsWith("*.")) throw new InvalidMatchPattern(matchPattern, `If using a wildcard (*), it must go at the start of the hostname`);
  }
  const API_URL = "https://qel-api.folabuilds.com";
  const KEY = "qel_api_key";
  async function getKey() {
    const stored = await chrome.storage.local.get(KEY);
    return stored[KEY] ?? "";
  }
  class NeedsKeyError extends Error {
    constructor() {
      super("Add your access key first");
    }
  }
  async function capture(item) {
    const key = await getKey();
    if (!key) throw new NeedsKeyError();
    const res = await fetch(`${API_URL}/api/v1/vault/objects`, {
      method: "POST",
      headers: { "Content-Type": "application/json", Authorization: `Bearer ${key}` },
      body: JSON.stringify({ origin_surface: "extension", recorded_at: (/* @__PURE__ */ new Date()).toISOString(), ...item })
    });
    if (res.status === 401) {
      await chrome.storage.local.remove(KEY);
      throw new NeedsKeyError();
    }
    if (!res.ok) {
      const body = await res.json().catch(() => null);
      throw new Error((body == null ? void 0 : body.error) ?? `Qel returned ${res.status}`);
    }
    return await res.json();
  }
  background;
  const definition = defineBackground(() => {
    chrome.runtime.onInstalled.addListener(() => {
      chrome.contextMenus.removeAll(() => {
        chrome.contextMenus.create({ id: "qel-save-page", title: "Save page to Qel", contexts: ["page"] });
        chrome.contextMenus.create({ id: "qel-save-link", title: "Save link to Qel", contexts: ["link"] });
        chrome.contextMenus.create({ id: "qel-save-selection", title: "Save selection to Qel", contexts: ["selection"] });
        chrome.contextMenus.create({ id: "qel-save-image", title: "Save image to Qel", contexts: ["image"] });
      });
    });
    chrome.contextMenus.onClicked.addListener((info, tab) => {
      const page = { page_url: tab == null ? void 0 : tab.url, page_title: tab == null ? void 0 : tab.title };
      switch (info.menuItemId) {
        case "qel-save-selection":
          if (info.selectionText) void save({ modality: "note", title: tab == null ? void 0 : tab.title, raw_text: info.selectionText, source_url: tab == null ? void 0 : tab.url }, tab == null ? void 0 : tab.id);
          return;
        case "qel-save-image":
          if (info.srcUrl) void save({ modality: "image", title: tab == null ? void 0 : tab.title, source_url: info.srcUrl, metadata: page }, tab == null ? void 0 : tab.id);
          return;
        case "qel-save-link":
          if (info.linkUrl) void save({ source_url: info.linkUrl, metadata: page }, tab == null ? void 0 : tab.id);
          return;
        default:
          if (tab == null ? void 0 : tab.url) void save({ title: tab.title, source_url: tab.url }, tab.id);
      }
    });
    chrome.commands.onCommand.addListener(async (command) => {
      if (command !== "capture_page") return;
      const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
      if (tab == null ? void 0 : tab.url) void save({ title: tab.title, source_url: tab.url }, tab.id);
    });
  });
  async function save(item, tabId) {
    try {
      await capture(item);
      await badge("✓", "#171614", tabId);
    } catch (err) {
      console.error("Qel save failed:", err);
      await badge(err instanceof NeedsKeyError ? "key" : "!", "#c23a00", tabId);
    }
  }
  async function badge(text, color, tabId) {
    await chrome.action.setBadgeBackgroundColor({ color, tabId });
    await chrome.action.setBadgeText({ text, tabId });
    setTimeout(() => void chrome.action.setBadgeText({ text: "", tabId }).catch(() => {
    }), 4e3);
  }
  background;
  function initPlugins() {
  }
  const browser = (
    // @ts-expect-error
    ((_c = (_b = globalThis.browser) == null ? void 0 : _b.runtime) == null ? void 0 : _c.id) == null ? globalThis.chrome : (
      // @ts-expect-error
      globalThis.browser
    )
  );
  function print(method, ...args) {
    if (typeof args[0] === "string") {
      const message = args.shift();
      method(`[wxt] ${message}`, ...args);
    } else {
      method("[wxt]", ...args);
    }
  }
  const logger = {
    debug: (...args) => print(console.debug, ...args),
    log: (...args) => print(console.log, ...args),
    warn: (...args) => print(console.warn, ...args),
    error: (...args) => print(console.error, ...args)
  };
  let ws;
  function getDevServerWebSocket() {
    if (ws == null) {
      const serverUrl = `${"ws:"}//${"localhost"}:${3e3}`;
      logger.debug("Connecting to dev server @", serverUrl);
      ws = new WebSocket(serverUrl, "vite-hmr");
      ws.addWxtEventListener = ws.addEventListener.bind(ws);
      ws.sendCustom = (event, payload) => ws == null ? void 0 : ws.send(JSON.stringify({ type: "custom", event, payload }));
      ws.addEventListener("open", () => {
        logger.debug("Connected to dev server");
      });
      ws.addEventListener("close", () => {
        logger.debug("Disconnected from dev server");
      });
      ws.addEventListener("error", (event) => {
        logger.error("Failed to connect to dev server", event);
      });
      ws.addEventListener("message", (e) => {
        try {
          const message = JSON.parse(e.data);
          if (message.type === "custom") {
            ws == null ? void 0 : ws.dispatchEvent(
              new CustomEvent(message.event, { detail: message.data })
            );
          }
        } catch (err) {
          logger.error("Failed to handle message", err);
        }
      });
    }
    return ws;
  }
  function keepServiceWorkerAlive() {
    setInterval(async () => {
      await browser.runtime.getPlatformInfo();
    }, 5e3);
  }
  function reloadContentScript(payload) {
    const manifest = browser.runtime.getManifest();
    if (manifest.manifest_version == 2) {
      void reloadContentScriptMv2();
    } else {
      void reloadContentScriptMv3(payload);
    }
  }
  async function reloadContentScriptMv3({
    registration,
    contentScript
  }) {
    if (registration === "runtime") {
      await reloadRuntimeContentScriptMv3(contentScript);
    } else {
      await reloadManifestContentScriptMv3(contentScript);
    }
  }
  async function reloadManifestContentScriptMv3(contentScript) {
    const id = `wxt:${contentScript.js[0]}`;
    logger.log("Reloading content script:", contentScript);
    const registered = await browser.scripting.getRegisteredContentScripts();
    logger.debug("Existing scripts:", registered);
    const existing = registered.find((cs) => cs.id === id);
    if (existing) {
      logger.debug("Updating content script", existing);
      await browser.scripting.updateContentScripts([{ ...contentScript, id }]);
    } else {
      logger.debug("Registering new content script...");
      await browser.scripting.registerContentScripts([{ ...contentScript, id }]);
    }
    await reloadTabsForContentScript(contentScript);
  }
  async function reloadRuntimeContentScriptMv3(contentScript) {
    logger.log("Reloading content script:", contentScript);
    const registered = await browser.scripting.getRegisteredContentScripts();
    logger.debug("Existing scripts:", registered);
    const matches = registered.filter((cs) => {
      var _a2, _b2;
      const hasJs = (_a2 = contentScript.js) == null ? void 0 : _a2.find((js) => {
        var _a3;
        return (_a3 = cs.js) == null ? void 0 : _a3.includes(js);
      });
      const hasCss = (_b2 = contentScript.css) == null ? void 0 : _b2.find((css) => {
        var _a3;
        return (_a3 = cs.css) == null ? void 0 : _a3.includes(css);
      });
      return hasJs || hasCss;
    });
    if (matches.length === 0) {
      logger.log(
        "Content script is not registered yet, nothing to reload",
        contentScript
      );
      return;
    }
    await browser.scripting.updateContentScripts(matches);
    await reloadTabsForContentScript(contentScript);
  }
  async function reloadTabsForContentScript(contentScript) {
    const allTabs = await browser.tabs.query({});
    const matchPatterns = contentScript.matches.map(
      (match) => new MatchPattern(match)
    );
    const matchingTabs = allTabs.filter((tab) => {
      const url = tab.url;
      if (!url) return false;
      return !!matchPatterns.find((pattern) => pattern.includes(url));
    });
    await Promise.all(
      matchingTabs.map(async (tab) => {
        try {
          await browser.tabs.reload(tab.id);
        } catch (err) {
          logger.warn("Failed to reload tab:", err);
        }
      })
    );
  }
  async function reloadContentScriptMv2(_payload) {
    throw Error("TODO: reloadContentScriptMv2");
  }
  {
    try {
      const ws2 = getDevServerWebSocket();
      ws2.addWxtEventListener("wxt:reload-extension", () => {
        browser.runtime.reload();
      });
      ws2.addWxtEventListener("wxt:reload-content-script", (event) => {
        reloadContentScript(event.detail);
      });
      if (true) {
        ws2.addEventListener(
          "open",
          () => ws2.sendCustom("wxt:background-initialized")
        );
        keepServiceWorkerAlive();
      }
    } catch (err) {
      logger.error("Failed to setup web socket connection with dev server", err);
    }
    browser.commands.onCommand.addListener((command) => {
      if (command === "wxt:reload-extension") {
        browser.runtime.reload();
      }
    });
  }
  let result;
  try {
    initPlugins();
    result = definition.main();
    if (result instanceof Promise) {
      console.warn(
        "The background's main() function return a promise, but it must be synchronous"
      );
    }
  } catch (err) {
    logger.error("The background crashed on startup!");
    throw err;
  }
  const result$1 = result;
  return result$1;
})();
background;
//# sourceMappingURL=data:application/json;charset=utf-8;base64,eyJ2ZXJzaW9uIjozLCJmaWxlIjoiYmFja2dyb3VuZC5qcyIsInNvdXJjZXMiOlsiLi4vLi4vLi4vLi4vbm9kZV9tb2R1bGVzLy5wbnBtL3d4dEAwLjE5LjI5X0B0eXBlcytub2RlQDIyLjIwLjJfcm9sbHVwQDQuNjMuMl90c3hANC4yMy4xMy9ub2RlX21vZHVsZXMvd3h0L2Rpc3Qvc2FuZGJveC9kZWZpbmUtYmFja2dyb3VuZC5tanMiLCIuLi8uLi8uLi8uLi9ub2RlX21vZHVsZXMvLnBucG0vQHdlYmV4dC1jb3JlK21hdGNoLXBhdHRlcm5zQDEuMS4wL25vZGVfbW9kdWxlcy9Ad2ViZXh0LWNvcmUvbWF0Y2gtcGF0dGVybnMvbGliL2luZGV4Lm1qcyIsIi4uLy4uL2xpYi9xZWwudHMiLCIuLi8uLi9lbnRyeXBvaW50cy9iYWNrZ3JvdW5kLnRzIiwiLi4vLi4vLi4vLi4vbm9kZV9tb2R1bGVzLy5wbnBtL3d4dEAwLjE5LjI5X0B0eXBlcytub2RlQDIyLjIwLjJfcm9sbHVwQDQuNjMuMl90c3hANC4yMy4xMy9ub2RlX21vZHVsZXMvd3h0L2Rpc3QvYnJvd3Nlci9jaHJvbWUubWpzIl0sInNvdXJjZXNDb250ZW50IjpbImV4cG9ydCBmdW5jdGlvbiBkZWZpbmVCYWNrZ3JvdW5kKGFyZykge1xuICBpZiAoYXJnID09IG51bGwgfHwgdHlwZW9mIGFyZyA9PT0gXCJmdW5jdGlvblwiKSByZXR1cm4geyBtYWluOiBhcmcgfTtcbiAgcmV0dXJuIGFyZztcbn1cbiIsIi8vI3JlZ2lvbiBzcmMvaW5kZXgudHNcbi8qKlxuKiBDbGFzcyBmb3IgcGFyc2luZyBhbmQgcGVyZm9ybWluZyBvcGVyYXRpb25zIG9uIG1hdGNoIHBhdHRlcm5zLlxuKlxuKiBAZXhhbXBsZVxuKiAgIGNvbnN0IHBhdHRlcm4gPSBuZXcgTWF0Y2hQYXR0ZXJuKCcqOi8vZ29vZ2xlLmNvbS8qJyk7XG4qXG4qICAgcGF0dGVybi5pbmNsdWRlcygnaHR0cHM6Ly9nb29nbGUuY29tJyk7IC8vIHRydWVcbiogICBwYXR0ZXJuLmluY2x1ZGVzKCdodHRwOi8veW91dHViZS5jb20vd2F0Y2g/dj0xMjMnKTsgLy8gZmFsc2VcbiovXG52YXIgTWF0Y2hQYXR0ZXJuID0gY2xhc3MgTWF0Y2hQYXR0ZXJuIHtcblx0c3RhdGljIHtcblx0XHR0aGlzLlBST1RPQ09MUyA9IFtcblx0XHRcdFwiaHR0cFwiLFxuXHRcdFx0XCJodHRwc1wiLFxuXHRcdFx0XCJmaWxlXCIsXG5cdFx0XHRcImZ0cFwiLFxuXHRcdFx0XCJ1cm5cIixcblx0XHRcdFwid3NcIixcblx0XHRcdFwid3NzXCJcblx0XHRdO1xuXHR9XG5cdC8qKlxuXHQqIFBhcnNlIGEgbWF0Y2ggcGF0dGVybiBzdHJpbmcuIElmIGl0IGlzIGludmFsaWQsIHRoZSBjb25zdHJ1Y3RvciB3aWxsIHRocm93IGFuXG5cdCogYEludmFsaWRNYXRjaFBhdHRlcm5gIGVycm9yLlxuXHQqXG5cdCogQHBhcmFtIG1hdGNoUGF0dGVybiBUaGUgbWF0Y2ggcGF0dGVybiB0byBwYXJzZS5cblx0Ki9cblx0Y29uc3RydWN0b3IobWF0Y2hQYXR0ZXJuKSB7XG5cdFx0aWYgKG1hdGNoUGF0dGVybiA9PT0gXCI8YWxsX3VybHM+XCIpIHtcblx0XHRcdHRoaXMuaXNBbGxVcmxzID0gdHJ1ZTtcblx0XHRcdHRoaXMucHJvdG9jb2xNYXRjaGVzID0gWy4uLk1hdGNoUGF0dGVybi5QUk9UT0NPTFNdO1xuXHRcdFx0dGhpcy5ob3N0bmFtZU1hdGNoID0gXCIqXCI7XG5cdFx0XHR0aGlzLnBhdGhuYW1lTWF0Y2ggPSBcIipcIjtcblx0XHR9IGVsc2Uge1xuXHRcdFx0Y29uc3QgZ3JvdXBzID0gLyguKik6XFwvXFwvKC4qPykoXFwvLiopLy5leGVjKG1hdGNoUGF0dGVybik7XG5cdFx0XHRpZiAoZ3JvdXBzID09IG51bGwpIHRocm93IG5ldyBJbnZhbGlkTWF0Y2hQYXR0ZXJuKG1hdGNoUGF0dGVybiwgXCJJbmNvcnJlY3QgZm9ybWF0XCIpO1xuXHRcdFx0Y29uc3QgW18sIHByb3RvY29sLCBob3N0bmFtZSwgcGF0aG5hbWVdID0gZ3JvdXBzO1xuXHRcdFx0dmFsaWRhdGVQcm90b2NvbChtYXRjaFBhdHRlcm4sIHByb3RvY29sKTtcblx0XHRcdHZhbGlkYXRlSG9zdG5hbWUobWF0Y2hQYXR0ZXJuLCBob3N0bmFtZSk7XG5cdFx0XHR0aGlzLnByb3RvY29sTWF0Y2hlcyA9IHByb3RvY29sID09PSBcIipcIiA/IFtcImh0dHBcIiwgXCJodHRwc1wiXSA6IFtwcm90b2NvbF07XG5cdFx0XHR0aGlzLmhvc3RuYW1lTWF0Y2ggPSBob3N0bmFtZTtcblx0XHRcdHRoaXMucGF0aG5hbWVNYXRjaCA9IHBhdGhuYW1lO1xuXHRcdH1cblx0fVxuXHQvKiogQ2hlY2sgaWYgYSBVUkwgaXMgaW5jbHVkZWQgaW4gYSBwYXR0ZXJuLiAqL1xuXHRpbmNsdWRlcyh1cmwpIHtcblx0XHRjb25zdCB1ID0gdHlwZW9mIHVybCA9PT0gXCJzdHJpbmdcIiA/IG5ldyBVUkwodXJsKSA6IHVybCBpbnN0YW5jZW9mIExvY2F0aW9uID8gbmV3IFVSTCh1cmwuaHJlZikgOiB1cmw7XG5cdFx0aWYgKHRoaXMuaXNBbGxVcmxzKSByZXR1cm4gIXRoaXMuaXNVbmtub3duUHJvdG9jb2wodSk7XG5cdFx0cmV0dXJuICEhdGhpcy5wcm90b2NvbE1hdGNoZXMuZmluZCgocHJvdG9jb2wpID0+IHtcblx0XHRcdGlmIChwcm90b2NvbCA9PT0gXCJodHRwXCIpIHJldHVybiB0aGlzLmlzSHR0cE1hdGNoKHUpO1xuXHRcdFx0aWYgKHByb3RvY29sID09PSBcImh0dHBzXCIpIHJldHVybiB0aGlzLmlzSHR0cHNNYXRjaCh1KTtcblx0XHRcdGlmIChwcm90b2NvbCA9PT0gXCJmaWxlXCIpIHJldHVybiB0aGlzLmlzRmlsZU1hdGNoKHUpO1xuXHRcdFx0aWYgKHByb3RvY29sID09PSBcImZ0cFwiKSByZXR1cm4gdGhpcy5pc0Z0cE1hdGNoKHUpO1xuXHRcdFx0aWYgKHByb3RvY29sID09PSBcInVyblwiKSByZXR1cm4gdGhpcy5pc1Vybk1hdGNoKHUpO1xuXHRcdH0pO1xuXHR9XG5cdGlzSHR0cE1hdGNoKHVybCkge1xuXHRcdHJldHVybiB1cmwucHJvdG9jb2wgPT09IFwiaHR0cDpcIiAmJiB0aGlzLmlzSG9zdFBhdGhNYXRjaCh1cmwpO1xuXHR9XG5cdGlzSHR0cHNNYXRjaCh1cmwpIHtcblx0XHRyZXR1cm4gdXJsLnByb3RvY29sID09PSBcImh0dHBzOlwiICYmIHRoaXMuaXNIb3N0UGF0aE1hdGNoKHVybCk7XG5cdH1cblx0aXNIb3N0UGF0aE1hdGNoKHVybCkge1xuXHRcdGlmICghdGhpcy5ob3N0bmFtZU1hdGNoIHx8ICF0aGlzLnBhdGhuYW1lTWF0Y2gpIHJldHVybiBmYWxzZTtcblx0XHRjb25zdCBob3N0bmFtZU1hdGNoUmVnZXhzID0gW3RoaXMuY29udmVydFBhdHRlcm5Ub1JlZ2V4KHRoaXMuaG9zdG5hbWVNYXRjaCksIHRoaXMuY29udmVydFBhdHRlcm5Ub1JlZ2V4KHRoaXMuaG9zdG5hbWVNYXRjaC5yZXBsYWNlKC9eXFwqXFwuLywgXCJcIikpXTtcblx0XHRjb25zdCBwYXRobmFtZU1hdGNoUmVnZXggPSB0aGlzLmNvbnZlcnRQYXR0ZXJuVG9SZWdleCh0aGlzLnBhdGhuYW1lTWF0Y2gpO1xuXHRcdHJldHVybiAhIWhvc3RuYW1lTWF0Y2hSZWdleHMuZmluZCgocmVnZXgpID0+IHJlZ2V4LnRlc3QodXJsLmhvc3RuYW1lKSkgJiYgcGF0aG5hbWVNYXRjaFJlZ2V4LnRlc3QodXJsLnBhdGhuYW1lKTtcblx0fVxuXHRpc1Vua25vd25Qcm90b2NvbCh1cmwpIHtcblx0XHRyZXR1cm4gIXRoaXMucHJvdG9jb2xNYXRjaGVzLmluY2x1ZGVzKHVybC5wcm90b2NvbC5zbGljZSgwLCAtMSkpO1xuXHR9XG5cdGlzUGF0aE1hdGNoKHVybCkge1xuXHRcdGlmICghdGhpcy5wYXRobmFtZU1hdGNoKSByZXR1cm4gZmFsc2U7XG5cdFx0cmV0dXJuIHRoaXMuY29udmVydFBhdHRlcm5Ub1JlZ2V4KHRoaXMucGF0aG5hbWVNYXRjaCkudGVzdCh1cmwucGF0aG5hbWUpO1xuXHR9XG5cdGlzRmlsZU1hdGNoKHVybCkge1xuXHRcdHJldHVybiB1cmwucHJvdG9jb2wgPT09IFwiZmlsZTpcIiAmJiB0aGlzLmlzUGF0aE1hdGNoKHVybCk7XG5cdH1cblx0aXNGdHBNYXRjaChfdXJsKSB7XG5cdFx0dGhyb3cgRXJyb3IoXCJOb3QgaW1wbGVtZW50ZWQ6IGZ0cDovLyBwYXR0ZXJuIG1hdGNoaW5nLiBPcGVuIGEgUFIgdG8gYWRkIHN1cHBvcnRcIik7XG5cdH1cblx0aXNVcm5NYXRjaChfdXJsKSB7XG5cdFx0dGhyb3cgRXJyb3IoXCJOb3QgaW1wbGVtZW50ZWQ6IHVybjovLyBwYXR0ZXJuIG1hdGNoaW5nLiBPcGVuIGEgUFIgdG8gYWRkIHN1cHBvcnRcIik7XG5cdH1cblx0Y29udmVydFBhdHRlcm5Ub1JlZ2V4KHBhdHRlcm4pIHtcblx0XHRjb25zdCBzdGFyc1JlcGxhY2VkID0gdGhpcy5lc2NhcGVGb3JSZWdleChwYXR0ZXJuKS5yZXBsYWNlKC9cXFxcXFwqL2csIFwiLipcIik7XG5cdFx0cmV0dXJuIFJlZ0V4cChgXiR7c3RhcnNSZXBsYWNlZH0kYCk7XG5cdH1cblx0ZXNjYXBlRm9yUmVnZXgoc3RyaW5nKSB7XG5cdFx0cmV0dXJuIHN0cmluZy5yZXBsYWNlKC9bLiorP14ke30oKXxbXFxdXFxcXF0vZywgXCJcXFxcJCZcIik7XG5cdH1cbn07XG52YXIgSW52YWxpZE1hdGNoUGF0dGVybiA9IGNsYXNzIGV4dGVuZHMgRXJyb3Ige1xuXHRjb25zdHJ1Y3RvcihtYXRjaFBhdHRlcm4sIHJlYXNvbikge1xuXHRcdHN1cGVyKGBJbnZhbGlkIG1hdGNoIHBhdHRlcm4gXCIke21hdGNoUGF0dGVybn1cIjogJHtyZWFzb259YCk7XG5cdH1cbn07XG5mdW5jdGlvbiB2YWxpZGF0ZVByb3RvY29sKG1hdGNoUGF0dGVybiwgcHJvdG9jb2wpIHtcblx0aWYgKCFNYXRjaFBhdHRlcm4uUFJPVE9DT0xTLmluY2x1ZGVzKHByb3RvY29sKSAmJiBwcm90b2NvbCAhPT0gXCIqXCIpIHRocm93IG5ldyBJbnZhbGlkTWF0Y2hQYXR0ZXJuKG1hdGNoUGF0dGVybiwgYCR7cHJvdG9jb2x9IG5vdCBhIHZhbGlkIHByb3RvY29sICgke01hdGNoUGF0dGVybi5QUk9UT0NPTFMuam9pbihcIiwgXCIpfSlgKTtcbn1cbmZ1bmN0aW9uIHZhbGlkYXRlSG9zdG5hbWUobWF0Y2hQYXR0ZXJuLCBob3N0bmFtZSkge1xuXHRpZiAoaG9zdG5hbWUuaW5jbHVkZXMoXCI6XCIpKSB0aHJvdyBuZXcgSW52YWxpZE1hdGNoUGF0dGVybihtYXRjaFBhdHRlcm4sIGBIb3N0bmFtZSBjYW5ub3QgaW5jbHVkZSBhIHBvcnRgKTtcblx0aWYgKGhvc3RuYW1lLmluY2x1ZGVzKFwiKlwiKSAmJiBob3N0bmFtZS5sZW5ndGggPiAxICYmICFob3N0bmFtZS5zdGFydHNXaXRoKFwiKi5cIikpIHRocm93IG5ldyBJbnZhbGlkTWF0Y2hQYXR0ZXJuKG1hdGNoUGF0dGVybiwgYElmIHVzaW5nIGEgd2lsZGNhcmQgKCopLCBpdCBtdXN0IGdvIGF0IHRoZSBzdGFydCBvZiB0aGUgaG9zdG5hbWVgKTtcbn1cbi8vI2VuZHJlZ2lvblxuZXhwb3J0IHsgSW52YWxpZE1hdGNoUGF0dGVybiwgTWF0Y2hQYXR0ZXJuIH07XG4iLCIvKiogU2hhcmVkIGNsaWVudCBmb3IgdGhlIFFlbCBzZXJ2ZXIuIFRoZSBrZXkgbGl2ZXMgb25seSBpbiB0aGlzIGJyb3dzZXIncyBsb2NhbCBleHRlbnNpb24gc3RvcmFnZS4gKi9cbmV4cG9ydCBjb25zdCBBUElfVVJMID0gXCJodHRwczovL3FlbC1hcGkuZm9sYWJ1aWxkcy5jb21cIjtcbmV4cG9ydCBjb25zdCBBUFBfVVJMID0gXCJodHRwczovL3FlbC5mb2xhYnVpbGRzLmNvbS9hcHBcIjtcbmNvbnN0IEtFWSA9IFwicWVsX2FwaV9rZXlcIjtcblxuZXhwb3J0IGludGVyZmFjZSBDYXB0dXJlIHtcbiAgbW9kYWxpdHk/OiBcIm5vdGVcIiB8IFwibGlua1wiIHwgXCJpbWFnZVwiO1xuICB0aXRsZT86IHN0cmluZztcbiAgcmF3X3RleHQ/OiBzdHJpbmc7XG4gIHNvdXJjZV91cmw/OiBzdHJpbmc7XG4gIG1ldGFkYXRhPzogUmVjb3JkPHN0cmluZywgdW5rbm93bj47XG59XG5cbmV4cG9ydCBhc3luYyBmdW5jdGlvbiBnZXRLZXkoKTogUHJvbWlzZTxzdHJpbmc+IHtcbiAgY29uc3Qgc3RvcmVkID0gYXdhaXQgY2hyb21lLnN0b3JhZ2UubG9jYWwuZ2V0KEtFWSk7XG4gIHJldHVybiAoc3RvcmVkW0tFWV0gYXMgc3RyaW5nIHwgdW5kZWZpbmVkKSA/PyBcIlwiO1xufVxuXG5leHBvcnQgYXN5bmMgZnVuY3Rpb24gc2V0S2V5KGtleTogc3RyaW5nKTogUHJvbWlzZTx2b2lkPiB7XG4gIGF3YWl0IGNocm9tZS5zdG9yYWdlLmxvY2FsLnNldCh7IFtLRVldOiBrZXkudHJpbSgpIH0pO1xufVxuXG5leHBvcnQgY2xhc3MgTmVlZHNLZXlFcnJvciBleHRlbmRzIEVycm9yIHtcbiAgY29uc3RydWN0b3IoKSB7XG4gICAgc3VwZXIoXCJBZGQgeW91ciBhY2Nlc3Mga2V5IGZpcnN0XCIpO1xuICB9XG59XG5cbi8qKiBTYXZlcyBvbmUgY2FwdHVyZS4gVGhyb3dzIG9uIGFueSBmYWlsdXJlLCBzbyBjYWxsZXJzIG5ldmVyIHJlcG9ydCBhIHNhdmUgdGhhdCBkaWRuJ3QgaGFwcGVuLiAqL1xuZXhwb3J0IGFzeW5jIGZ1bmN0aW9uIGNhcHR1cmUoaXRlbTogQ2FwdHVyZSk6IFByb21pc2U8eyBjcmVhdGVkOiBib29sZWFuIH0+IHtcbiAgY29uc3Qga2V5ID0gYXdhaXQgZ2V0S2V5KCk7XG4gIGlmICgha2V5KSB0aHJvdyBuZXcgTmVlZHNLZXlFcnJvcigpO1xuICBjb25zdCByZXMgPSBhd2FpdCBmZXRjaChgJHtBUElfVVJMfS9hcGkvdjEvdmF1bHQvb2JqZWN0c2AsIHtcbiAgICBtZXRob2Q6IFwiUE9TVFwiLFxuICAgIGhlYWRlcnM6IHsgXCJDb250ZW50LVR5cGVcIjogXCJhcHBsaWNhdGlvbi9qc29uXCIsIEF1dGhvcml6YXRpb246IGBCZWFyZXIgJHtrZXl9YCB9LFxuICAgIGJvZHk6IEpTT04uc3RyaW5naWZ5KHsgb3JpZ2luX3N1cmZhY2U6IFwiZXh0ZW5zaW9uXCIsIHJlY29yZGVkX2F0OiBuZXcgRGF0ZSgpLnRvSVNPU3RyaW5nKCksIC4uLml0ZW0gfSksXG4gIH0pO1xuICBpZiAocmVzLnN0YXR1cyA9PT0gNDAxKSB7XG4gICAgYXdhaXQgY2hyb21lLnN0b3JhZ2UubG9jYWwucmVtb3ZlKEtFWSk7XG4gICAgdGhyb3cgbmV3IE5lZWRzS2V5RXJyb3IoKTtcbiAgfVxuICBpZiAoIXJlcy5vaykge1xuICAgIGNvbnN0IGJvZHkgPSAoYXdhaXQgcmVzLmpzb24oKS5jYXRjaCgoKSA9PiBudWxsKSkgYXMgeyBlcnJvcj86IHN0cmluZyB9IHwgbnVsbDtcbiAgICB0aHJvdyBuZXcgRXJyb3IoYm9keT8uZXJyb3IgPz8gYFFlbCByZXR1cm5lZCAke3Jlcy5zdGF0dXN9YCk7XG4gIH1cbiAgcmV0dXJuIChhd2FpdCByZXMuanNvbigpKSBhcyB7IGNyZWF0ZWQ6IGJvb2xlYW4gfTtcbn1cbiIsImltcG9ydCB7IGNhcHR1cmUsIE5lZWRzS2V5RXJyb3IsIHR5cGUgQ2FwdHVyZSB9IGZyb20gXCIuLi9saWIvcWVsXCI7XG5cbmV4cG9ydCBkZWZhdWx0IGRlZmluZUJhY2tncm91bmQoKCkgPT4ge1xuICBjaHJvbWUucnVudGltZS5vbkluc3RhbGxlZC5hZGRMaXN0ZW5lcigoKSA9PiB7XG4gICAgY2hyb21lLmNvbnRleHRNZW51cy5yZW1vdmVBbGwoKCkgPT4ge1xuICAgICAgY2hyb21lLmNvbnRleHRNZW51cy5jcmVhdGUoeyBpZDogXCJxZWwtc2F2ZS1wYWdlXCIsIHRpdGxlOiBcIlNhdmUgcGFnZSB0byBRZWxcIiwgY29udGV4dHM6IFtcInBhZ2VcIl0gfSk7XG4gICAgICBjaHJvbWUuY29udGV4dE1lbnVzLmNyZWF0ZSh7IGlkOiBcInFlbC1zYXZlLWxpbmtcIiwgdGl0bGU6IFwiU2F2ZSBsaW5rIHRvIFFlbFwiLCBjb250ZXh0czogW1wibGlua1wiXSB9KTtcbiAgICAgIGNocm9tZS5jb250ZXh0TWVudXMuY3JlYXRlKHsgaWQ6IFwicWVsLXNhdmUtc2VsZWN0aW9uXCIsIHRpdGxlOiBcIlNhdmUgc2VsZWN0aW9uIHRvIFFlbFwiLCBjb250ZXh0czogW1wic2VsZWN0aW9uXCJdIH0pO1xuICAgICAgY2hyb21lLmNvbnRleHRNZW51cy5jcmVhdGUoeyBpZDogXCJxZWwtc2F2ZS1pbWFnZVwiLCB0aXRsZTogXCJTYXZlIGltYWdlIHRvIFFlbFwiLCBjb250ZXh0czogW1wiaW1hZ2VcIl0gfSk7XG4gICAgfSk7XG4gIH0pO1xuXG4gIGNocm9tZS5jb250ZXh0TWVudXMub25DbGlja2VkLmFkZExpc3RlbmVyKChpbmZvLCB0YWIpID0+IHtcbiAgICBjb25zdCBwYWdlID0geyBwYWdlX3VybDogdGFiPy51cmwsIHBhZ2VfdGl0bGU6IHRhYj8udGl0bGUgfTtcbiAgICBzd2l0Y2ggKGluZm8ubWVudUl0ZW1JZCkge1xuICAgICAgY2FzZSBcInFlbC1zYXZlLXNlbGVjdGlvblwiOlxuICAgICAgICBpZiAoaW5mby5zZWxlY3Rpb25UZXh0KSB2b2lkIHNhdmUoeyBtb2RhbGl0eTogXCJub3RlXCIsIHRpdGxlOiB0YWI/LnRpdGxlLCByYXdfdGV4dDogaW5mby5zZWxlY3Rpb25UZXh0LCBzb3VyY2VfdXJsOiB0YWI/LnVybCB9LCB0YWI/LmlkKTtcbiAgICAgICAgcmV0dXJuO1xuICAgICAgY2FzZSBcInFlbC1zYXZlLWltYWdlXCI6XG4gICAgICAgIGlmIChpbmZvLnNyY1VybCkgdm9pZCBzYXZlKHsgbW9kYWxpdHk6IFwiaW1hZ2VcIiwgdGl0bGU6IHRhYj8udGl0bGUsIHNvdXJjZV91cmw6IGluZm8uc3JjVXJsLCBtZXRhZGF0YTogcGFnZSB9LCB0YWI/LmlkKTtcbiAgICAgICAgcmV0dXJuO1xuICAgICAgY2FzZSBcInFlbC1zYXZlLWxpbmtcIjpcbiAgICAgICAgaWYgKGluZm8ubGlua1VybCkgdm9pZCBzYXZlKHsgc291cmNlX3VybDogaW5mby5saW5rVXJsLCBtZXRhZGF0YTogcGFnZSB9LCB0YWI/LmlkKTtcbiAgICAgICAgcmV0dXJuO1xuICAgICAgZGVmYXVsdDpcbiAgICAgICAgaWYgKHRhYj8udXJsKSB2b2lkIHNhdmUoeyB0aXRsZTogdGFiLnRpdGxlLCBzb3VyY2VfdXJsOiB0YWIudXJsIH0sIHRhYi5pZCk7XG4gICAgfVxuICB9KTtcblxuICBjaHJvbWUuY29tbWFuZHMub25Db21tYW5kLmFkZExpc3RlbmVyKGFzeW5jIChjb21tYW5kKSA9PiB7XG4gICAgaWYgKGNvbW1hbmQgIT09IFwiY2FwdHVyZV9wYWdlXCIpIHJldHVybjtcbiAgICBjb25zdCBbdGFiXSA9IGF3YWl0IGNocm9tZS50YWJzLnF1ZXJ5KHsgYWN0aXZlOiB0cnVlLCBjdXJyZW50V2luZG93OiB0cnVlIH0pO1xuICAgIGlmICh0YWI/LnVybCkgdm9pZCBzYXZlKHsgdGl0bGU6IHRhYi50aXRsZSwgc291cmNlX3VybDogdGFiLnVybCB9LCB0YWIuaWQpO1xuICB9KTtcbn0pO1xuXG4vKiogU2hvd3MgdGhlIG91dGNvbWUgb24gdGhlIHRvb2xiYXIgaWNvbiwgYmVjYXVzZSB0aGVzZSBzYXZlcyBoYXZlIG5vIG90aGVyIFVJLiAqL1xuYXN5bmMgZnVuY3Rpb24gc2F2ZShpdGVtOiBDYXB0dXJlLCB0YWJJZD86IG51bWJlcikge1xuICB0cnkge1xuICAgIGF3YWl0IGNhcHR1cmUoaXRlbSk7XG4gICAgYXdhaXQgYmFkZ2UoXCLinJNcIiwgXCIjMTcxNjE0XCIsIHRhYklkKTtcbiAgfSBjYXRjaCAoZXJyKSB7XG4gICAgY29uc29sZS5lcnJvcihcIlFlbCBzYXZlIGZhaWxlZDpcIiwgZXJyKTtcbiAgICBhd2FpdCBiYWRnZShlcnIgaW5zdGFuY2VvZiBOZWVkc0tleUVycm9yID8gXCJrZXlcIiA6IFwiIVwiLCBcIiNjMjNhMDBcIiwgdGFiSWQpO1xuICB9XG59XG5cbmFzeW5jIGZ1bmN0aW9uIGJhZGdlKHRleHQ6IHN0cmluZywgY29sb3I6IHN0cmluZywgdGFiSWQ/OiBudW1iZXIpIHtcbiAgYXdhaXQgY2hyb21lLmFjdGlvbi5zZXRCYWRnZUJhY2tncm91bmRDb2xvcih7IGNvbG9yLCB0YWJJZCB9KTtcbiAgYXdhaXQgY2hyb21lLmFjdGlvbi5zZXRCYWRnZVRleHQoeyB0ZXh0LCB0YWJJZCB9KTtcbiAgc2V0VGltZW91dCgoKSA9PiB2b2lkIGNocm9tZS5hY3Rpb24uc2V0QmFkZ2VUZXh0KHsgdGV4dDogXCJcIiwgdGFiSWQgfSkuY2F0Y2goKCkgPT4ge30pLCA0MDAwKTtcbn1cbiIsImV4cG9ydCBjb25zdCBicm93c2VyID0gKFxuICAvLyBAdHMtZXhwZWN0LWVycm9yXG4gIGdsb2JhbFRoaXMuYnJvd3Nlcj8ucnVudGltZT8uaWQgPT0gbnVsbCA/IGdsb2JhbFRoaXMuY2hyb21lIDogKFxuICAgIC8vIEB0cy1leHBlY3QtZXJyb3JcbiAgICBnbG9iYWxUaGlzLmJyb3dzZXJcbiAgKVxuKTtcbiJdLCJuYW1lcyI6W10sIm1hcHBpbmdzIjoiOzs7QUFBTyxXQUFTLGlCQUFpQixLQUFLO0FBQ3BDLFFBQUksT0FBTyxRQUFRLE9BQU8sUUFBUSxXQUFZLFFBQU8sRUFBRSxNQUFNLElBQUc7QUFDaEUsV0FBTztBQUFBLEVBQ1Q7QUNPQSxNQUFJLGdCQUFlLFdBQW1CO0FBQUE7QUFBQTtBQUFBO0FBQUE7QUFBQTtBQUFBO0FBQUEsSUFrQnJDLFlBQVksY0FBYztBQUN6QixVQUFJLGlCQUFpQixjQUFjO0FBQ2xDLGFBQUssWUFBWTtBQUNqQixhQUFLLGtCQUFrQixDQUFDLEdBQUcsR0FBYSxTQUFTO0FBQ2pELGFBQUssZ0JBQWdCO0FBQ3JCLGFBQUssZ0JBQWdCO0FBQUEsTUFDdEIsT0FBTztBQUNOLGNBQU0sU0FBUyx1QkFBdUIsS0FBSyxZQUFZO0FBQ3ZELFlBQUksVUFBVSxLQUFNLE9BQU0sSUFBSSxvQkFBb0IsY0FBYyxrQkFBa0I7QUFDbEYsY0FBTSxDQUFDLEdBQUcsVUFBVSxVQUFVLFFBQVEsSUFBSTtBQUMxQyx5QkFBaUIsY0FBYyxRQUFRO0FBQ3ZDLHlCQUFpQixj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QUEsUUFBQSxLQUFBO0FBRUEsY0FBQSxLQUFBLE9BQUEsTUFBQSxLQUFBLEVBQUEsVUFBQSxTQUFBLE9BQUEsMkJBQUEsT0FBQSxZQUFBLEtBQUEsUUFBQSxVQUFBLEtBQUEsR0FBQSwyQkFBQSxFQUFBO0FBQ0E7QUFBQSxRQUFBLEtBQUE7QUFFQSxjQUFBLEtBQUEsUUFBQSxNQUFBLEtBQUEsRUFBQSxZQUFBLEtBQUEsU0FBQSxVQUFBLFFBQUEsMkJBQUEsRUFBQTtBQUNBO0FBQUEsUUFBQTtBQUVBLGNBQUEsMkJBQUEsSUFBQSxNQUFBLEtBQUEsRUFBQSxPQUFBLElBQUEsT0FBQSxZQUFBLElBQUEsSUFBQSxHQUFBLElBQUEsRUFBQTtBQUFBLE1BQXlFO0FBQUEsSUFDN0UsQ0FBQTtBQUdGLFdBQUEsU0FBQSxVQUFBLFlBQUEsT0FBQSxZQUFBO0FBQ0UsVUFBQSxZQUFBLGVBQUE7QUFDQSxZQUFBLENBQUEsR0FBQSxJQUFBLE1BQUEsT0FBQSxLQUFBLE1BQUEsRUFBQSxRQUFBLE1BQUEsZUFBQSxLQUFBLENBQUE7QUFDQSxVQUFBLDJCQUFBLElBQUEsTUFBQSxLQUFBLEVBQUEsT0FBQSxJQUFBLE9BQUEsWUFBQSxJQUFBLElBQUEsR0FBQSxJQUFBLEVBQUE7QUFBQSxJQUF5RSxDQUFBO0FBQUEsRUFFN0UsQ0FBQTtBQUdBLGlCQUFBLEtBQUEsTUFBQSxPQUFBO0FBQ0UsUUFBQTtBQUNFLFlBQUEsUUFBQSxJQUFBO0FBQ0EsWUFBQSxNQUFBLEtBQUEsV0FBQSxLQUFBO0FBQUEsSUFBaUMsU0FBQSxLQUFBO0FBRWpDLGNBQUEsTUFBQSxvQkFBQSxHQUFBO0FBQ0EsWUFBQSxNQUFBLGVBQUEsZ0JBQUEsUUFBQSxLQUFBLFdBQUEsS0FBQTtBQUFBLElBQXdFO0FBQUEsRUFFNUU7QUFFQSxpQkFBQSxNQUFBLE1BQUEsT0FBQSxPQUFBO0FBQ0UsVUFBQSxPQUFBLE9BQUEsd0JBQUEsRUFBQSxPQUFBLE1BQUEsQ0FBQTtBQUNBLFVBQUEsT0FBQSxPQUFBLGFBQUEsRUFBQSxNQUFBLE1BQUEsQ0FBQTtBQUNBLGVBQUEsTUFBQSxLQUFBLE9BQUEsT0FBQSxhQUFBLEVBQUEsTUFBQSxJQUFBLE9BQUEsRUFBQSxNQUFBLE1BQUE7QUFBQSxJQUFrRixDQUFBLEdBQUEsR0FBQTtBQUFBLEVBQ3BGOzs7O0FDbkRPLFFBQU07QUFBQTtBQUFBLE1BRVgsc0JBQVcsWUFBWCxtQkFBb0IsWUFBcEIsbUJBQTZCLE9BQU0sT0FBTyxXQUFXO0FBQUE7QUFBQSxNQUVuRCxXQUFXO0FBQUE7QUFBQTs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7OzsiLCJ4X2dvb2dsZV9pZ25vcmVMaXN0IjpbMCwxLDRdfQ==
