# The product film

46 seconds, 1920×1080, 60 frames a second, shown on the home page (`FilmPlayer.svelte`). Nothing in it is recorded: every scene is HTML drawn at a given time, and the sound is computed.

| File         | What it holds                                                                                          |
| ------------ | ------------------------------------------------------------------------------------------------------ |
| `film.js`    | The eight scenes, their timing and the sound cues. `window.draw(t)` draws the moment `t`               |
| `lib.js`     | Easing, springs, headlines and typing                                                                  |
| `texts.js`   | Every word on screen, by language                                                                      |
| `marks.js`   | Channel tiles, assistant icons and the wordmark                                                        |
| `sound.py`   | Music at 120 beats a minute and the effects, from sine waves and noise. Nobody else holds rights in it |
| `render.mjs` | Draws the frames in Chromium and joins them                                                            |

## Look at it

`bun serve.mjs 4500`, then open `http://localhost:4500/?play`, or `?t=16.5` for one moment.

## Render

```sh
bun render.mjs --cues cues.json          # the times of the 198 sounds
bun render.mjs --poster poster.png      # the still picture before it plays
python3 sound.py cues.json film.wav      # needs numpy
bun render.mjs --out out --sound film.wav --workers 8
```

- `--browser <path>` names a Chromium headless shell. Desktop Chrome cuts the frame's height.
- The film is drawn the same way every time. After a change, render twice with a different number of workers and compare the frames: a part that Chromium lost in one of the pages shows up as a difference and would flicker in the film.
- Then make the four files in `static/film/`: the film, a 720p one for phones, a silent preview of about 13 seconds, and the poster. Their names and the length are in `src/routes/_postmovo/film.ts`.

## What it may say

Only what the product does today. Numbers are sample data and say so, and the last scene says that some networks open as each one approves the app. Change `texts.js` when the number of networks or assistants, the free plan or the prices change.
