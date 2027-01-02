# Admovio

**English** · [ภาษาไทย](README.th.md)

Makes short promo videos and animated explainers on Windows and Linux, for people who don't edit video. Chat with AI and it plans the story, writes the script, builds the scenes, draws animated pictures and changes what you ask for. Or pick a template and do it without AI. You get an MP4.

**[Website, with a clip you can try](https://goragodwiriya.github.io/admovio/en/)** · [Download the latest version](https://github.com/goragodwiriya/admovio/releases/latest)

![A coffee shop clip in the Admovio editor, with the chat on the right](docs/site/en/edit.webp)

## Install

| System | How |
|---|---|
| Windows 10 and 11 (64-bit) | Open [Admovio-windows-x64.exe](https://github.com/goragodwiriya/admovio/releases/latest/download/Admovio-windows-x64.exe), no installation. The file isn't signed yet: when Windows warns you, click *More info*, then *Run anyway*. It needs WebView2, which is part of Windows 11 and updated Windows 10 |
| Ubuntu 22.04, Linux Mint 21, Debian 12 or newer (64-bit) | Download [admovio_amd64.deb](https://github.com/goragodwiriya/admovio/releases/latest/download/admovio_amd64.deb), then run `sudo apt install ./admovio_amd64.deb` |

The app is in Thai and English. Switch with the button at the bottom left. The language of the clip is a separate choice.

## Projects

Every clip is saved on its own as a project. Open one from *Projects* to change it and export it again, or make a copy for a new version. Each project shows what its AI work really cost and has a *Delete* button. The page shows the total. Search by name, filter by brand, or select several to delete. Deleted projects stay in *Trash* for 30 days and can be restored.

*AI spending log* on the same page shows the cost by month and by brand, deleted projects included. You can set a monthly limit there.

To move one clip to another computer, save it as an `.admovio` file. To move everything, or to be safe if the computer breaks, use *Back up* on the same page. It puts all projects, brands, the picture library, AI memory, post plans and the spending log in one file. Restoring adds them to what is already there. If a project was changed on both sides, the newer one is used and the other goes to *Trash*. The backup has no AI key and no exported MP4 files.

## Animated explainers

Choose *Explainer, fully animated* on the first page and type what you want to teach and who it is for. AI plans the lesson, draws one set of moving pictures, and reveals them step by step as the narration speaks. Length goes from 15 seconds to 3 minutes. Check the facts before you post: AI can be wrong.

- **One set of parts for the whole clip.** Each part is an SVG with its own movement. Change a part once, in *Edit the diagram and SVG files*, and every scene that uses it follows.
- **Steps.** A diagram scene has up to eight steps. Each one has its narration, the parts on screen, the arrows that run between them, and a callout. Steps follow the recorded narration. Edit them by hand or in the chat.
- **Keep and edit the SVG.** Save one part, or the whole diagram in one file. Edit it in Inkscape, [Laisen](https://goragodwiriya.github.io/laisen/) or another editor and bring it back. Keep the group IDs that start with `part-`, which tell the app what each part is. Scripts and links to outside files are removed.
- **Picture library.** In the diagram window, press *Save all to picture library* and use the same pictures in other clips. Their main and accent colors change to match the new clip. AI looks in the library first when it plans an explainer, so you don't pay to draw the same thing twice. You can add your own SVG and picture files on the *Pictures* page.
- **Fact check.** *Check facts* makes AI read every line again. It lists what is wrong, misleading or uncertain, with new text you can accept or ignore. Add up to two links you trust and it compares the clip with those pages. A quote is shown only if it really appears on the page. AI can still miss mistakes.
- **Sounds.** New explainers have quiet sounds when pictures appear and arrows arrive. Turn them off in the *Whole clip* tab.
- **Closing question.** *Closing question* in the *Whole clip* tab lets AI write questions from what the clip taught. Pick one and the app adds a question scene with a countdown and an answer scene after it. Edit either one and the other follows. Check the answer before you post.
- **PDF handout.** *PDF handout* in the same tab saves the diagrams, charts and narration as A4 pages, with the answers at the end. It needs no AI. The pages are pictures with searchable text over them. The logo, colors and contact details come from the clip, and a QR code at the end opens the link you enter.
- **Layouts.** Besides the usual flow, a diagram can be a timeline, a cycle or stacked layers. AI picks one, and you can change it in the *This scene* tab.
- **Code.** A code scene shows up to 4,000 characters of code and highlights the lines being explained. Long code scrolls by itself.
- **Without AI.** *Build a diagram yourself* starts with three empty parts. Add your own SVG or picture to each.

## Documents, series and covers

- **From a document.** Press *Add a document* on the first page and choose a PDF, `.docx`, `.pptx`, `.txt` or `.md` file. Pick the pages and the pictures to use, then send. AI reads up to 24,000 characters for one clip. Pages that are scans have no text, so AI reads pictures of them, up to 12 pages. Files with a password have to be saved without one first.
- **Episodes.** *Split into episodes, and your series* divides a long topic or document into 3 to 12 explainers. Edit the outline first, and remove any shared picture you don't need. The app draws the shared pictures once, then makes one episode at a time, each as its own project. If one fails, the finished ones stay and you can go on from there. From the second episode on, a cheaper model writes the script. If a script comes back too short or with too few diagrams, the main model writes it again. You can turn this off in the series. Tick *Join all episodes into one long video* and AI writes them as chapters that follow on, without a greeting or goodbye in each one.
- **A whole long video in one go.** In the same window, type a topic, choose the number of episodes, set a total budget and press *Make the whole video*. The app outlines, writes, draws, voices and joins everything, then opens the long video for you to watch. It can export the file too. It keeps money aside for the scripts and voices still to come, and stops before an episode it can't afford. Raise the budget to go on from there. In our test, three one-minute episodes with voices cost 11.5 baht in all, and the second and third cost under 2 baht each.
- **Short clips to promote it.** *Short promo clips* on the page of a long video makes one portrait clip for each chapter, with the same pictures and voice. AI writes each headline and picks the parts, or choose them yourself without AI. Each clip can end by inviting people to the full video. The new clips are already selected, so you can export them all at once.
- **Long videos.** *Join into a long video* on the *Projects* page, or in a finished series, puts up to 30 clips in one video. Play the whole thing from start to end before you export, go to any scene, and change the order. There is one intro at the start, one end screen at the end, an optional card before each chapter, and music that plays across every clip. You also get YouTube chapters and an `.srt` for the whole video. Clips are drawn one at a time and kept for 30 days, so after you edit one clip only that clip is drawn again. It joins clips made in Admovio, not videos from other programs.
- **Cover picture.** In the *Whole clip* tab, AI writes four headlines and draws a background, and shows the estimated price first. The app sets the headline itself, so you can edit it and it stays sharp. The background can also be your own picture, a part of your diagram or a whole scene, which needs no AI. Save it as a JPG in landscape, portrait, 4:5 or square.
- **YouTube chapters.** *Captions and chapters* lists the time of each topic, ready to paste into the video description. YouTube needs at least three chapters of 10 seconds or more.

## Charts from a table

Press *Add a document* and choose an `.xlsx`, `.csv` or `.tsv` file, or press *Use numbers from a table* in a chart scene. The first row is the header. Choose the labels, the values, the rows and a bar, line or pie chart.

- **The numbers stay true.** They are read from the file. AI only says which columns to use, so it cannot change a value. If you edit a value by hand, the chart is no longer linked to the table.
- **It follows the voice.** When the narration says a label that is in the chart, that bar, point or slice is highlighted.
- **A real table on screen.** Choose the *Table* scene, type one row per line with `|` between cells, or fill it from the file. The row, column or cell lights up as the narration mentions it. The app finds these places by itself, and you can set them yourself. It shows up to 8 rows and 5 columns, and needs no AI.
- **Two sets of numbers.** Choose a second column under *Compare with* to put this year next to last year in one bar or line chart. Both columns should use the same unit. Without a table, press *Compare two series* and write `Label: first | second`. Bars show up to 6 groups.
- **Key figures.** A *Key figures* scene shows 2 to 4 numbers from the table: a total, average, highest, lowest or latest value. Each can show the change from another column, or from the last period when the clip was made from an older file. The app works everything out.
- **Targets.** Choose a target column, or type one number, to draw a dashed line in a bar or line chart. Bars that reach the target get a tick, and the legend counts them.
- **Next month's report.** *New clip from the next file* in the *Whole clip* tab makes a new project from the clip and the new file. AI rewrites the text that still has old data, scenes with a new script get a new voice, and the clip goes to the export queue. If old data or a figure that isn't in the table is left, it isn't queued and the app lists the scenes. If the clip has a cover or captions, AI can write new ones from the new figures and keep the cover picture. Alternative openings aren't copied.
- **Several branches.** Choose up to 12 files in the same place to get one clip for each. Enter the word that changes, such as the branch name, and check what it becomes for each file. The files need the same headings as the current one. At the end the app lists which clips were queued and why the others weren't.
- **New numbers.** *Replace with a new file* in the *Whole clip* tab, or a file with the same name, updates every chart that uses the table. Columns are matched by their headings and rows by their labels. The app then lists the scenes whose text or narration still has old numbers, and AI can update only those. It can't find old figures that are spelled out in words, so read the clip once more.
- **Limits.** A clip can have up to 3 tables of 100 rows. Bars show the 8 highest values, lines the last 24 rows, and a pie adds the small ones up as *Other*. Rows named *Total* are left out.

## Length, language and voice

- **Fit to length.** If a clip runs more than a few seconds over the length you chose, the app says so. *Fit to length* first cuts silence, then AI shortens the longest scenes and only those are voiced again. Sound you recorded yourself is never replaced. One undo brings everything back.
- **Translate.** *Translate* in the *Whole clip* tab makes a Thai clip English, or an English clip Thai, as a new project. Titles, labels, subtitles and narration are translated. The narration is kept to the length of the original unless you choose another one. The pictures stay the same, so text inside a screenshot or a photo is not translated.

- **Two voices.** Tick *Two voices talking* before you send and AI writes the narration as a conversation: one person asks, the other explains. You can also choose the voice of each scene yourself.
- **Pronunciation.** In *Pronunciation and special words*, write how a name or term is said, such as nginx = engine x. Only the narration changes. The text on screen and the subtitles keep your spelling. With a brand, the list is used in its next clips too.
- **Fix one sentence.** *Fix one sentence at a time*, under the voice of a scene, plays the narration part by part. Change the text, or write only how it should be said, and voice that part again. The app finds the pauses in the sound and replaces the part between them. Parts with no pause between them are kept together. This works for voices made by AI, not for sound you recorded.
- **Thai line breaks.** Thai has no spaces between words, so the app uses a list of 26,000 words to avoid breaking a line inside one. Words you add to the list above are never split.

## Brands, sizes and batches

- **Brands.** Save a name, logo, colors, font, contact details, voice and the facts AI should know. Pick the brand when you start a clip. Editing a brand later does not change finished clips.
- **Intro and end screen.** Design them once and use them in every clip. Describe what you want and AI offers three designs for about 0.2 baht, or pick one of 12 ready-made designs at no cost. Choose the motion, pattern, background and sound, and add a picture drawn by AI for about 1.7 baht or one of your own. The name, logo and colors follow each clip. End screens can show your contacts and a QR code. The intro can play after the opening scene, which suits short clips. Pick them in a brand to have them in every new clip. Find them in the *Whole clip* tab.
- **Your own templates.** *Save as template* in the *Whole clip* tab keeps the scene order, style, colors, music, subtitles, mascot, intro and end screen of a clip you like. Pick it on the *Templates* page and tell the chat about the new topic: AI writes new text in the same order and leaves the look alone. Or copy the old script and edit it without AI.
- **Mascot.** Give a brand its own character: a robot, cat, bear, rabbit or bird in any color. It points, nods and moves its mouth with the narration, and a second one speaks for the second voice. It only appears where it covers no text. Choose it in the *Whole clip* tab or in the brand. No AI cost.
- **Your own character.** In the mascot window, bring an SVG file and pick its mouth, eyes, head and pointing arm from the list or by clicking the picture. Or describe one and let AI draw it, about 1.7 baht. Keep it with the brand.
- **Moods.** Characters look happy, curious, surprised or worried to match the words of the scene. Change the mood in the *This scene* tab.
- **Sources.** *Sources of the numbers* in the *Whole clip* tab matches numbers with the pages you linked. Add a link or a name for the rest, then put a sources scene at the end or copy the list with links. Numbers older than 90 days are flagged before export. No AI cost.
- **Sizes.** Export landscape 1920×1080, portrait 1080×1920, 4:5 1080×1350 and square 1080×1080 in one go.
- **Export queue.** *Add to queue* in the export window makes the files in the background, one at a time, while you edit other clips. In *Projects*, select several clips and press *Export selected*. Each file uses the clip as it was when you added it. If you close the app, it asks first, and makes the files that are left the next time you open it.
- **Short clips.** *Short clip from this one* in the *Whole clip* tab lists every part of the clip with its length. Tick the ones you want, or let AI suggest versions with an opening headline. Diagram and code scenes can be cut between steps, and other scenes are used whole. Only a new opening line costs money to voice.
- **App buttons.** Next to the preview of a portrait clip, choose TikTok, Reels or Shorts to see what the app's buttons and caption cover. The check before export also lists text that may be hidden. The areas are approximate, since apps move their buttons. Subtitles and end screens in portrait clips stay clear of them.
- **Check before export.** The export window measures every scene at phone size and lists what to look at first. *Check the clip before export* in the *Whole clip* tab shows the same list. The check can't judge taste, and it can't read text inside your pictures.
- **Openings.** Keep up to six first scenes for one clip, written by AI or drafted without it, and export them all to see which one works.
- **Results.** After you post, enter the views each opening got on TikTok, Facebook, Instagram or YouTube (*Record views* in the *Whole clip* tab). AI remembers what worked and uses it for the next clip.
- **Week plan.** In *Post plan*, pick a brand and AI suggests 5 to 7 topics with an opening line and points to cover. Each topic can be a promo or an animated explainer. Edit them, add your own, then have the clips made one after another.
- **Posting days.** On the day a topic is due, the first page shows it with the video file and captions ready to copy. Mark it as posted or skip it. *Send to calendar* saves the plan as an `.ics` file that Google Calendar, Outlook and Apple Calendar can import. Admovio has no access to your calendar, so import the file again if you change the plan.
- **Captions.** AI writes a caption and hashtags for Facebook, Instagram, TikTok, YouTube and LINE. You edit and copy them.
- **Batches.** Make a clip for one product, then add a table (`.xlsx`, `.csv` or pasted cells). Row 1 holds the headings and row 2 is the product already in the clip. The app finds those words in the clip and swaps in every other row, pictures included. You can also type `{heading}` anywhere in the clip. Each row becomes an MP4 and a project, up to 100 rows.

## Videos and subtitles

- **Your own video.** Add a screen recording or a phone video of any length up to 8 GB. If it is longer than 30 seconds, you choose the part to use, and can take several parts from one file. Only those parts are kept. They keep their own sound, which you can make louder, quieter or silent in each scene. It gets quieter while narration speaks.
- **Point at the screen.** Add circles, arrows, boxes or a spotlight to a screenshot or screen recording, each with a label and a zoom if you like. They appear with the sentence you choose and follow the narration. Drag on the picture to place them, or let AI look at the picture and point from the script for about 0.2 baht.
- **A person who speaks.** *Let a person speak this scene* turns a picture of a person and one line into a scene with moving lips, up to 20 seconds. Create an invented adult or use your own picture if you have permission. Saved people can be used again in any clip. It costs about 1.7 baht ($0.05) a second, and the video always carries a *Made with AI* label. Don't use it as a customer review.
- **A person in a small circle.** *Add a person in a small circle* works in every kind of scene. The person speaks the narration the scene already has, in a corner that covers no text. Choose how many sentences to show, because you pay by the second.
- **Check the reading.** After narrating, the app turns the sound back into text and lists what doesn't match the script. Listen, narrate that part again, or say how a word is read. It costs less than 0.1 baht for 30 seconds. Turn it off in the AI settings.
- **Subtitles from speech.** *Make subtitles from speech* turns what is said in a video into subtitles that follow it. Listen to each line and correct what AI misheard. It costs less than 0.1 baht for 30 seconds.
- **Subtitles from the script.** Show the narration as subtitles, or as large words with the one being spoken in color. The timing comes from the pauses in the real sound, so a word can be slightly early or late.
- **Subtitle files.** *Save subtitles as .srt* makes a file you can upload with the video on YouTube or Facebook, without AI. The file name ends in `.th_TH.srt` or `.en_US.srt`, which is how Facebook reads the language.

## Web pages and memory

- **Web pages.** Put a link in the chat and the AI reads that page to plan the clip. With Chrome or Edge installed, the app also takes pictures of the page at desktop and phone size. Without one of them it reads the text only. Pages that need a login don't work.
- **Memory.** The AI remembers lasting things you tell it, such as your brand color, and learns from the clips you finish. See, add, delete or switch it off in *AI settings*, *View and edit*. It refuses anything that looks like a password or key.
- **Your own knowledge base.** In the same place you can connect an MCP server that has `knowledge_add` and `knowledge_search`. The app then keeps what it remembers and a summary of each exported clip there, and searches it when you start a clip. It uses only the category you set.

## AI, cost and privacy

- AI runs through [OpenRouter](https://openrouter.ai) with your own key. The app shows an estimated price first, and stops when one clip passes a limit you set (10 baht to start with). You can add a monthly limit too.
- Economy mode plans promo clips with the cheaper editing model. It is on by default. Turn it off in the AI settings to use the drafting model.
- When you use AI, your story, the script and the words in the scenes go to OpenRouter and the model provider. Pictures you attach in the chat are reduced and sent too, unless you untick *Show my pictures to AI*.
- When you add a document, the text of the pages you chose and the pictures you ticked are sent. A cover sends the story and the text of the clip, and then a description of the background.
- The sound of a video goes to OpenRouter to be turned into text when you press *Make subtitles from speech*. In the chat it also happens for videos you attach. The box then reads *Send pictures and video sound to AI*, and no sound is sent if you untick it.
- For a scene with a person who speaks, the picture of the person and the voice go to OpenRouter and the model provider.
- What the AI remembers about the topic, the text and pictures of a web page you link to, and what it finds in your knowledge base are sent the same way.
- A fact check also sends the text of the pages you link to for it. The names of the pictures in your library are sent when AI plans an explainer.
- The facts you save with a brand are sent when a clip or post plan of that brand uses AI. A plan also sends the titles of that brand's earlier clips.
- Without AI, nothing leaves your computer, with two exceptions: the app opens a web page when you ask for pictures of it, and once a day it asks GitHub for the latest version. That request carries none of your data, and you can turn it off by clicking the version number at the bottom left. Videos are always made on your computer.
- The key is kept in your user settings folder: encrypted for your account on Windows, in a file only you can read on Linux.
- A project file keeps your original pictures. If you hid private details in a picture, share the MP4, not the project.

## Let an AI assistant make clips

`admovio mcp` is an MCP server over stdio with the tools `preview_video`, `create_video`, `join_videos` and `read_project`. Give `brand` the name of a saved brand to use its look, `media_start` to begin partway through a long video, and `subtitle_words` for word-by-word subtitles. Videos are silent unless you set `media_sound`, and `ai_subtitles` makes subtitles from what is said in them, which uses AI. Set `kind` to `teach` for an animated explainer: list the pictures in `parts`, as SVG text, a file, or the name of a picture in the user's library, and show them step by step in scenes of type `board`. `ai_draw` lets Admovio's AI draw the parts that have no picture, and `subtitle_file` also saves an `.srt`. `look` sets the layout of a diagram, and a scene of type `code` takes `code` and the `lines` to highlight. `pronounce` says how words are read, `speaker` and `second_voice` give a scene another voice, and `cover` saves a cover picture next to the video. Scenes of type `chart` take a `shape`, and `tables` with `data` such as `T1:1:2` fills them from a spreadsheet. `T1:1:4+3` compares two columns. Scenes of type `table` show rows written with `|` between cells, and `data` such as `R2 @ latte` says what to light up and when. The result also lists YouTube chapters and what the check found. Admovio draws in a hidden window, so you need to be logged in to the desktop. On a Linux computer without a screen, install `xvfb`. Set `presenter` on a scene to have a person saved in the app speak its `voice`, for about $0.05 a second. `mascot` adds a cartoon character, and `second_mascot` picks the one that speaks with the second voice. `intro` and `end` take `{"saved": "name"}` for one saved in the app, or a design of their own, and `intro_after_opening` plays the intro after the first scene. `my_template` uses the look of a template saved in the app, and `points` on a `screen` scene points at parts of the picture with the narration. `join_videos` joins the `.admovio` files of several clips into one long video with chapters.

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
node tests/more.mjs dist/admovio-dev
node tests/manage.mjs dist/admovio-dev
node tests/daily.mjs dist/admovio-dev
node tests/teach.mjs dist/admovio-dev
node tests/tools.mjs dist/admovio-dev
node tests/studio.mjs dist/admovio-dev
node tests/polish.mjs dist/admovio-dev
node tests/extra.mjs dist/admovio-dev
node tests/report.mjs dist/admovio-dev
node tests/branch.mjs dist/admovio-dev
node tests/site.mjs dist/site
```

Pictures on the website come from the app: `node packaging/site-shots.mjs dist/admovio-dev`, then `node packaging/site-clip.mjs dist/admovio`.

`ui/words.js` and pdf.js in `ui/vendor` are made by `packaging/thai-words.mjs` and `packaging/pdfjs.mjs`. Each script says where its source comes from.

Before a release, and whenever a request in `ui/model.js` or a default model changes, run `OPENROUTER_API_KEY=... node tests/models.mjs dist/admovio-dev`. It sends one short request of every kind to the real default models, because the other tests use a fake AI and can't tell whether a model accepts a request. It costs about 1 baht and isn't part of CI.

Release: change `version` in `main.go` and the text in `.github/release.md`, commit, then push the tag `v<version>`. CI builds, tests and publishes the files. The website is published on every push to `main` that changes it.

| File | What it does |
|---|---|
| `ui/scene.js` | Draws the scenes, for the preview, the real file and the website |
| `ui/themes.js` | Styles, scene types and templates. To add a template, add it to `TEMPLATES`, its name to `mcp.go` and its English text to `ui/lang.js`, then run `site-shots.mjs` |
| `ui/svgmove.js` | Plays SMIL and CSS animated SVG frame by frame |
| `ui/export.js` | Sound, built-in music and MP4 export |
| `ui/ai.js` | Chat, story, edits, drawings, narration and MCP jobs |
| `ui/app.js` | The screens |
| `ui/library.js` `projects.go` | The project library, the trash and real AI cost |
| `ui/spend.js` `spend.go` | The AI spending log and the monthly limit |
| `ui/face.js` `talk.go` | Scenes with a person who speaks |
| `ui/bump.js` | Intros and end screens: drawing, sound, library and AI design |
| `ui/mascot.js` | The brand mascot: drawing, movement and finding a free corner |
| `ui/ownmas.js` `ui/cam.js` | Characters from an SVG file, and the person in a small circle |
| `ui/proof.js` `ui/cite.js` | Checking the narration against the script, and sources of numbers |
| `ui/board.js` | Diagram scenes of explainer clips, and saving them as SVG |
| `ui/look.js` | Timeline, cycle and layer diagrams, and code scenes |
| `ui/doc.js` `docs.go` | Reading PDF, Word and PowerPoint files |
| `ui/series.js` | Series of episodes, shared pictures, and a whole long video within a budget |
| `ui/long.js` `long.go` | Long videos: the preview of the whole video, drawing part by part, and joining |
| `ui/cover.js` | Cover pictures |
| `ui/line.js` | Voicing one sentence again, and cutting and joining sound |
| `ui/short.js` `ui/promo.js` | Short clips from a long one, and promo clips for a long video |
| `ui/table.js` | Charts from a table |
| `ui/kpi.js` | Key figures from a table |
| `ui/grid.js` | Table scenes that follow the voice |
| `ui/check.js` | The check before export |
| `ui/quiz.js` | The closing question and its answer |
| `ui/handout.js` | The PDF handout |
| `ui/qr.js` | QR codes |
| `ui/queue.js` | The export queue |
| `ui/month.js` | New clips from the next file, or one for each branch |
| `ui/model.js` | Every kind of answer the app asks AI for, and the model test |
| `ui/say.js` `ui/words.js` | Pronunciation and the second voice, and the list of Thai words |
| `ui/shelf.js` | The picture library |
| `ui/fit.js` | Keeping a clip to the length the user chose |
| `ui/text.js` | Translating a clip, and `.srt` files |
| `ui/fact.js` | The fact check |
| `ui/sfx.js` | Quiet sounds in diagram scenes |
| `ui/plan.js` | The week plan |
| `ui/day.js` `backup.go` | Posting days, the calendar file, and backup |
| `ui/hear.js` | Subtitles from speech |
| `ui/cut.js` `video.go` | Reading long videos and choosing a part |
| `ui/brand.js` | Brands, and swapping words in a clip |
| `ui/post.js` | Openings, captions, YouTube chapters and results |
| `ui/batch.js` `table.go` `update.go` | Clips from a table, and the new version notice |
| `ui/know.js` `kb.go` `web.go` | Memory, the knowledge base over MCP, and reading web pages |
| `ui/lang.js` `lang.go` | English for every text. The Thai text in the code is the key. Tests fail when one is missing |
| `encode.go` `yuv.go` | Sends frames to ffmpeg (Linux) |
| `ai.go` | Calls OpenRouter and keeps the key |
| `mcp.go` `screen.go` | The MCP server, and finding a screen to draw on |
| `docs/` | The website |

## License

MIT, see [LICENSE](LICENSE). Fonts and libraries: [THIRD_PARTY.md](THIRD_PARTY.md). The photos in `docs/site/pic` come from the picture library of [Kit](https://github.com/goragodwiriya/kit).
