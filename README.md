# Admovio

**English** · [ภาษาไทย](README.th.md)

Makes short promo videos on Windows and Linux, for people who don't edit video. Chat with AI and it plans the story, writes the script, builds the scenes, draws animated pictures and changes what you ask for. Or pick a template and do it without AI. You get an MP4.

**[Website, with a clip you can try](https://goragodwiriya.github.io/admovio/en/)** · [Download the latest version](https://github.com/goragodwiriya/admovio/releases/latest)

![A coffee shop clip in the Admovio editor, with the chat on the right](docs/site/en/edit.webp)

## Install

| System | How |
|---|---|
| Windows 10 and 11 (64-bit) | Open [Admovio-windows-x64.exe](https://github.com/goragodwiriya/admovio/releases/latest/download/Admovio-windows-x64.exe), no installation. The file isn't signed yet: when Windows warns you, click *More info*, then *Run anyway*. It needs WebView2, which is part of Windows 11 and updated Windows 10 |
| Ubuntu 22.04, Linux Mint 21, Debian 12 or newer (64-bit) | Download [admovio_amd64.deb](https://github.com/goragodwiriya/admovio/releases/latest/download/admovio_amd64.deb), then run `sudo apt install ./admovio_amd64.deb` |

The app is in Thai and English. Switch with the button at the bottom left. The language of the clip is a separate choice.

## Projects

Every clip is saved on its own as a project. Open one from *Projects* to change it and export it again, or make a copy for a new version. Each project shows what its AI work really cost, and the page shows the total.

To move a clip to another computer, save it as an `.admovio` file.

## Web pages and memory

- **Web pages.** Put a link in the chat and the AI reads that page to plan the clip. With Chrome or Edge installed, the app also takes pictures of the page at desktop and phone size. Without one of them it reads the text only. Pages that need a login don't work.
- **Memory.** The AI remembers lasting things you tell it, such as your brand color, and learns from the clips you finish. See, add, delete or switch it off in *AI settings*, *View and edit*. It refuses anything that looks like a password or key.
- **Your own knowledge base.** In the same place you can connect an MCP server that has `knowledge_add` and `knowledge_search`. The app then keeps what it remembers and a summary of each exported clip there, and searches it when you start a clip. It uses only the category you set.

## AI, cost and privacy

- AI runs through [OpenRouter](https://openrouter.ai) with your own key. The app shows an estimated price first, and stops when one clip passes a limit you set (10 baht to start with).
- When you use AI, your story, the script and the words in the scenes go to OpenRouter and the model provider. Pictures you attach in the chat are reduced and sent too, unless you untick *Show my pictures to AI*.
- What the AI remembers about the topic, the text and pictures of a web page you link to, and what it finds in your knowledge base are sent the same way.
- Without AI, nothing leaves your computer, except that the app opens a web page when you ask for pictures of it. Videos are always made on your computer.
- The key is kept in your user settings folder: encrypted for your account on Windows, in a file only you can read on Linux.
- A project file keeps your original pictures. If you hid private details in a picture, share the MP4, not the project.

## Let an AI assistant make clips

`admovio mcp` is an MCP server over stdio with the tools `preview_video`, `create_video` and `read_project`.

```json
{"mcpServers": {"admovio": {"command": "/usr/bin/admovio", "args": ["mcp"]}}}
```

## Build

Go 1.27.5, and on Linux `libgtk-3-dev libwebkit2gtk-4.1-dev ffmpeg`. There is no JavaScript build step.

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4   # for the Windows file
packaging/build.sh linux      # dist/admovio_*_amd64.deb
packaging/build.sh windows    # dist/Admovio-*-windows-x64.exe
packaging/build.sh site       # dist/site, the website
```

Tests. The ones in Node use Chrome.

```bash
go test -tags dev,webkit2_41 .
go build -tags dev,webkit2_41 -o dist/admovio-dev .
node tests/ui.mjs dist/admovio-dev
node tests/lang.mjs dist/admovio-dev
node tests/know.mjs dist/admovio-dev
node tests/site.mjs dist/site
```

Pictures on the website come from the app: `node packaging/site-shots.mjs dist/admovio-dev`, then `node packaging/site-clip.mjs dist/admovio`.

Release: change `version` in `main.go` and the text in `.github/release.md`, commit, then push the tag `v<version>`. CI builds, tests and publishes the files. The website is published on every push to `main` that changes it.

| File | What it does |
|---|---|
| `ui/scene.js` | Draws the scenes, for the preview, the real file and the website |
| `ui/themes.js` | Styles, scene types and templates. To add a template, add it to `TEMPLATES`, its name to `mcp.go` and its English text to `ui/lang.js`, then run `site-shots.mjs` |
| `ui/svgmove.js` | Plays SMIL and CSS animated SVG frame by frame |
| `ui/export.js` | Sound, built-in music and MP4 export |
| `ui/ai.js` | Chat, story, edits, drawings, narration and MCP jobs |
| `ui/app.js` | The screens |
| `ui/library.js` `projects.go` | The project library and real AI cost |
| `ui/know.js` `kb.go` `web.go` | Memory, the knowledge base over MCP, and reading web pages |
| `ui/lang.js` `lang.go` | English for every text. The Thai text in the code is the key. Tests fail when one is missing |
| `encode.go` `yuv.go` | Sends frames to ffmpeg (Linux) |
| `ai.go` | Calls OpenRouter and keeps the key |
| `mcp.go` | The MCP server |
| `docs/` | The website |

## License

MIT, see [LICENSE](LICENSE). Fonts and libraries: [THIRD_PARTY.md](THIRD_PARTY.md). The photos in `docs/site/pic` come from the picture library of [Kit](https://github.com/goragodwiriya/kit).
