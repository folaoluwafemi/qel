import { capture, NeedsKeyError, type Capture } from "../lib/qel";

export default defineBackground(() => {
  chrome.runtime.onInstalled.addListener(() => {
    chrome.contextMenus.removeAll(() => {
      chrome.contextMenus.create({ id: "qel-save-page", title: "Save page to Qel", contexts: ["page"] });
      chrome.contextMenus.create({ id: "qel-save-link", title: "Save link to Qel", contexts: ["link"] });
      chrome.contextMenus.create({ id: "qel-save-selection", title: "Save selection to Qel", contexts: ["selection"] });
      chrome.contextMenus.create({ id: "qel-save-image", title: "Save image to Qel", contexts: ["image"] });
    });
  });

  chrome.contextMenus.onClicked.addListener((info, tab) => {
    const page = { page_url: tab?.url, page_title: tab?.title };
    switch (info.menuItemId) {
      case "qel-save-selection":
        if (info.selectionText) void save({ modality: "note", title: tab?.title, raw_text: info.selectionText, source_url: tab?.url }, tab?.id);
        return;
      case "qel-save-image":
        if (info.srcUrl) void save({ modality: "image", title: tab?.title, source_url: info.srcUrl, metadata: page }, tab?.id);
        return;
      case "qel-save-link":
        if (info.linkUrl) void save({ source_url: info.linkUrl, metadata: page }, tab?.id);
        return;
      default:
        if (tab?.url) void save({ title: tab.title, source_url: tab.url }, tab.id);
    }
  });

  chrome.commands.onCommand.addListener(async (command) => {
    if (command !== "capture_page") return;
    const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
    if (tab?.url) void save({ title: tab.title, source_url: tab.url }, tab.id);
  });
});

/** Shows the outcome on the toolbar icon, because these saves have no other UI. */
async function save(item: Capture, tabId?: number) {
  try {
    await capture(item);
    await badge("✓", "#171614", tabId);
  } catch (err) {
    console.error("Qel save failed:", err);
    await badge(err instanceof NeedsKeyError ? "key" : "!", "#c23a00", tabId);
  }
}

async function badge(text: string, color: string, tabId?: number) {
  await chrome.action.setBadgeBackgroundColor({ color, tabId });
  await chrome.action.setBadgeText({ text, tabId });
  setTimeout(() => void chrome.action.setBadgeText({ text: "", tabId }).catch(() => {}), 4000);
}
