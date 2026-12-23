import { defineConfig } from "wxt";

export default defineConfig({
  extensionApi: "chrome",
  // The canvas new tab is parked for v2 (docs/V1_ARCHITECTURE.md). Add "newtab" to bring it back.
  filterEntrypoints: ["background", "popup"],
  manifest: {
    name: "Qel — Knowledge Meets Agency",
    description: "Keep pages, selections and images in your private Qel vault.",
    version: "0.1.0",
    permissions: ["activeTab", "storage", "contextMenus"],
    host_permissions: ["https://qel-api.folabuilds.com/*"],
    commands: {
      capture_page: {
        suggested_key: {
          default: "Ctrl+Shift+S",
          mac: "Command+Shift+S",
        },
        description: "Quick capture current tab or selection to Qel",
      },
    },
  },
});
