# The product film

76 seconds, 1920×1080, 60 frames a second, made for the home page (`FilmPlayer.svelte`; `filmShown` in `film.ts` says whether it is there). Nothing in it is recorded: every scene is HTML drawn at a given time, and the sound is computed.

| File         | What it holds                                                                                                                           |
| ------------ | --------------------------------------------------------------------------------------------------------------------------------------- |
| `film.js`    | The twelve scenes, their timing and the sound cues. `window.draw(t)` draws the moment `t`                                               |
| `lib.js`     | Easing, springs, headlines and typing                                                                                                   |
| `texts.js`   | Every word on screen, by language                                                                                                       |
| `marks.js`   | Channel tiles, assistant icons and the wordmark                                                                                         |
| `sound.py`   | Music at 120 beats a minute and the effects, from sine waves and noise; `PLAN` says what each bar plays. Nobody else holds rights in it |
| `render.mjs` | Draws the frames in Chromium and joins them                                                                                             |

## The scenes

| Seconds | On screen                                        |
| ------- | ------------------------------------------------ |
| 0–8     | Too many tabs, then the mark                     |
| 8–14    | One post, a version for every network            |
| 14–20   | All 28 networks, by kind                         |
| 20–26.5 | The calendar                                     |
| 26.5–34 | AI plans the videos                              |
| 34–42   | AI answers the comments and hides the spam       |
| 42–50   | The phone: approve a video, reply, speak an idea |
| 50–60   | Everything goes out on time; the numbers         |
| 60–68   | Open source, on a server of one's own            |
| 68–76   | Every channel around the mark                    |

A scene can move: the last value of `scene()` is the second its own times start at. Move the sound with it in `PLAN`.

## Look at it

`bun serve.mjs 4500`, then open `http://localhost:4500/?play`, or `?t=16.5` for one moment. `bun render.mjs --out look --moments 16.5,40` writes pictures of single moments.

## Render

```sh
bun render.mjs --cues cues.json          # the times of the sounds
bun render.mjs --poster poster.png      # the still picture before it plays
python3 sound.py cues.json film.wav      # needs numpy
bun render.mjs --out out --sound film.wav --workers 8
```

- `--browser <path>` names a Chromium headless shell. Desktop Chrome cuts the frame's height.
- The film is drawn the same way every time. After a change, render twice with a different number of workers and compare the frames: a part that Chromium lost in one of the pages shows up as a difference and would flicker in the film.
- Then make the four files in `static/film/`: the film, a 720p one for phones, a silent preview of about 13 seconds, and the poster. Their names and the length are in `src/routes/_postmovo/film.ts`.

A copy of this folder runs without the repository when `assets/marketing/postmovo` and the two font files (in `fonts/`) lie beside it.

## What it may say

Only what the product does. Numbers are sample data and say so. On YouTube a person approves every video a program plans, as the home page and the privacy policy promise: the assistant's answer and the phone scene show it, keep that. The film names all 28 networks, the phone app and self-hosting (owner, 2026-12-24). It names no price. Change `texts.js` when the number of networks or assistants or the trial changes.
