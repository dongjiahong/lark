export default () => ({
  name: "Lark",
  identifier: "dev.lele.lark",
  slug: "lark",
  version: "0.1.9",
  out: "build",
  macos: {
    icon: "resources/icon.icns",
    minimumSystemVersion: "13.0",
  },
  fileAssociations: [
    { ext: ["mp3"], name: "MP3 Audio", mimeType: "audio/mpeg" },
    { ext: ["flac"], name: "FLAC Audio", mimeType: "audio/flac" },
    { ext: ["m4a"], name: "MPEG-4 Audio", mimeType: "audio/mp4" },
    { ext: ["aac"], name: "AAC Audio", mimeType: "audio/aac" },
    { ext: ["wav"], name: "WAV Audio", mimeType: "audio/wav" },
    { ext: ["ogg"], name: "Ogg Vorbis Audio", mimeType: "audio/ogg" },
  ],
  linux: {
    comment: "A quiet, lightweight local music player",
    categories: ["AudioVideo", "Audio", "Player"],
    webview: false,
  },
});
