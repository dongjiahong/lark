export default () => ({
  name: "Lark",
  identifier: "dev.lele.lark",
  slug: "lark",
  version: "0.1.4",
  out: "build",
  macos: {
    icon: "resources/icon.icns",
    minimumSystemVersion: "13.0",
  },
  linux: {
    comment: "A quiet, lightweight local music player",
    categories: ["AudioVideo", "Audio", "Player"],
    webview: false,
  },
});
